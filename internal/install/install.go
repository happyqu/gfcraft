// Package install 把框架模板落地到业务项目，使新项目开箱可运行。
package install

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/happyqu/gfcraft/manifest"
)

// 落地位置与 docs 中的约定一致。
const (
	ConfigDir      = "manifest/config"
	CasbinDir      = "manifest/casbin"
	HackConfigPath = "hack/config.yaml"
)

// hackTemplates 同时记录嵌入模板和落地路径。
// config 模板不能命名为 hack/config.yaml，否则会被 manifest/hack/.gitignore
// 排除在 Git 与 Go 模块之外，导致依赖方运行时缺少嵌入文件。
type hackTemplate struct {
	source string
	target string
}

var hackTemplates = []hackTemplate{
	{source: "hack/config.yaml.tmpl", target: HackConfigPath},
	{source: "hack/hack-cli.mk", target: "hack/hack-cli.mk"},
	{source: "hack/hack.mk", target: "hack/hack.mk"},
}

// Options 描述一次安装请求。
type Options struct {
	// Root 业务项目根目录，安装产物都落在这里。
	Root string
	// Env 生成哪个环境的配置，默认 local。
	Env string
	// AppName 写入 app.app_name，默认取根目录名；模板的 Redis 前缀引用该值。
	AppName string
	// Force 覆盖当前环境的应用配置和权限模型。
	Force bool
	// ResetHack 覆盖已存在的 GoFrame CLI 文件；应用配置由 Force 单独控制。
	ResetHack bool
	// Bootstrap 在包含 go.mod 的目录生成业务入口。
	Bootstrap bool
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

// Plan 列出待覆盖的配置文件，供调用方在强制覆盖前确认。
type Plan struct {
	// Root 项目根目录。
	Root string
	// Env 目标环境。
	Env string
	// Force 表示本次安装会覆盖已存在的文件。
	Force bool
	// ConfigPath 主配置文件（相对 Root）。
	ConfigPath string
	// OverwritePaths 已存在的应用配置和 GoFrame CLI 文件（相对 Root）。
	OverwritePaths []string
}

// RequiresConfirmation 返回 true 表示本次安装会覆盖已有文件。
func (p Plan) RequiresConfirmation() bool { return len(p.OverwritePaths) > 0 }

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
	if options.Force {
		for _, name := range []string{configRel, filepath.Join(CasbinDir, "model.conf")} {
			if _, err := os.Stat(filepath.Join(options.Root, name)); err == nil {
				plan.OverwritePaths = append(plan.OverwritePaths, name)
			}
		}
	}
	if options.ResetHack {
		for _, template := range hackTemplates {
			relative := filepath.FromSlash(template.target)
			if _, err := os.Stat(filepath.Join(options.Root, relative)); err == nil {
				plan.OverwritePaths = append(plan.OverwritePaths, relative)
			}
		}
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
	if options.Bootstrap {
		modulePath := filepath.Join(absoluteRoot, "go.mod")
		if info, err := os.Stat(modulePath); err != nil || !info.Mode().IsRegular() {
			return Result{}, fmt.Errorf("在包含 go.mod 的业务项目目录执行安装；新项目请先运行 go mod init")
		}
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

	// 覆盖已有配置时必须保留原密码密钥：密钥变化会让库中所有已存的
	// 密码哈希失去校验能力，等同于全员无法登录。
	configPath := filepath.Join(absoluteRoot, configRel)
	var preservedKey string
	if options.Force {
		preservedKey, err = existingPasswordKey(configPath)
		if err != nil {
			return Result{}, err
		}
	}
	if preservedKey != "" {
		configBody = replacePasswordKey(configBody, preservedKey)
		result.PreservedPasswordKey = true
	} else if env != "prod" {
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

	// GoFrame CLI 要求 DAO 配置的输出目录已经存在。
	if err := os.MkdirAll(filepath.Join(absoluteRoot, "internal"), 0o755); err != nil {
		return Result{}, fmt.Errorf("create DAO output directory: %w", err)
	}
	type templateFile struct {
		source string
		target string
		force  bool
	}
	templates := []templateFile{
		{"config/.gitignore", filepath.Join(ConfigDir, ".gitignore"), false},
		{"casbin/model.conf", filepath.Join(CasbinDir, "model.conf"), options.Force},
	}
	for _, template := range hackTemplates {
		templates = append(templates, templateFile{
			template.source,
			filepath.FromSlash(template.target),
			options.ResetHack,
		})
	}
	templates = append(templates,
		templateFile{"hack/.gitignore", "hack/.gitignore", false},
		templateFile{"Makefile", "Makefile", false},
	)
	if options.Bootstrap {
		templates = append(templates, templateFile{"main.go.tmpl", "main.go", false})
	}
	for _, template := range templates {
		body, err := manifest.FS.ReadFile(template.source)
		if err != nil {
			return Result{}, fmt.Errorf("read embedded template %s: %w", template.source, err)
		}
		action, err := writeFile(absoluteRoot, template.target, body, template.force)
		if err != nil {
			return Result{}, err
		}
		result.record(action, template.target)
	}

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
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL

	if force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
		if _, err := os.Stat(path); err == nil {
			action = actionOverwritten
		} else if !errors.Is(err, fs.ErrNotExist) {
			return action, fmt.Errorf("stat %s: %w", relative, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return action, fmt.Errorf("create dir for %s: %w", relative, err)
	}
	// 配置文件含本地凭据，仅当前用户可读写。
	mode := fs.FileMode(0o644)
	if strings.HasSuffix(relative, ".yaml") {
		mode = 0o600
	}
	file, err := os.OpenFile(path, flags, mode)
	if !force && errors.Is(err, fs.ErrExist) {
		return actionSkipped, nil
	}
	if err != nil {
		return action, fmt.Errorf("open %s: %w", relative, err)
	}
	_, writeErr := file.Write(body)
	if err := errors.Join(writeErr, file.Close()); err != nil {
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

// applyIdentity 把模板里的占位应用名和环境替换成实际值。
func applyIdentity(content []byte, env, appName string) []byte {
	text := string(content)
	text = strings.ReplaceAll(text, `app_name: &appName "gfcraft"`, `app_name: &appName "`+appName+`"`)
	text = strings.ReplaceAll(text, `env: "local"`, `env: "`+env+`"`)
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

	var existing struct {
		App struct {
			Password struct {
				Key string `yaml:"key"`
			} `yaml:"password"`
		} `yaml:"app"`
	}
	if err := yaml.Unmarshal(content, &existing); err != nil {
		// 解析错误可能包含明文密钥，不回显 YAML 内容。
		return "", fmt.Errorf("读取 %q 的 app.password.key 失败，请检查 YAML 后再覆盖配置", path)
	}
	// 保留占位符，不在安装时解析环境变量，避免将部署密钥写入文件。
	return existing.App.Password.Key, nil
}

// replacePasswordKey 把模板里的密钥占位符换成既有密钥。
func replacePasswordKey(content []byte, key string) []byte {
	// JSON 的双引号字符串同样是合法的 YAML 字符串，能安全保留引号、反斜杠和换行。
	quoted, _ := json.Marshal(key)
	return []byte(strings.Replace(string(content), `key: "${APP_PASSWORD_KEY}"`, "key: "+string(quoted), 1))
}

// injectPasswordKey 用随机密钥替换密码预哈希密钥占位符。
//
// 模板默认通过 ${APP_PASSWORD_KEY} 注入；非 prod 环境安装时直接写入随机值，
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
