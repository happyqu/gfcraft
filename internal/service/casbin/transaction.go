package casbin

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/happyqu/gfcraft/internal/dao"
)

type policyTransactionKey struct{}
type policyTransaction struct{ enforcer *casbin.SyncedEnforcer }

var policyWriteMu sync.Mutex

// InTransaction 判断当前上下文是否属于独立权限事务。
func InTransaction(ctx context.Context) bool { return ctx.Value(policyTransactionKey{}) != nil }

// TransactionResult 将校验、业务读写和权限变更纳入同一个事务。
func TransactionResult[T any](ctx context.Context, f func(context.Context) (T, error)) (result T, err error) {
	err = Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		result, err = f(ctx)
		return err
	})
	return result, err
}

// EffectivePermissionsFor 始终使用共享执行器检查操作者的有效权限，
// 避免事务内为管理禁用角色而加载的完整策略参与操作者鉴权。
func EffectivePermissionsFor(ctx context.Context, subject string) ([]string, error) {
	return PermissionsFor(context.WithValue(ctx, policyTransactionKey{}, nil), subject)
}

// Transaction 将权限策略和业务数据写入同一数据库事务。
// 事务内使用独立模型，在线鉴权只读取已提交的权限。
func Transaction(ctx context.Context, f func(context.Context, gdb.TX) error) error {
	if ctx.Value(policyTransactionKey{}) != nil {
		return f(ctx, gdb.TXFromCtx(ctx, dao.CasbinRule.Group()))
	}
	if gdb.TXFromCtx(ctx, dao.CasbinRule.Group()) != nil {
		return fmt.Errorf("permission changes must use casbin.Transaction as the outer transaction")
	}
	policyWriteMu.Lock()
	defer policyWriteMu.Unlock()
	err := dao.CasbinRule.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 内置超级角色行同时充当跨实例授权写锁，避免校验后目标权限被并发改变。
		if _, err := dao.SysRole.Ctx(ctx).Where("code", "admin:administrator").LockUpdate().Array("id"); err != nil {
			return err
		}
		e, err := casbin.NewSyncedEnforcer("manifest/casbin/model.conf", NewGoFrameAdapter(ctx))
		if err != nil {
			return err
		}
		e.AddFunction("permissionMatch", permissionMatch)
		return f(context.WithValue(ctx, policyTransactionKey{}, &policyTransaction{enforcer: e}), tx)
	})
	if err != nil {
		return err
	}
	// 客户端断开连接后，仍须完成事务提交后的权限刷新与通知。
	refreshCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := reloadLocalPolicy(refreshCtx); err != nil {
		// 数据已提交，不能向调用方报告回滚；鉴权会拒绝旧策略并在后续请求中重试刷新。
		g.Log().Errorf(refreshCtx, "权限变更已提交，策略刷新失败：%v", err)
	}
	PublishPolicyVersion(refreshCtx)
	return nil
}

// CoversPermissions 比较授权范围，支持业务和资源通配符。
// 授予通配权限时，操作者必须拥有相同或更大的权限范围。
func CoversPermissions(grants, requested []string) bool {
	for _, permission := range requested {
		covered := false
		for _, grant := range grants {
			if permissionMatches(permission, grant) {
				covered = true
				break
			}
		}
		if !covered {
			return false
		}
	}
	return true
}

func HasAdminAll(permissions []string) bool {
	return containsPermission(permissions, AdminScope().All())
}
