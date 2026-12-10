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
type policyTransaction struct {
	enforcer  *casbin.SyncedEnforcer // 完整策略，用于读取和修改授权数据。
	effective *casbin.SyncedEnforcer // 取得写锁时的有效权限快照，只用于操作者鉴权。
}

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

// EffectivePermissionsFor 在权限事务中使用取得写锁后的有效策略快照。
// 不使用共享缓存，也不将事务内新授予的权限作为本次操作的授权依据。
// 非权限事务中的普通读取仍使用原有共享执行器。
func EffectivePermissionsFor(ctx context.Context, subject string) ([]string, error) {
	if state, ok := ctx.Value(policyTransactionKey{}).(*policyTransaction); ok {
		if state.effective == nil {
			return nil, fmt.Errorf("effective permission snapshot is not initialized")
		}
		return permissionsForSubject(state.effective, subject)
	}
	return PermissionsFor(ctx, subject)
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
		ids, err := dao.SysRole.Ctx(ctx).Where("code", "admin:administrator").LockUpdate().Array("id")
		if err != nil {
			return err
		}
		if len(ids) != 1 {
			return fmt.Errorf("permission write lock requires the built-in administrator role; run seed:system first")
		}
		// 必须在取得跨实例写锁后才读取策略；不能依赖 Redis 版本检查间隔。
		e, err := casbin.NewSyncedEnforcer("manifest/casbin/model.conf", NewGoFrameAdapter(ctx))
		if err != nil {
			return err
		}
		e.AddFunction("permissionMatch", permissionMatch)
		// 使用同一个数据库事务读取有效策略，排除停用角色及非法后台权限码。
		// 保留独立快照，避免事务内后续授权操作改变操作者本次的授权范围。
		effective, err := casbin.NewSyncedEnforcer("manifest/casbin/model.conf", &goFrameAdapter{context: ctx, effective: true})
		if err != nil {
			return err
		}
		effective.AddFunction("permissionMatch", permissionMatch)
		return f(context.WithValue(ctx, policyTransactionKey{}, &policyTransaction{enforcer: e, effective: effective}), tx)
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
