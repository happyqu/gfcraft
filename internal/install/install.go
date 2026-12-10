// Package install 把框架模板落地到业务项目，使新项目开箱可运行。
package install

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/happyqu/gfcraft/manifest"
)

// 落地位置与 docs 中的约定一致。
const (
	ConfigDir = "manifest/config"
	CasbinDir = "manifest/casbin"
	MigrationsDir = "cmd/server/migrations"
)

// Options 描述一次安装请求。
type Options struct {
	// Root 业务项目根目录，安装产物都落在这里。
	Root string
	// Env 生成哪个环境的配置，默认 local。
	Env string
	// AppName 写入 app.app_name 与存储前缀，默认取根目录名。
	AppName string
	// Force 覆盖已存在的文件。
	Force bool
}

// Result 汇总本次安装产生的结果。
type Result struct {
	// Created 新建的文件（相对 Root）。
	Created []string
	// Skipped 已存在且未覆盖的文件。
	Skipped []string
	// Overwritten 被强制覆盖的文件。
	Overwritten []string
	// AppName 实际写入的应用标识。
	AppName string
	// Env 实际生成的环境名。
	Env string
	// ConfigPath 生成的主配置文件（相对 Root）。
	ConfigPath string
	// PreservedPasswordKey 表示覆盖配置时沿用了原有密码密钥。
	// 密钥变化会让所有已存密码失效，因此覆盖时始终保留。
	PreservedPasswordKey bool
}

// Plan 列出待覆盖的含状态文件，供调用方在强制覆盖前确认。
//
// 只有配置文件属于"含用户修改"的状态文件；casbin 模型与迁移目录占位
// 属于可再生成的模板，覆盖无副作用。
type Plan struct {
	// Root 项目根目录。
	Root string
	// Env 目标环境。
	Env string
	// OverwriteConfig 为 true 表示目标配置文件已存在。
	OverwriteConfig bool
	// Force 表示本次安装会覆盖已存在的文件。
	Force bool
	// ConfigPath 受影响的配置文件（相对 Root）。
	ConfigPath string
}

// RequiresConfirmation 返回 true 表示强制覆盖会丢弃已有配置内容。
// 只有同时满足"文件已存在"与"本次确实要覆盖"时才需要确认；
// 未开启 force 时会跳过写入，无需打扰用户。
func (p Plan) RequiresConfirmation() bool { return p.OverwriteConfig && p.Force }

// PlanInstall 在不写磁盘的前提下判断本次安装会影响哪些文件。
func PlanInstall(options Options) Plan {
	env := strings.TrimSpace(options.Env)
	if env == "" {
		env = "local"
	}
	configRel := filepath.Join(ConfigDir, "config."+env+".yaml")
	plan := Plan{Root: options.Root, Env: env, ConfigPath: configRel, Force: options.Force}
	if options.Root == "" {
		return plan
	}
	if _, err := os.Stat(filepath.Join(options.Root, configRel)); err == nil {
		plan.OverwriteConfig = true
	}
	return plan
}

var envPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var appNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Run 执行安装。该命令只操作磁盘文件，不加载配置、不连接数据库。
func Run(options Options) (Result, error) {
	root := strings.TrimSpace(options.Root)
	if root == "" {
		return Result{}, errors.New("install root is required")
	}
	env := strings.TrimSpace(options.Env)
	if env == "" {
		env = "local"
	}
	if !envPattern.MatchString(env) {
		return Result{}, fmt.Errorf("invalid env %q: use letters, digits, underscore or dash", env)
	}

	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return Result{}, fmt.Errorf("resolve root: %w", err)
	}

	appName := strings.TrimSpace(options.AppName)
	if appName == "" {
		appName = filepath.Base(absoluteRoot)
	}
	if !appNamePattern.MatchString(appName) {
		// 目录名可能包含点、空格等字符，替换成下划线而不是直接失败。
		appName = sanitizeAppName(appName)
	}
	if appName == "" {
		appName = "app"
	}

	result := Result{AppName: appName, Env: env}

	// 1. 配置文件：以仓库内的 .yaml.example 为模板生成真实配置。
	configRel := filepath.Join(ConfigDir, "config."+env+".yaml")
	configBody, err := configTemplate(env)
	if err != nil {
		return Result{}, err
	}
	configBody = applyIdentity(configBody, env, appName)
	configBody = disableUnusedOSS(configBody)

	// 覆盖已有配置时必须保留原密码密钥：密钥变化会让库中所有已存的
	// 密码哈希失去校验能力，等同于全员无法登录。
	configPath := filepath.Join(absoluteRoot, configRel)
	preservedKey, err := existingPasswordKey(configPath)
	if err != nil {
		return Result{}, err
	}
	if preservedKey != "" {
		configBody = replacePasswordKey(configBody, preservedKey)
		result.PreservedPasswordKey = true
	} else {
		configBody, err = injectPasswordKey(configBody)
		if err != nil {
			return Result{}, err
		}
	}

	action, err := writeFile(absoluteRoot, configRel, configBody, options.Force)
	if err != nil {
		return Result{}, err
	}
	result.record(action, configRel)
	result.ConfigPath = configRel

	// 2. Casbin 权限模型：启动必需。
	casbinRel := filepath.Join(CasbinDir, "model.conf")
	casbinBody, err := manifest.FS.ReadFile("casbin/model.conf")
	if err != nil {
		return Result{}, fmt.Errorf("read embedded casbin model: %w", err)
	}
	action, err = writeFile(absoluteRoot, casbinRel, casbinBody, options.Force)
	if err != nil {
		return Result{}, err
	}
	result.record(action, casbinRel)

	// 3. 业务迁移目录：go:embed 要求目录存在且至少有一个文件。
	migrationRel := filepath.Join(MigrationsDir, ".gitkeep")
	action, err = writeFile(absoluteRoot, migrationRel, []byte(""), options.Force)
	if err != nil {
		return Result{}, err
	}
	result.record(action, migrationRel)

	sort.Strings(result.Created)
	sort.Strings(result.Skipped)
	sort.Strings(result.Overwritten)
	return result, nil
}

type writeAction int

const (
	actionCreated writeAction = iota
	actionSkipped
	actionOverwritten
)

func (r *Result) record(action writeAction, relative string) {
	switch action {
	case actionCreated:
		r.Created = append(r.Created, relative)
	case actionOverwritten:
		r.Overwritten = append(r.Overwritten, relative)
	case actionSkipped:
		r.Skipped = append(r.Skipped, relative)
	}
}

// writeFile 写入文件，已存在时按 force 决定覆盖或跳过。
func writeFile(root, relative string, body []byte, force bool) (writeAction, error) {
	path := filepath.Join(root, relative)
	action := actionCreated

	if _, err := os.Stat(path); err == nil {
		if !force {
			return actionSkipped, nil
		}
		action = actionOverwritten
	} else if !errors.Is(err, fs.ErrNotExist) {
		return action, fmt.Errorf("stat %s: %w", relative, err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return action, fmt.Errorf("create dir for %s: %w", relative, err)
	}
	// 配置文件含本地凭据，仅当前用户可读写。
	mode := fs.FileMode(0o644)
	if strings.HasSuffix(relative, ".yaml") {
		mode = 0o600
	}
	if err := os.WriteFile(path, body, mode); err != nil {
		return action, fmt.Errorf("write %s: %w", relative, err)
	}
	return action, nil
}

// configTemplate 读取指定环境的配置模板，缺失时回退到 local。
func configTemplate(env string) ([]byte, error) {
	content, err := manifest.FS.ReadFile("config/config." + env + ".yaml.example")
	if err != nil {
		content, err = manifest.FS.ReadFile("config/config.local.yaml.example")
		if err != nil {
			return nil, fmt.Errorf("read embedded config template: %w", err)
		}
	}
	return []byte(strings.ReplaceAll(string(content), "\r\n", "\n")), nil
}

// applyIdentity 把模板里的占位应用名与存储前缀替换成实际值。
func applyIdentity(content []byte, env, appName string) []byte {
	text := string(content)
	text = strings.ReplaceAll(text, `app_name: &appName "go-admin"`, `app_name: &appName "`+appName+`"`)
	text = strings.ReplaceAll(text, `env: "local"`, `env: "`+env+`"`)
	text = strings.ReplaceAll(text, "prefix: go-admin/local", "prefix: "+appName+"/local")
	return []byte(text)
}

// disableUnusedOSS 清空未启用的 OSS 凭据占位符。
//
// 模板里 OSS 的每个字段都是 ${VAR}，而配置加载会对缺失的环境变量直接报错，
// 即便该磁盘并未使用。本地安装通常只用 local 磁盘，因此这里把它们置空，
// 使用者启用 OSS 时再改成真实值或环境变量引用。
func disableUnusedOSS(content []byte) []byte {
	text := string(content)
	for _, placeholder := range []string{
		"${ALIYUN_OSS_ENDPOINT}",
		"${ALIYUN_OSS_ACCESS_KEY_ID}",
		"${ALIYUN_OSS_ACCESS_KEY_SECRET}",
		"${ALIYUN_OSS_BUCKET}",
	} {
		text = strings.ReplaceAll(text, `"`+placeholder+`"`, `""`)
	}
	return []byte(text)
}

// existingPasswordKey 从既有配置中读取 app.password.key。
// 文件不存在或该键缺失时返回空串，调用方据此决定是否生成新密钥。
func existingPasswordKey(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("read existing config: %w", err)
	}

	for _, line := range strings.Split(string(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "key:") {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(trimmed, "key:"))
		value = strings.Trim(value, `"'`)
		// 占位符不是真实密钥，按缺失处理。
		if value == "" || strings.Contains(value, "${") {
			return "", nil
		}
		return value, nil
	}
	return "", nil
}

// replacePasswordKey 把模板里的密钥占位符换成既有密钥。
func replacePasswordKey(content []byte, key string) []byte {
	return []byte(strings.Replace(string(content), `key: "${APP_PASSWORD_KEY}"`, "key: \""+key+"\"", 1))
}

// injectPasswordKey 用随机密钥替换密码预哈希密钥占位符。
//
// 模板默认通过 ${APP_PASSWORD_KEY} 注入；install 生成真实配置时直接写入随机值，
// 使本地环境无需额外设置环境变量即可启动。密钥只存在于不入库的配置文件中。
func injectPasswordKey(content []byte) ([]byte, error) {
	const placeholder = `key: "${APP_PASSWORD_KEY}"`
	text := string(content)
	if !strings.Contains(text, placeholder) {
		return content, nil
	}
	secret, err := randomSecret()
	if err != nil {
		return nil, err
	}
	// 注意结尾的 \" 是 YAML 字符串的闭合双引号，不能用反引号代替。
	replacement := "key: \"base64:" + secret + "\""
	return []byte(strings.Replace(text, placeholder, replacement, 1)), nil
}

// randomSecret 生成 32 字节随机密钥并做 base64 编码。
func randomSecret() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate password key: %w", err)
	}
	return base64.StdEncoding.EncodeToString(buf[:]), nil
}

// sanitizeAppName 把任意字符串收敛为合法的应用标识。
func sanitizeAppName(value string) string {
	var builder strings.Builder
	lastUnderscore := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-':
			builder.WriteRune(r)
			lastUnderscore = false
		default:
			if !lastUnderscore && builder.Len() > 0 {
				builder.WriteByte('_')
				lastUnderscore = true
			}
		}
	}
	return strings.Trim(builder.String(), "_")
}
