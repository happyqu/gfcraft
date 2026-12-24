package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/manifest"
	"gopkg.in/yaml.v3"
)

// readProject 返回相对路径对应的文件内容。
func readProject(t *testing.T, root, relative string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, relative))
	if err != nil {
		t.Fatalf("read %s: %v", relative, err)
	}
	return string(content)
}

func TestRunCreatesRequiredFiles(t *testing.T) {
	root := t.TempDir()

	result, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	for _, relative := range []string{
		filepath.Join(ConfigDir, "config.local.yaml"),
		filepath.Join(ConfigDir, ".gitignore"),
		filepath.Join(CasbinDir, "model.conf"),
		filepath.FromSlash(HackConfigPath),
		filepath.Join("hack", "hack-cli.mk"),
		filepath.Join("hack", "hack.mk"),
		filepath.Join("hack", ".gitignore"),
		"Makefile",
	} {
		if _, err = os.Stat(filepath.Join(root, relative)); err != nil {
			t.Fatalf("expected %s to exist: %v", relative, err)
		}
	}
	if len(result.Created) != 8 {
		t.Fatalf("created = %v, want 8 files", result.Created)
	}
	if result.Env != "local" {
		t.Fatalf("env = %q, want local", result.Env)
	}
}

// TestHackTemplatesAreEmbedded 防止模板因目录级 .gitignore 未进入发布模块，
// 依赖方执行 install 时才在运行时暴露缺文件。
func TestHackTemplatesAreEmbedded(t *testing.T) {
	for _, template := range hackTemplates {
		if _, err := manifest.FS.ReadFile(template.source); err != nil {
			t.Fatalf("hack template %s must be embedded: %v", template.source, err)
		}
	}
}

func TestBootstrapCreatesRootEntryAndMakefile(t *testing.T) {
	root := t.TempDir()
	options := Options{Root: root, Bootstrap: true}
	if _, err := Run(options); err == nil {
		t.Fatal("bootstrap without go.mod should fail")
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/myapp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(options); err != nil {
		t.Fatal(err)
	}
	for name, expected := range map[string]string{
		"main.go":  "gfcraft.Run()",
		"Makefile": "include ./hack/hack.mk",
	} {
		if content := readProject(t, root, name); !strings.Contains(content, expected) {
			t.Fatalf("%s: missing %q", name, expected)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte("custom"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "cmd")); !os.IsNotExist(err) {
		t.Fatalf("expected no cmd directory in the business project: %v", err)
	}
	if info, err := os.Stat(filepath.Join(root, "internal")); err != nil || !info.IsDir() {
		t.Fatalf("expected DAO output directory: %v", err)
	}
	options.Force = true
	if _, err := Run(options); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"main.go", "Makefile"} {
		if content := readProject(t, root, name); content != "custom" {
			t.Fatalf("existing %s must be preserved on force install", name)
		}
	}
}

// TestRunWritesValidYAML 生成的配置必须是合法 YAML。
// 回归点：密钥值曾因结尾引号写错而产生无法解析的文件。
func TestRunWritesValidYAML(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml"))
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
		t.Fatalf("generated config is not valid YAML: %v", err)
	}
}

// TestRunConfigLoadsWithoutCredentialEnv 只需要 DB_DSN 即可加载配置，
// install 生成随机密钥，默认仅配置本地磁盘，其余凭据不再必需。
func TestRunConfigLoadsWithoutCredentialEnv(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	t.Setenv("DB_DSN", "mysql:root:root@tcp(127.0.0.1:3306)/demo?charset=utf8mb4")

	path := filepath.Join(root, ConfigDir, "config.local.yaml")
	if _, _, err := config.Load(t.Context(), config.Options{File: path}); err != nil {
		t.Fatalf("generated config must load with only DB_DSN set: %v", err)
	}
}

func TestRunInjectsRandomPasswordKey(t *testing.T) {
	rootA, rootB := t.TempDir(), t.TempDir()
	if _, err := Run(Options{Root: rootA}); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Root: rootB}); err != nil {
		t.Fatal(err)
	}

	keyA := extractLine(t, readProject(t, rootA, filepath.Join(ConfigDir, "config.local.yaml")), "    key:")
	keyB := extractLine(t, readProject(t, rootB, filepath.Join(ConfigDir, "config.local.yaml")), "    key:")

	if strings.Contains(keyA, "${APP_PASSWORD_KEY}") {
		t.Fatal("password key placeholder must be replaced")
	}
	if !strings.Contains(keyA, `"base64:`) {
		t.Fatalf("password key must be quoted base64, got %q", keyA)
	}
	if !strings.HasSuffix(strings.TrimSpace(keyA), `"`) {
		t.Fatalf("password key must end with a closing quote, got %q", keyA)
	}
	if keyA == keyB {
		t.Fatal("each install must generate a distinct key")
	}
}

// TestRunOmitsOptionalStorageDriver 默认安装不包含可选驱动配置。
func TestRunOmitsOptionalStorageDriver(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml"))
	if strings.Contains(content, "driver: oss") || strings.Contains(content, "ALIYUN_OSS_") {
		t.Fatal("default install contains optional OSS configuration")
	}
}

func TestRunAppliesAppNameAndEnv(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root, AppName: "demo-app", Env: "dev"}); err != nil {
		t.Fatal(err)
	}

	content := readProject(t, root, filepath.Join(ConfigDir, "config.dev.yaml"))
	if !strings.Contains(content, `app_name: &appName "demo-app"`) {
		t.Fatal("app_name not replaced")
	}
	if !strings.Contains(content, `env: "dev"`) {
		t.Fatal("env not replaced")
	}
}

func TestRunSkipsExistingWithoutForce(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ConfigDir, "config.local.yaml")
	if err := os.WriteFile(path, []byte("custom: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(result.Skipped) != 8 || len(result.Created) != 0 {
		t.Fatalf("skipped=%v created=%v", result.Skipped, result.Created)
	}
	if content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")); content != "custom: true\n" {
		t.Fatal("existing config must not be overwritten without force")
	}
}

func TestRunForceOverwrites(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ConfigDir, "config.local.yaml")
	if err := os.WriteFile(path, []byte("custom: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := Run(Options{Root: root, Force: true})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(result.Overwritten) != 2 {
		t.Fatalf("overwritten = %v, want application config and casbin model", result.Overwritten)
	}
	if content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")); content == "custom: true\n" {
		t.Fatal("force must overwrite existing config")
	}
}

func TestForcePreservesHackAndResetHackOverwrites(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	edited := map[string]string{
		HackConfigPath:     "custom: dao-config\n",
		"hack/hack-cli.mk": "custom cli\n",
		"hack/hack.mk":     "custom targets\n",
		"hack/.gitignore":  "/custom.yaml\n",
	}
	for name, content := range edited {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	result, err := Run(Options{Root: root, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if containsPath(result.Overwritten, HackConfigPath) || containsPath(result.Overwritten, "hack/hack.mk") {
		t.Fatalf("force must preserve shared hack files: %+v", result.Overwritten)
	}
	for name, content := range edited {
		if got := readProject(t, root, filepath.FromSlash(name)); got != content {
			t.Fatalf("force changed %s", name)
		}
	}

	result, err = Run(Options{Root: root, ResetHack: true})
	if err != nil {
		t.Fatal(err)
	}
	if !containsPath(result.Overwritten, HackConfigPath) || !containsPath(result.Overwritten, "hack/hack.mk") {
		t.Fatalf("reset-hack must recreate shared hack files: %+v", result.Overwritten)
	}
	if got := readProject(t, root, filepath.FromSlash("hack/.gitignore")); got != "/custom.yaml\n" {
		t.Fatal("reset-hack must preserve the user's hack/.gitignore")
	}
}

func TestRunRejectsInvalidEnv(t *testing.T) {
	for _, env := range []string{"../evil", "a b", "a/b"} {
		if _, err := Run(Options{Root: t.TempDir(), Env: env}); err == nil {
			t.Fatalf("env %q should be rejected", env)
		}
	}
}

// TestForcePreservesPasswordKey 覆盖配置时必须沿用原密钥，
// 否则库中所有已保存的密码哈希都会失效。
func TestForcePreservesPasswordKey(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	before := extractLine(t, readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")), "    key:")

	result, err := Run(Options{Root: root, Force: true})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !result.PreservedPasswordKey {
		t.Fatal("result must report the preserved password key")
	}
	after := extractLine(t, readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")), "    key:")
	if before != after {
		t.Fatalf("password key changed on force overwrite: before=%q after=%q", before, after)
	}
}

func TestForcePreservesConfiguredPasswordKey(t *testing.T) {
	for _, check := range []struct {
		source, expected string
	}{
		{`"${APP_PASSWORD_KEY}"`, "${APP_PASSWORD_KEY}"},
		{`'ab"c\d'`, `ab"c\d`},
	} {
		root := t.TempDir()
		if _, err := Run(Options{Root: root}); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, ConfigDir, "config.local.yaml")
		original := "unrelated:\n  key: not-the-password-key\napp:\n  password: {key: " + check.source + "} # comment\n"
		if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
			t.Fatal(err)
		}
		result, err := Run(Options{Root: root, Force: true})
		if err != nil || !result.PreservedPasswordKey {
			t.Fatalf("force install must preserve configured key: %v", err)
		}
		key, err := existingPasswordKey(path)
		if err != nil || key != check.expected {
			t.Fatalf("read preserved key: got %q, expected %q, error %v", key, check.expected, err)
		}
	}
}

func TestForceDoesNotOverwriteUnreadablePasswordKey(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	relative := filepath.Join(ConfigDir, "config.local.yaml")
	path := filepath.Join(root, relative)
	invalid := "app: {password: {key: [do-not-echo]}}\n"
	if err := os.WriteFile(path, []byte(invalid), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Root: root, Force: true}); err == nil || strings.Contains(err.Error(), "do-not-echo") {
		t.Fatalf("expected a safe error for malformed key: %v", err)
	}
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatalf("non-forced install must skip existing file: %v", err)
	}
	if got := readProject(t, root, relative); got != invalid {
		t.Fatal("existing config was changed")
	}
}

// TestForceStillResetsOtherValues 保留密钥不代表保留全部内容；其余项按模板重置。
func TestForceStillResetsOtherValues(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ConfigDir, "config.local.yaml")
	edited := strings.Replace(
		readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")),
		`link: "${DB_DSN}"`,
		`link: "mysql:custom:custom@tcp(10.0.0.5:3306)/customdb"`, 1)
	if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Run(Options{Root: root, Force: true}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")); strings.Contains(content, "customdb") {
		t.Fatal("force overwrite should reset the database link")
	}
}

// TestRunWithoutForceKeepsUserEdits 默认跳过，用户修改不受影响。
func TestRunWithoutForceKeepsUserEdits(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ConfigDir, "config.local.yaml")
	edited := strings.Replace(
		readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")),
		`link: "${DB_DSN}"`,
		`link: "mysql:kept:kept@tcp(10.0.0.9:3306)/keptdb"`, 1)
	if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(result.Created) != 0 || len(result.Overwritten) != 0 {
		t.Fatalf("second install without force must not write: %+v", result)
	}
	if content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")); !strings.Contains(content, "keptdb") {
		t.Fatal("user edit must be preserved")
	}
}

// TestPlanInstallDetectsOverwrite 只有"文件已存在 + 本次要覆盖"才需要确认。
func TestPlanInstallDetectsOverwrite(t *testing.T) {
	root := t.TempDir()

	// 全新目录：无需确认。
	if PlanInstall(Options{Root: root}).RequiresConfirmation() {
		t.Fatal("fresh directory must not require confirmation")
	}

	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}

	// 已有配置但没开 force：会跳过写入，不应打扰用户。
	if PlanInstall(Options{Root: root}).RequiresConfirmation() {
		t.Fatal("skipping must not require confirmation")
	}

	// 已有应用配置且开启 force：需要确认。
	plan := PlanInstall(Options{Root: root, Force: true})
	if !plan.RequiresConfirmation() {
		t.Fatal("force overwrite of existing config must require confirmation")
	}
	if plan.ConfigPath == "" {
		t.Fatal("plan must report the affected config path")
	}
	if len(plan.OverwritePaths) != 2 || !containsPath(plan.OverwritePaths, filepath.Join(CasbinDir, "model.conf")) {
		t.Fatalf("force plan must report config and casbin model: %+v", plan)
	}
	// 安装其他环境不会改动共享 hack 配置。
	if plan := PlanInstall(Options{Root: root, Env: "prod", Force: true}); containsPath(plan.OverwritePaths, HackConfigPath) {
		t.Fatalf("force install for a new environment must preserve hack files: %+v", plan)
	}
	// 只有显式 reset-hack 才确认覆盖共享文件。
	if plan := PlanInstall(Options{Root: root, ResetHack: true}); !plan.RequiresConfirmation() || len(plan.OverwritePaths) != 3 {
		t.Fatalf("reset-hack must confirm overwriting existing hack files: %+v", plan)
	}
}

func TestExistingPasswordKeyPreservesPlaceholder(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(`app:
  password:
    key: "${APP_PASSWORD_KEY}"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	key, err := existingPasswordKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if key != "${APP_PASSWORD_KEY}" {
		t.Fatalf("placeholder was changed to %q", key)
	}
}

func TestExistingPasswordKeyMissingFile(t *testing.T) {
	key, err := existingPasswordKey(filepath.Join(t.TempDir(), "absent.yaml"))
	if err != nil {
		t.Fatalf("missing file must not error: %v", err)
	}
	if key != "" {
		t.Fatalf("key = %q, want empty", key)
	}
}

func TestSanitizeAppName(t *testing.T) {
	tests := map[string]string{
		"my.app":     "my_app",
		"my app":     "my_app",
		"already-ok": "already-ok",
		"___edge___": "edge",
		"中文项目":       "",
		"a..b":       "a_b",
	}
	for input, want := range tests {
		if got := sanitizeAppName(input); got != want {
			t.Fatalf("sanitizeAppName(%q) = %q, want %q", input, got, want)
		}
	}
}

func extractLine(t *testing.T, content, prefix string) string {
	t.Helper()
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	t.Fatalf("line starting with %q not found", prefix)
	return ""
}

func containsPath(paths []string, want string) bool {
	for _, path := range paths {
		if filepath.ToSlash(path) == filepath.ToSlash(want) {
			return true
		}
	}
	return false
}

func TestProductionInstall(t *testing.T) {
	opts := Options{Root: t.TempDir(), Env: "prod"}
	result, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(opts.Root, result.ConfigPath)
	key, err := existingPasswordKey(path)
	if err != nil || key != "${APP_PASSWORD_KEY}" {
		t.Fatalf("prod should use environment key: %v", err)
	}
	ignore := filepath.Join(ConfigDir, ".gitignore")
	if strings.TrimSpace(strings.ReplaceAll(readProject(t, opts.Root, ignore), "\r", "")) != "config.*.yaml\n!config.*.yaml.example" {
		t.Fatal("missing runtime config exclusions")
	}
	if err := os.WriteFile(filepath.Join(opts.Root, ignore), []byte("custom"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("app:\n  password:\n    key: existing-key\n"), 0600); err != nil {
		t.Fatal(err)
	}
	opts.Force = true
	if _, err = Run(opts); err != nil {
		t.Fatal(err)
	}
	key, err = existingPasswordKey(path)
	if err != nil || key != "existing-key" || readProject(t, opts.Root, ignore) != "custom" {
		t.Fatal("force changed existing credentials or ignore rules")
	}
}
