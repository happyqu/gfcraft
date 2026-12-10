package casbin

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/happyqu/gfcraft/internal/model/entity"
)

func TestDelegationBoundaries(t *testing.T) {
	for _, tt := range []struct {
		grant, requested string
		allowed          bool
	}{
		{"admin:sys:user:query", "admin:sys:user:query", true},
		{"admin:sys:user:query", "admin:sys:user:update", false},
		{"admin:sys:user:*", "admin:sys:user:delete", true},
		{"admin:sys:*", "admin:sys:user:*", true},
		{"admin:sys:user:query", "admin:sys:user:*", false},
		{"admin:*", "*", false},
		{"admin:*", "member:coupon:use", false},
		{"*", "admin:*", true},
	} {
		if got := CoversPermissions([]string{tt.grant}, []string{tt.requested}); got != tt.allowed {
			t.Errorf("授权 %q 委派 %q：得到 %v，期望 %v", tt.grant, tt.requested, got, tt.allowed)
		}
	}
}

func TestOnlyCanonicalEnabledAdminRolesAreLoaded(t *testing.T) {
	roles := []*entity.SysRole{
		{Code: "admin:enabled", Status: 1},
		{Code: "admin:disabled", Status: 0},
		{Code: "administrator", Status: 1},
		{Code: "admin:administrator", Status: 1},
	}
	active := activeAdminRoles(roles)
	if !active["role:admin:enabled"] || active["role:admin:disabled"] || !active["role:admin:administrator"] || active["role:administrator"] {
		t.Fatalf("有效角色判断错误：%v", active)
	}
	if HasAdminAll([]string{"admin:sys:*"}) || !HasAdminAll([]string{"admin:*"}) || HasAdminAll([]string{"*"}) {
		t.Fatal("后台超级权限识别错误")
	}
}

func TestConcurrentPermissionReadsAndChanges(t *testing.T) {
	definition, err := os.ReadFile("../../../manifest/casbin/model.conf")
	if err != nil {
		t.Fatal(err)
	}
	m, err := model.NewModelFromString(string(definition))
	if err != nil {
		t.Fatal(err)
	}
	e, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	e.AddFunction("permissionMatch", permissionMatch)
	if _, err := e.AddRoleForUser("admin:user:1", "role:admin:test"); err != nil {
		t.Fatal(err)
	}
	// 使用独立执行器验证服务入口的并发读写，不访问外部数据库和 Redis。
	ctx := context.WithValue(context.Background(), policyTransactionKey{}, &policyTransaction{enforcer: e})
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func(write bool) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if write {
					if err := AddPermissionForRole(ctx, "admin:test", "admin:test:query"); err != nil {
						t.Error(err)
					}
					if err := DeletePermissionForRole(ctx, "admin:test", "admin:test:query"); err != nil {
						t.Error(err)
					}
				} else {
					if _, err := Can(ctx, "admin:user:1", "admin:test:query"); err != nil {
						t.Error(err)
					}
					if _, err := PermissionsFor(ctx, "admin:user:1"); err != nil {
						t.Error(err)
					}
				}
			}
		}(worker%2 == 0)
	}
	wg.Wait()
}

func TestPolicyCheckWaitsForConcurrentRefresh(t *testing.T) {
	policyCheckMu.Lock()
	acquired := make(chan error, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		unlock, err := lockPolicyCheck(context.Background())
		if err == nil {
			unlock()
		}
		acquired <- err
	}()

	<-started
	select {
	case err := <-acquired:
		policyCheckMu.Unlock()
		t.Fatalf("策略刷新期间未等待：%v", err)
	case <-time.After(100 * time.Millisecond):
	}

	policyCheckMu.Unlock()
	select {
	case err := <-acquired:
		if err != nil {
			t.Fatalf("等待策略刷新后仍失败：%v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("等待策略刷新超时")
	}
}

func TestEffectivePermissionsUseTransactionSnapshot(t *testing.T) {
	definition, err := os.ReadFile("../../../manifest/casbin/model.conf")
	if err != nil {
		t.Fatal(err)
	}
	newEnforcer := func() *casbin.SyncedEnforcer {
		t.Helper()
		m, err := model.NewModelFromString(string(definition))
		if err != nil {
			t.Fatal(err)
		}
		e, err := casbin.NewSyncedEnforcer(m)
		if err != nil {
			t.Fatal(err)
		}
		e.AddFunction("permissionMatch", permissionMatch)
		return e
	}
	full, effective := newEnforcer(), newEnforcer()
	subject := "admin:user:42"
	const disabledRole = "role:admin:disabled"
	const activeRole = "role:admin:active"
	addRole := func(e *casbin.SyncedEnforcer, role, permission string) {
		t.Helper()
		if _, err := e.AddRoleForUser(subject, role); err != nil {
			t.Fatal(err)
		}
		if _, err := e.AddPermissionForUser(role, permission, "*"); err != nil {
			t.Fatal(err)
		}
	}
	addRole(full, disabledRole, "admin:*")
	addRole(full, activeRole, "admin:sys:role:query")
	// 模拟事务开始时有效角色已被撤权，禁用角色的保存策略也不能参与鉴权。
	addRole(effective, activeRole, "admin:sys:role:query")

	ctx := context.WithValue(context.Background(), policyTransactionKey{}, &policyTransaction{
		enforcer: full, effective: effective,
	})
	// 即使共享策略正在刷新，事务内鉴权也不应等待或读取它。
	policyCheckMu.Lock()
	t.Cleanup(policyCheckMu.Unlock)
	policyVersionMu.Lock()
	oldErr := policyLoadErr
	policyLoadErr = context.Canceled
	policyVersionMu.Unlock()
	t.Cleanup(func() {
		policyVersionMu.Lock()
		policyLoadErr = oldErr
		policyVersionMu.Unlock()
	})

	grants, err := EffectivePermissionsFor(ctx, subject)
	if err != nil || len(grants) != 1 || grants[0] != "admin:sys:role:query" {
		t.Fatalf("effective grants = %v, error = %v", grants, err)
	}
	if CoversPermissions(grants, []string{"admin:sys:role:update"}) {
		t.Fatal("revoked permission accepted")
	}
	stored, err := PermissionsFor(ctx, subject)
	if err != nil || !HasAdminAll(stored) {
		t.Fatalf("full policy lost disabled-role grants: %v, %v", stored, err)
	}

	// 同一事务修改保存策略后，不得扩大本次操作的授权边界。
	if _, err := full.AddPermissionForUser(activeRole, "admin:sys:role:update", "*"); err != nil {
		t.Fatal(err)
	}
	grants, err = EffectivePermissionsFor(ctx, subject)
	if err != nil || CoversPermissions(grants, []string{"admin:sys:role:update"}) {
		t.Fatalf("transaction-local grant changed actor snapshot: %v, %v", grants, err)
	}
}

func TestEffectivePermissionsRejectMissingSnapshot(t *testing.T) {
	ctx := context.WithValue(context.Background(), policyTransactionKey{}, &policyTransaction{})
	if _, err := EffectivePermissionsFor(ctx, "admin:user:42"); err == nil {
		t.Fatal("missing transaction snapshot must fail closed")
	}
}
