package access

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

func anyRuleAllowed(ctx context.Context, rules []pageconfig.FieldAccess) bool {
	for _, rule := range rules {
		if FieldAccessAllowed(ctx, rule) {
			return true
		}
	}
	return len(rules) == 0
}

func CanViewTrash(ctx context.Context, page pageconfig.Page) bool {
	grid := page.Grid()
	return grid != nil && grid.TrashEnabled && FieldPermissionAllowed(ctx, page.Permission()+":query") && anyRuleAllowed(ctx, grid.TrashRules)
}

func CanForceDelete(ctx context.Context, page pageconfig.Page) bool {
	grid := page.Grid()
	return grid != nil && grid.ForceDeleteEnabled && CanViewTrash(ctx, page) &&
		FieldPermissionAllowed(ctx, page.Permission()+":delete") && anyRuleAllowed(ctx, grid.ForceDeleteRules)
}

func CanRestore(ctx context.Context, page pageconfig.Page) bool {
	grid := page.Grid()
	if grid == nil || !grid.RestoreEnabled || !CanViewTrash(ctx, page) {
		return false
	}
	if len(grid.RestoreRules) == 0 {
		return PageUpdateAllowed(ctx, page)
	}
	return anyRuleAllowed(ctx, grid.RestoreRules)
}
