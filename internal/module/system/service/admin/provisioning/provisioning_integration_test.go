package provisioning

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/internal/database/migration"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

// policyVersionRedis 只记录权限版本通知，不连接外部 Redis。
type policyVersionRedis struct {
	gredis.Adapter
	t     *testing.T
	calls int
}

func (r *policyVersionRedis) Do(_ context.Context, command string, args ...any) (*gvar.Var, error) {
	r.t.Helper()
	if command != "SET" || len(args) != 2 {
		r.t.Fatalf("unexpected policy notification: %s %v", command, args)
	}
	r.calls++
	return gvar.New("OK"), nil
}

// configureProvisioningTest 为初始化测试提供独立配置和内存通知替身。
// 创建 Redis 客户端只初始化适配器，实际命令全部由替身接管。
func configureProvisioningTest(t *testing.T, zone string) *policyVersionRedis {
	t.Helper()
	previous := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(`
app:
  timezone: %q
  password:
    key: integration-test-key
    cost: 4
casbin:
  redisGroup: provisioning-policy-test
redis:
  provisioning-policy-test:
    address: "127.0.0.1:1"
`, zone))
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	client := g.Redis("provisioning-policy-test")
	original := client.GetAdapter()
	recorder := &policyVersionRedis{Adapter: original, t: t}
	client.SetAdapter(recorder)
	t.Cleanup(func() { client.SetAdapter(original) })
	return recorder
}

// 无需 MySQL 也验证通知配置，避免数据库测试跳过时遗漏 Redis 配置回归。
func TestPolicyVersionNotificationUsesIsolatedRedis(t *testing.T) {
	recorder := configureProvisioningTest(t, "Asia/Shanghai")
	coreCasbin.PublishPolicyVersion(context.Background())
	if recorder.calls != 1 {
		t.Fatalf("policy notifications = %d, want 1", recorder.calls)
	}
}

func count(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCreateAdminRequiresMFAEmail(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	defer g.Cfg().SetAdapter(previous)
	adapter, err := gcfg.NewAdapterContent("adminx:\n  login:\n    emailMFA:\n      enabled: true\n")
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	for _, email := range []string{"", "bad-address", "Alice <alice@example.com>"} {
		if _, err := CreateAdmin(t.Context(), nil, "admin", "test-password", email); err == nil || !strings.Contains(err.Error(), "--email") {
			t.Fatalf("email %q: %v", email, err)
		}
	}
}

func TestMySQLFreshInitialization(t *testing.T) {
	db := mysqltest.New(t)
	ctx := context.Background()
	notifications := configureProvisioningTest(t, "Asia/Shanghai")
	statuses, err := migration.MigrationStatuses(ctx, db)
	if err != nil || len(statuses) == 0 {
		t.Fatalf("status: %+v %v", statuses, err)
	}
	for _, status := range statuses {
		if status.State != "pending" {
			t.Fatalf("fresh migration %s has status %s, want pending", status.Name, status.State)
		}
	}
	if count(t, db, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE()") != 0 {
		t.Fatal("status wrote to database")
	}
	if SeedSystem(ctx, db) == nil {
		t.Fatal("seed accepted unmigrated schema")
	}
	if err = migration.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err = migration.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if got := count(t, db, "SELECT COUNT(*) FROM sys_schema_migration WHERE state='applied'"); got != len(statuses) {
		t.Fatalf("applied migrations = %d, want %d", got, len(statuses))
	}
	if count(t, db, "SELECT COUNT(*) FROM sys_user") != 0 {
		t.Fatal("baseline created predefined users")
	}
	if err = SeedSystem(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err = SeedSystem(ctx, db); err != nil {
		t.Fatal(err)
	}
	if count(t, db, "SELECT COUNT(*) FROM sys_role") != 3 || count(t, db, "SELECT COUNT(*) FROM casbin_rule") != 1 {
		t.Fatal("seed duplicated or granted ordinary roles")
	}
	id, err := CreateAdmin(ctx, db, "admin", "test-password", "admin@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if count(t, db, "SELECT COUNT(*) FROM sys_user WHERE email='admin@example.com'") != 1 {
		t.Fatal("missing administrator email")
	}
	var stored string
	if err = db.QueryRow("SELECT password FROM sys_user WHERE id=?", id).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "test-password" {
		t.Fatal("plaintext password stored")
	}
	if ok, err := hashutil.VerifyPassword(ctx, "test-password", stored); err != nil || !ok {
		t.Fatalf("login password incompatible: %v", err)
	}
	if _, err = CreateAdmin(ctx, db, "admin", "replacement-password", ""); err == nil {
		t.Fatal("existing account overwritten")
	}
	var unchanged string
	db.QueryRow("SELECT password FROM sys_user WHERE id=?", id).Scan(&unchanged)
	if unchanged != stored {
		t.Fatal("duplicate create reset password")
	}
	if count(t, db, "SELECT COUNT(*) FROM sys_user_role ur JOIN sys_role r ON ur.role_id=r.id WHERE r.code='admin:administrator'") != 1 {
		t.Fatal("administrator role not bound")
	}
	var role string
	if err = db.QueryRow("SELECT v1 FROM casbin_rule WHERE ptype='g' AND v0=?", gconvSubject(id)).Scan(&role); err != nil || role != "role:admin:administrator" {
		t.Fatalf("RBAC binding: %s %v", role, err)
	}
	if err = SeedSystem(ctx, db); err != nil {
		t.Fatal(err)
	}
	if count(t, db, "SELECT COUNT(*) FROM casbin_rule") != 2 {
		t.Fatal("seed changed user grants")
	}
	// 故意让角色关联写入失败，验证账号创建事务不会留下半初始化用户。
	if _, err = db.Exec("CREATE TRIGGER reject_test_role BEFORE INSERT ON sys_user_role FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='integration failure'"); err != nil {
		t.Fatal(err)
	}
	if _, err = CreateAdmin(ctx, db, "rollback-admin", "test-password", ""); err == nil {
		t.Fatal("忽略了角色关联写入失败")
	}
	if count(t, db, "SELECT COUNT(*) FROM sys_user WHERE username='rollback-admin'") != 0 {
		t.Fatal("失败事务留下了管理员账号")
	}
	if notifications.calls != 4 {
		t.Fatalf("policy notifications = %d, want 4 successful operations only", notifications.calls)
	}
}

func TestMySQLBusinessTimestampsUseApplicationTimezone(t *testing.T) {
	for _, zone := range []string{"Asia/Shanghai", "UTC"} {
		t.Run(zone, func(t *testing.T) {
			db := mysqltest.New(t)
			// 固定一个 UTC 数据库会话，验证时间不受数据库会话时区影响。
			db.SetMaxOpenConns(1)
			if _, err := db.Exec("SET time_zone = '+00:00'"); err != nil {
				t.Fatal(err)
			}
			notifications := configureProvisioningTest(t, zone)
			ctx := context.Background()
			if err := migration.Migrate(ctx, db); err != nil {
				t.Fatal(err)
			}
			location, err := time.LoadLocation(zone)
			if err != nil {
				t.Fatal(err)
			}
			lower := time.Now().In(location).Add(-time.Second).Format(time.DateTime)
			if err = SeedSystem(ctx, db); err != nil {
				t.Fatal(err)
			}
			if _, err = CreateAdmin(ctx, db, "admin", "test-password", ""); err != nil {
				t.Fatal(err)
			}
			if notifications.calls != 2 {
				t.Fatalf("policy notifications = %d, want 2", notifications.calls)
			}
			upper := time.Now().In(location).Add(time.Second).Format(time.DateTime)
			for _, table := range []string{"sys_role", "sys_user", "sys_user_role"} {
				rows, err := db.Query("SELECT DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'), DATE_FORMAT(updated_at,'%Y-%m-%d %H:%i:%s') FROM " + table)
				if err != nil {
					t.Fatal(err)
				}
				for rows.Next() {
					var created, updated string
					if err = rows.Scan(&created, &updated); err != nil {
						rows.Close()
						t.Fatal(err)
					}
					if created < lower || created > upper || updated != created {
						rows.Close()
						t.Fatalf("%s 的时间未按 %s 写入: created=%s updated=%s, 期望范围 %s 至 %s", table, zone, created, updated, lower, upper)
					}
				}
				err = rows.Err()
				rows.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func gconvSubject(id int64) string { return "admin:user:" + strconv.FormatInt(id, 10) }
