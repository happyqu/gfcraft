package auth

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/provisioning"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

func TestMySQLFreezeAndRecover(t *testing.T) {
	addr := os.Getenv("CACHE_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set CACHE_TEST_REDIS_ADDR for Redis integration")
	}
	db := mysqltest.New(t)
	ctx := t.Context()
	if err := migration.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	config, err := mysqltest.ParseConfig(os.Getenv("GFCRAFT_BOOTSTRAP_TEST_DSN"))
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
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(`
redis:
  prefix: freeze%d
  cache:
    address: %q
    maintNotifications: false
app:
  password:
    key: reset-password-integration-test
    cost: 4
adminx:
  login:
    passwordChange:
      enabled: true
  passwordComplexity:
    enabled: true
`, time.Now().UnixNano(), addr))
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previousConfig) })

	if _, err := db.Exec("INSERT INTO sys_user(username,password,email,status) VALUES ('alice','old','alice@example.com',1)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO sys_user(username,password,status) VALUES ('no-email','old',1)"); err != nil {
		t.Fatal(err)
	}
	initial, err := FindLoginAccount(ctx, "no-email")
	if err != nil {
		t.Fatal(err)
	}
	newHash, err := password.Hash(ctx, "Changed123!")
	if err != nil {
		t.Fatal(err)
	}
	if err := applyPasswordChange(ctx, initial, newHash, false); err != nil {
		t.Fatal(err)
	}
	changed, err := FindLoginAccount(ctx, "no-email")
	if err != nil || changed.user.PasswordChangedAt == nil || changed.user.Password != newHash {
		t.Fatal("NULL email password change failed", err)
	}
	for _, email := range []string{"alice@example.com", "wrong@example.com"} {
		calls := 0
		for range 2 {
			res, err := requestRecoveryCode(ctx, "alice", email, func() {
				calls++
				sendRecoveryCode("alice", email, emailConfig{}) // 缺失 SMTP 参数，模拟发送失败。
			})
			if err != nil || res == nil || res.Reset {
				t.Fatal("unexpected recovery response", err)
			}
		}
		if calls != 1 {
			t.Fatalf("expected one dispatch, got %d", calls)
		}
	}
	a, err := FindLoginAccount(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if required, err := password.ChangeRequired(ctx, a.user); err != nil || !required {
		t.Fatal("initial password accepted", err)
	}
	if err := recordPasswordFailure(ctx, a, 2, 10*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	if err := recordPasswordFailure(ctx, a, 2, time.Second); err != nil {
		t.Fatal(err)
	}
	if err := recordPasswordFailure(ctx, a, 2, time.Minute); err == nil || !strings.Contains(err.Error(), "冻结") {
		t.Fatalf("threshold: %v", err)
	}
	if _, err := db.Exec("UPDATE sys_user SET is_frozen=1 WHERE username='no-email'"); err != nil {
		t.Fatal(err)
	}
	for _, username := range []string{"alice", "no-email"} {
		if _, err := FindLoginAccount(ctx, username); err == nil || err.Error() != "账号已冻结，请尝试找回密码或联系管理员重置密码" {
			t.Fatalf("unexpected frozen message for %s: %v", username, err)
		}
	}
	time.Sleep(1100 * time.Millisecond) // 窗口过期不能解除冻结。
	if _, err := FindLoginAccount(ctx, "alice"); err == nil {
		t.Fatal("frozen account allowed")
	}
	if err := resetRecoveredPassword(ctx, a, "weak"); err == nil {
		t.Fatal("weak password accepted")
	}
	if _, err := FindLoginAccount(ctx, "alice"); err == nil {
		t.Fatal("failed reset unlocked account")
	}
	if err := resetRecoveredPassword(ctx, a, "After123!"); err != nil {
		t.Fatal(err)
	}
	if err := recordPasswordFailure(ctx, a, 1, time.Minute); err != nil {
		t.Fatal(err)
	}
	current, err := FindLoginAccount(ctx, "alice")
	if err != nil || current.user.LoginFailures != 0 {
		t.Fatalf("reset failed: %v", err)
	}
	if required, err := password.ChangeRequired(ctx, current.user); err != nil || required {
		t.Fatal("changed password rejected", err)
	}
	if ok, err := hashutil.VerifyPassword(ctx, "After123!", current.user.Password); err != nil || !ok {
		t.Fatal("new password invalid", err)
	}
	if err := resetRecoveredPassword(ctx, a, "Stale123!"); err == nil {
		t.Fatal("stale recovery accepted")
	}
	if _, err := db.Exec("UPDATE sys_user SET password_changed_at=DATE_SUB(NOW(),INTERVAL 91 DAY) WHERE username='alice'"); err != nil {
		t.Fatal(err)
	}
	expired, err := FindLoginAccount(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if required, err := password.ChangeRequired(ctx, expired.user); err != nil || !required {
		t.Fatal("expired password accepted", err)
	}
	hash, err := password.Hash(ctx, "Renewed123!")
	if err != nil {
		t.Fatal(err)
	}
	if err := applyPasswordChange(ctx, expired, hash, false); err != nil {
		t.Fatal(err)
	}
	renewed, err := FindLoginAccount(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if required, err := password.ChangeRequired(ctx, renewed.user); err != nil || required {
		t.Fatal("renewed password rejected", err)
	}
	if err := provisioning.ResetAdminPassword(ctx, "alice", "Temporary123!"); err != nil {
		t.Fatal(err)
	}
	reset, err := FindLoginAccount(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if reset.user.PasswordChangedAt != nil {
		t.Fatal("admin reset did not clear password_changed_at")
	}
}

func TestForgotPasswordEnabledStrict(t *testing.T) {
	old := g.Cfg().GetAdapter()
	defer g.Cfg().SetAdapter(old)
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"{}", true}, {"{enabled: true}", true}, {"{enabled: false}", false},
		{"{enabled: flase}", false}, {`{enabled: "true"}`, false}, {"{enabled: 1}", false},
		{"{enabled: null}", false}, {"{enabled: [true]}", false}, {"false", false}, {"null", false},
	} {
		t.Run(tc.value, func(t *testing.T) {
			adapter, err := gcfg.NewAdapterContent("adminx:\n  login:\n    forgotPassword: " + tc.value + "\n")
			if err != nil {
				t.Fatal(err)
			}
			g.Cfg().SetAdapter(adapter)
			if got := ForgotPasswordEnabled(t.Context()); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if !tc.want && frozenError(t.Context()).Error() != "账号已冻结，请联系管理员重置密码" {
				t.Fatal("unexpected recovery hint")
			}
		})
	}
}
