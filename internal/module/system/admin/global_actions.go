package admin

import (
	"context"

	"github.com/happyqu/gfcraft/adminx"
	cacheService "github.com/happyqu/gfcraft/cache"
)

// GlobalActions 声明显示在后台顶部栏的全局操作。
//
// 在这里使用 adminx.GlobalAction(...).Confirm(...).Form(...).Handler(...) 增加操作。
// 路由会自动挂载到 /admin/global-action/action/{name}。
func GlobalActions() *adminx.GlobalActions {
	actions := adminx.NewGlobalActions()

	actions.Action("clearCache", "清空缓存").
		Icon("Delete").
		Type(adminx.ActionType.Warning).
		Access(adminx.Permission("sys:globalAction:clearCache")).
		Confirm("确认清空系统缓存吗？").
		Handler(clearCacheGlobalAction)

	return actions
}

func clearCacheGlobalAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	if err := cacheService.Flush(ctx); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{
		Message: "缓存已清空~",
	}, nil
}
