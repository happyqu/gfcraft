package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/happyqu/gfcraft/config"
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
		filepath.Join(CasbinDir, "model.conf"),
		filepath.Join(MigrationsDir, ".gitkeep"),
	} {
		if _, err = os.Stat(filepath.Join(root, relative)); err != nil {
			t.Fatalf("expected %s to exist: %v", relative, err)
		}
	}
	if len(result.Created) != 3 {
		t.Fatalf("created = %v, want 3 files", result.Created)
	}
	if result.Env != "local" {
		t.Fatalf("env = %q, want local", result.Env)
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
// install 生成的随机密钥与清空的 OSS 字段使其余环境变量不再必需。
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
	if !strings.Contains(keyA, `"base64:`){
		t.Fatalf("password key must be quoted base64, got %q", keyA)
	}
	if !strings.HasSuffix(strings.TrimSpace(keyA), `"`) {
		t.Fatalf("password key must end with a closing quote, got %q", keyA)
	}
	if keyA == keyB {
		t.Fatal("each install must generate a distinct key")
	}
}

// TestRunClearsUnusedOSSCredentials 本地安装不应要求 OSS 环境变量。
func TestRunClearsUnusedOSSCredentials(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml"))
	for _, name := range []string{"ALIYUN_OSS_ENDPOINT", "ALIYUN_OSS_ACCESS_KEY_ID", "ALIYUN_OSS_ACCESS_KEY_SECRET", "ALIYUN_OSS_BUCKET"} {
		if strings.Contains(content, "${"+name+"}") {
			t.Fatalf("%s placeholder should be cleared for local install", name)
		}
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
	if len(result.Skipped) != 3 || len(result.Created) != 0 {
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
	if len(result.Overwritten) != 3 {
		t.Fatalf("overwritten = %v, want 3", result.Overwritten)
	}
	if content := readProject(t, root, filepath.Join(ConfigDir, "config.local.yaml")); content == "custom: true\n" {
		t.Fatal("force must overwrite existing config")
	}
}

func TestRunRejectsInvalidEnv(t *testing.T) {
	for _, env := range []string{"../evil", "a b", "a/b"} {
		if _, err := Run(Options{Root: t.TempDir(), Env: env}); err == nil {
			t.Fatalf("env %q should be rejected", env)
		}
	}
}

func TestSanitizeAppName(t *testing.T) {
	tests := map[string]string{
		"my.app":      "my_app",
		"my app":      "my_app",
		"already-ok":  "already-ok",
		"___edge___":  "edge",
		"中文项目":       "",
		"a..b":        "a_b",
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
