package cmd

import (
	"context"
	"os"
	"testing"

	"github.com/gogf/gf/v2/os/gcmd"
)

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
