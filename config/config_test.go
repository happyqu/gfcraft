package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestParse(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		env  map[string]string
		want Options
		rest string
		fail bool
	}{
		{name: "default", want: Options{"", filepath.Join("manifest", "config", "config.local.yaml")}},
		{name: "file only", args: []string{"version", "--config=/etc/gfcraft/config.yaml"}, want: Options{"", "/etc/gfcraft/config.yaml"}, rest: "version"},
		{name: "file env variable only", env: map[string]string{"APP_CONFIG": "external.yaml"}, want: Options{"", "external.yaml"}},
		{name: "environment", env: map[string]string{"APP_ENV": "test", "APP_CONFIG": "external.yaml"}, want: Options{"test", "external.yaml"}},
		{name: "cli overrides env", args: []string{"--env=prod", "migrate:status", "--config", "prod.yaml", "--verbose"}, env: map[string]string{"APP_ENV": "test", "APP_CONFIG": "test.yaml"}, want: Options{"prod", "prod.yaml"}, rest: "migrate:status --verbose"},
		{name: "after command", args: []string{"version", "--env", "test"}, want: Options{"test", filepath.Join("manifest", "config", "config.test.yaml")}, rest: "version"},
		{name: "custom env", args: []string{"--env=uat-cn"}, want: Options{"uat-cn", filepath.Join("manifest", "config", "config.uat-cn.yaml")}},
		{name: "case preserved", args: []string{"--env=UAT"}, want: Options{"UAT", filepath.Join("manifest", "config", "config.UAT.yaml")}},
		{name: "unicode", args: []string{"--env=联调"}, want: Options{"联调", filepath.Join("manifest", "config", "config.联调.yaml")}},
		{name: "traversal", args: []string{"--env=../prod"}, fail: true},
		{name: "windows traversal", args: []string{`--env=..\prod`}, fail: true},
		{name: "separator env", env: map[string]string{"APP_ENV": "team/prod"}, fail: true},
		{name: "windows filename", args: []string{"--env=team:prod"}, fail: true},
		{name: "explicit file bypasses filename restriction", args: []string{"--env=team/prod", "--config=external.yaml"}, want: Options{"team/prod", "external.yaml"}},
		{name: "surrounding whitespace", args: []string{"--env= uat "}, fail: true},
		{name: "env whitespace", env: map[string]string{"APP_ENV": "uat "}, fail: true},
		{name: "control character", args: []string{"--env=uat\ncn"}, fail: true},
		{name: "empty env", args: []string{"--env="}, fail: true},
		{name: "missing path", args: []string{"--config", "--env=test"}, fail: true},
		{name: "separator", args: []string{"version", "--", "--env=prod"}, want: Options{"", filepath.Join("manifest", "config", "config.local.yaml")}, rest: "version -- --env=prod"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, rest, err := Parse(test.args, func(key string) string { return test.env[key] })
			if (err != nil) != test.fail {
				t.Fatalf("error = %v", err)
			}
			if !test.fail && (got != test.want || strings.Join(rest, " ") != test.rest) {
				t.Fatalf("got %+v %v, want %+v %s", got, rest, test.want, test.rest)
			}
		})
	}
}

func TestLoadIsolationAndSnapshot(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "config.yaml")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("app:\n  env: test\nversion: test-version\n")
	adapter, _, err := Load(ctx, Options{"test", path})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(ctx, Options{"", path}); err != nil {
		t.Fatalf("file-only configuration must use app.env: %v", err)
	}
	write("app:\n  env: prod\nversion: production-version\n")
	if got, _ := adapter.Get(ctx, "version"); got != "test-version" {
		t.Fatalf("snapshot changed: %v", got)
	}
	if _, _, err := Load(ctx, Options{"test", path}); err == nil {
		t.Fatal("accepted mismatched environment")
	}
	if _, _, err := Load(ctx, Options{"test", path + ".missing"}); err == nil {
		t.Fatal("missing file must not fall back")
	}
	write("version: no-environment\n")
	if _, _, err := Load(ctx, Options{"dev", path}); err == nil {
		t.Fatal("accepted missing app.env")
	}
	write("app: [\nsecret: do-not-print-this\n")
	if _, _, err := Load(ctx, Options{"test", path}); err == nil || strings.Contains(err.Error(), "do-not-print-this") {
		t.Fatalf("unsafe syntax error: %v", err)
	}
}

func TestCustomAndInvalidConfiguredEnvironments(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "arbitrary-filename.yaml")
	for _, test := range []struct {
		content  string
		selected string
		fail     bool
	}{
		{"app:\n  env: uat-cn\n", "", false},
		{"app:\n  env: UAT\n", "UAT", false},
		{"app:\n  env: UAT\n", "uat", true},
		{"app:\n  env: 联调\n", "", false},
		{"app:\n  env: team/prod\n", "", false},
		{`{"app":{"env":""}}`, "", true},
		{`{"app":{"env":" uat"}}`, "", true},
		{`{"app":{"env":"uat\ncn"}}`, "", true},
		{`{"app":{"env":123}}`, "", true},
		{`{"app":{"env":true}}`, "", true},
		{`{"app":{"env":["uat"]}}`, "", true},
		{`{"app":{}}`, "", true},
	} {
		if err := os.WriteFile(path, []byte(test.content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Load(ctx, Options{test.selected, path}); (err != nil) != test.fail {
			t.Errorf("content=%s selected=%q error=%v", test.content, test.selected, err)
		}
	}
}

func TestRedisPrefixes(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	ctx := context.Background()
	for _, test := range []struct {
		name, config, base string
	}{
		{"production", "app:\n  env: prod\nredis:\n  prefix: billing\n", "billing:prod:"},
		{"custom environment", "app:\n  env: UAT\nredis:\n  prefix: billing\n", "billing:UAT:"},
		{"trailing colon", "app:\n  env: local\nredis:\n  prefix: 'gfcraft:'\n", "gfcraft:local:"},
		{"empty prefix", "app:\n  env: prod\nredis:\n  prefix: ''\n", "prod:"},
		{"missing prefix", "app:\n  env: prod\n", "prod:"},
		{"no configuration", "version: test\n", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			adapter, err := gcfg.NewAdapterContent(test.config)
			if err != nil {
				t.Fatal(err)
			}
			g.Cfg().SetAdapter(adapter)
			if got := RedisKey(ctx, "schedule:task:demo"); got != test.base+"schedule:task:demo" {
				t.Fatalf("RedisKey = %q, want %q", got, test.base+"schedule:task:demo")
			}
			for _, purpose := range []string{"cache", "session"} {
				if got := RedisPrefix(ctx, purpose); got != test.base+purpose+":" {
					t.Fatalf("RedisPrefix(%q) = %q, want %q", purpose, got, test.base+purpose+":")
				}
			}
		})
	}
}

func TestExampleRedisPrefixFollowsAppName(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	ctx := context.Background()
	for _, env := range []string{"local", "dev", "test", "prod"} {
		t.Run(env, func(t *testing.T) {
			// 包目录为 <repo>/config，仓库根在其上一级。
	path := filepath.Join("..", "manifest", "config", "config."+env+".yaml.example")
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// 只改应用名，验证模板中的 Redis 前缀同步更新。
			adapter, err := gcfg.NewAdapterContent(strings.Replace(string(content), `"gfcraft"`, `"billing-admin"`, 1))
			if err != nil {
				t.Fatal(err)
			}
			g.Cfg().SetAdapter(adapter)
			if got, want := RedisPrefix(ctx, "cache"), "billing-admin:"+env+":cache:"; got != want {
				t.Fatalf("RedisPrefix = %q, want %q", got, want)
			}
		})
	}
}

func TestInitialize(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.yaml")
	if err := os.WriteFile(path, []byte("app:\n  app_name: billing-admin\n  env: test\nversion: selected-config\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(ctx, Options{"", path}); err != nil {
		t.Fatal(err)
	}
	if got := g.Cfg().MustGet(ctx, "version").String(); got != "selected-config" {
		t.Fatal(got)
	}
	if got := g.Cfg().MustGet(ctx, "app.app_name").String(); got != "billing-admin" {
		t.Fatal(got)
	}
}

func TestLoadExpandsEnvironmentAcrossModules(t *testing.T) {
	t.Setenv("TEST_CONFIG_ENV", "test")
	t.Setenv("TEST_CONFIG_NAME", "billing")
	t.Setenv("TEST_CONFIG_SECRET", "0012: # \"quote\"\n${NOT_EXPANDED}")
	t.Setenv("TEST_CONFIG_PORT", "3306")
	t.Setenv("TEST_CONFIG_ENABLED", "true")
	t.Setenv("TEST_CONFIG_EMPTY", "")
	t.Setenv("ALIYUN_OSS_ACCESS_KEY_SECRET", "must-not-be-read")
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := `
app:
  env: ${TEST_CONFIG_ENV}
  app_name: &appName ${TEST_CONFIG_NAME}
database:
  default:
    link: "mysql:user:${TEST_CONFIG_SECRET}@tcp(db:3306)/test"
    port: !!int ${TEST_CONFIG_PORT}
redis:
  prefix: *appName
  default:
    password: ${TEST_CONFIG_SECRET}
    db: 0
storage:
  disks:
    oss:
      driver: oss
      accessKeyID: ${TEST_CONFIG_PORT}
      accessKeySecret: ""
      securityToken: ${TEST_CONFIG_EMPTY}
      prefix: "${TEST_CONFIG_NAME}/${TEST_CONFIG_ENV}"
business:
  appSecret: ${TEST_CONFIG_SECRET}
example:
  enabled: !!bool ${TEST_CONFIG_ENABLED}
  values: [literal, "${TEST_CONFIG_NAME}"]
  literal: "$HOME"
  native: true
# ${COMMENT_ONLY_MISSING}
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	adapter, _, err := Load(ctx, Options{"test", path})
	if err != nil {
		t.Fatal(err)
	}
	cfg := gcfg.NewWithAdapter(adapter)
	secret := os.Getenv("TEST_CONFIG_SECRET")
	for key, want := range map[string]string{
		"app.env": "test",
		"app.app_name": "billing",
		"redis.prefix": "billing",
		"redis.default.password": secret,
		"database.default.link": "mysql:user:"+secret+"@tcp(db:3306)/test",
		"storage.disks.oss.accessKeyID": "3306",
		"storage.disks.oss.accessKeySecret": "",
		"storage.disks.oss.securityToken": "",
		"storage.disks.oss.prefix": "billing/test",
		"business.appSecret": secret,
		"example.values.1": "billing",
		"example.literal": "$HOME",
	} {
		got, ok := cfg.MustGet(ctx, key).Val().(string)
		if !ok || got != want {
			t.Fatalf("configuration field %s did not preserve the expected string", key)
		}
	}
	if got := cfg.MustGet(ctx, "database.default.port"); got.Int() != 3306 {
		t.Fatal("typed integer not resolved")
	}
	if got, ok := cfg.MustGet(ctx, "example.enabled").Val().(bool); !ok || !got {
		t.Fatal("typed boolean not resolved")
	}
	t.Setenv("TEST_CONFIG_NAME", "changed")
	if got := cfg.MustGet(ctx, "app.app_name").String(); got != "billing" {
		t.Fatal("configuration must be a startup snapshot")
	}
}

func TestLoadDefaultsMissingEnvironment(t *testing.T) {
	t.Setenv("TEST_CONFIG_UNSET", "")
	if err := os.Unsetenv("TEST_CONFIG_UNSET"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := `
app:
  env: test
storage:
  default: local
  disks:
    oss:
      endpoint: ${TEST_CONFIG_UNSET}
      prefix: "uploads${TEST_CONFIG_UNSET}/images"
example:
  retries: !!int ${TEST_CONFIG_UNSET}
  enabled: !!bool ${TEST_CONFIG_UNSET}
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	adapter, _, err := Load(ctx, Options{"test", path})
	if err != nil {
		t.Fatal(err)
	}
	cfg := gcfg.NewWithAdapter(adapter)
	for key, want := range map[string]any{
		"storage.disks.oss.endpoint": "",
		"storage.disks.oss.prefix":   "uploads/images",
		"example.retries":            0,
		"example.enabled":            false,
	} {
		if got := cfg.MustGet(ctx, key).Val(); got != want {
			t.Fatalf("%s = %#v (%T), want %#v (%T)", key, got, got, want, want)
		}
	}
}

func TestLoadRejectsInvalidTypedEnvironmentWithoutLeakingValue(t *testing.T) {
	t.Setenv("TEST_CONFIG_INVALID_INT", "do-not-print-this")
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "app:\n  env: test\nexample:\n  port: !!int ${TEST_CONFIG_INVALID_INT}\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, err := Load(context.Background(), Options{"test", path})
	if err == nil || strings.Contains(err.Error(), "do-not-print-this") {
		t.Fatalf("invalid typed environment error = %v", err)
	}
}
