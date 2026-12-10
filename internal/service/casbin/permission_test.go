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
