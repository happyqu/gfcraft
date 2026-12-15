package cmd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/config"
)

func TestInstallUsesSelectedEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	options, args, err := config.Parse([]string{"install", "--env=prod"}, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), append([]string{"gfcraft"}, args...), options.Env); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("manifest", "config")
	prod, err := os.ReadFile(filepath.Join(dir, "config.prod.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prod), `env: "prod"`) || !strings.Contains(string(prod), "secure: true") {
		t.Fatal("install did not use the prod template")
	}
	if _, err := os.Stat(filepath.Join(dir, "config.local.yaml")); !os.IsNotExist(err) {
		t.Fatalf("unexpected local config: %v", err)
	}
}

func TestInstallUsesDispatchedFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	run := func(args ...string) {
		t.Helper()
		if err := Run(t.Context(), append([]string{"gfcraft", "install"}, args...), "local"); err != nil {
			t.Fatal(err)
		}
	}
	run()
	path := filepath.Join("manifest", "config", "config.local.yaml")
	original := []byte("app: {password: {key: 'fixture'}} # custom config\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--force=false", "--yes"},
		{"--", "--force", "--yes"},
		{"--app-name", "--force", "--yes"},
	} {
		run(args...)
		got, err := os.ReadFile(path)
		if err != nil || string(got) != string(original) {
			t.Fatalf("install %v unexpectedly overwrote config: %v", args, err)
		}
	}
	run("--force", "--yes")
	got, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(got), "# custom config") || !strings.Contains(string(got), `key: "fixture"`) {
		t.Fatalf("explicit --force --yes must replace config and preserve password key: %v", err)
	}
}

func TestMenuDryRunFlag(t *testing.T) {
	parser, err := gcmd.ParseArgs([]string{"menu:sync", "--dry-run", "--module=system"}, map[string]bool{"dry-run": false, "module": true})
	if err != nil {
		t.Fatal(err)
	}
	if parser.GetOpt("dry-run") == nil || parser.GetOpt("module").String() != "system" {
		t.Fatal("菜单预览参数未正确识别")
	}
}

func TestAdminPasswordEnvironment(t *testing.T) {
	t.Setenv("GFCRAFT_ADMIN_PASSWORD", "test-password")
	t.Setenv("GOADMIN_ADMIN_PASSWORD", "legacy-password")
	password, err := readAdminPassword()
	if err != nil || string(password) != "test-password" {
		t.Fatal("未读取自动化部署密码")
	}
	clear(password)
	t.Setenv("GFCRAFT_ADMIN_PASSWORD", "")
	if _, err := readAdminPassword(); err == nil {
		t.Fatal("接受了空密码环境变量")
	}
}

func TestAdminResetPasswordRequiresUsername(t *testing.T) {
	t.Setenv("GFCRAFT_ADMIN_PASSWORD", "")
	_, err := Main.RunWithSpecificArgs(context.Background(), []string{"gfcraft", "admin:reset-password"})
	if err == nil || err.Error() != "必须指定 --username" {
		t.Fatalf("预期提示缺少用户名，实际错误 %v", err)
	}
}

func TestLegacyAdminPasswordEnvironment(t *testing.T) {
	t.Setenv("GFCRAFT_ADMIN_PASSWORD", "")
	if err := os.Unsetenv("GFCRAFT_ADMIN_PASSWORD"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOADMIN_ADMIN_PASSWORD", "legacy-password")
	password, err := readAdminPassword()
	if err != nil || string(password) != "legacy-password" {
		t.Fatalf("legacy deployment variable not accepted: %v", err)
	}
	clear(password)
}
