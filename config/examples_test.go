package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
)

// TestConfigExamplesUseEnvPlaceholders 示例配置不得包含明文凭据。
func TestConfigExamplesUseEnvPlaceholders(t *testing.T) {
	// 只检测具体的明文凭据特征；password/key 本身是合法配置键名，不在此列。
	forbidden := []string{"123456", "REPLACE_ME", "change-this"}
	for _, env := range []string{"local", "dev", "test", "prod"} {
		path := filepath.Join("..", "manifest", "config", "config."+env+".yaml.example")
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		text := string(content)
		for _, needle := range forbidden {
			if strings.Contains(text, needle) {
				t.Fatalf("%s contains plaintext credential marker %q", path, needle)
			}
		}
		// DSN 与密码预哈希密钥必须是占位符，不能出现带口令的字面量。
		if strings.Contains(text, "link: \"mysql:") {
			t.Fatalf("%s has a literal DSN; use ${DB_DSN}", path)
		}
		for _, placeholder := range []string{"${DB_DSN}", "${APP_PASSWORD_KEY}"} {
			if !strings.Contains(text, placeholder) {
				t.Fatalf("%s missing required placeholder %s", path, placeholder)
			}
		}
	}
}

// TestConfigExamplesLoadWithEnv 示例配置在提供环境变量后能完整加载。
func TestConfigExamplesLoadWithEnv(t *testing.T) {
	t.Setenv("DB_DSN", "mysql:user:secret@tcp(127.0.0.1:3306)/demo?charset=utf8mb4")
	t.Setenv("APP_PASSWORD_KEY", "unit-test-key")

	previous := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })

	for _, env := range []string{"local", "dev", "test", "prod"} {
		t.Run(env, func(t *testing.T) {
			path := filepath.Join("..", "manifest", "config", "config."+env+".yaml.example")
			adapter, _, err := Load(t.Context(), Options{File: path})
			if err != nil {
				t.Fatalf("Load(%s) failed: %v", path, err)
			}
			g.Cfg().SetAdapter(adapter)

			dsn := g.Cfg().MustGet(t.Context(), "database.default.link").String()
			if !strings.Contains(dsn, "user:secret") {
				t.Fatalf("database link was not expanded: %q", dsn)
			}
			if strings.Contains(dsn, "${") {
				t.Fatalf("database link still contains placeholder: %q", dsn)
			}

			key := g.Cfg().MustGet(t.Context(), "app.password.key").String()
			if key != "unit-test-key" {
				t.Fatalf("app.password.key = %q, want env value", key)
			}
		})
	}
}

func TestMissingPasswordKeyPlaceholder(t *testing.T) {
	t.Setenv("APP_PASSWORD_KEY", "")
	if _, err := expandConfigEnv([]byte("app:\n  password:\n    key: ${APP_PASSWORD_KEY}\n")); err == nil {
		t.Fatal("expected an error for missing password key")
	}
}
