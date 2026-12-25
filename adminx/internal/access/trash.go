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

func CanRestore(ctx context.Context, page pageconfig.Page) bool {
	grid := page.Grid()
	actions := pageconfig.PageActions(page)
	return grid != nil && grid.RestoreEnabled && (actions == nil || actions.EditEnabled) &&
		CanViewTrash(ctx, page) && PageUpdateAllowed(ctx, page) && anyRuleAllowed(ctx, grid.RestoreRules)
}
