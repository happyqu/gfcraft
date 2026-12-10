package cmd

import (
	"os"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

func TestMySQLAdminResetPassword(t *testing.T) {
	db := mysqltest.New(t)
	ctx := t.Context()
	if err := migration.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	config, err := mysqltest.ParseConfig(os.Getenv("GOADMIN_BOOTSTRAP_TEST_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT DATABASE()").Scan(&config.Name); err != nil {
		t.Fatal(err)
	}
	previousDB := gdb.GetAllConfig()
	if err := gdb.SetConfig(gdb.Config{"default": {config}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gdb.SetConfig(previousDB) })

	previousConfig := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(`
app:
  password:
    key: reset-password-integration-test
    cost: 4
adminx:
  passwordComplexity:
    enabled: true
`)
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previousConfig) })

	const oldPassword = "Before123!"
	const newPassword = "After123!"
	originalHash, err := hashutil.Password(ctx, oldPassword)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO sys_user(username,password,status,deleted_at) VALUES
		('ab',?,0,NULL),('other',?,1,NULL),('deleted',?,1,CURRENT_TIMESTAMP)`, originalHash, originalHash, originalHash); err != nil {
		t.Fatal(err)
	}

	run := func(t *testing.T, username, password string) error {
		t.Helper()
		t.Setenv("GOADMIN_ADMIN_PASSWORD", password)
		_, err := Main.RunWithSpecificArgs(t.Context(), []string{"go-admin", "admin:reset-password", "--username=" + username})
		return err
	}
	readUser := func(t *testing.T, username string) (string, int) {
		t.Helper()
		var passwordHash string
		var status int
		if err := db.QueryRow("SELECT password,status FROM sys_user WHERE username=?", username).Scan(&passwordHash, &status); err != nil {
			t.Fatal(err)
		}
		return passwordHash, status
	}
	for _, testCase := range []struct{ name, username, password, wantError string }{
		{"账号不存在", "missing", newPassword, "不存在或已删除"},
		{"账号已软删除", "deleted", newPassword, "不存在或已删除"},
		{"密码不符合复杂度", "ab", "weakpass", "密码必须包含大写字母"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if err := run(t, testCase.username, testCase.password); err == nil || !strings.Contains(err.Error(), testCase.wantError) {
				t.Fatalf("预期错误包含 %q，实际错误 %v", testCase.wantError, err)
			}
		})
	}
	if stored, _ := readUser(t, "ab"); stored != originalHash {
		t.Fatal("不符合复杂度的密码改变了原有密码")
	}
	if err := run(t, "ab", newPassword); err != nil {
		t.Fatal(err)
	}
	stored, status := readUser(t, "ab")
	if status != 0 {
		t.Fatal("重置密码改变了账号状态")
	}
	if ok, err := hashutil.VerifyPassword(ctx, newPassword, stored); err != nil || !ok {
		t.Fatalf("新密码无法通过验证: %v", err)
	}
	if ok, err := hashutil.VerifyPassword(ctx, oldPassword, stored); err != nil || ok {
		t.Fatalf("旧密码校验结果异常: ok=%t err=%v", ok, err)
	}
	for _, username := range []string{"other", "deleted"} {
		if stored, _ := readUser(t, username); stored != originalHash {
			t.Fatalf("其他账号 %q 的密码被修改", username)
		}
	}
}
