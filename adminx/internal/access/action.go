package access

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// ActionAllowed 判断操作按钮对当前用户是否可见且可执行。
func ActionAllowed(ctx context.Context, action *pageconfig.Action, permissionPrefix string) bool {
	if ctx == nil || action == nil {
		return false
	}
	return FieldAccessAllowed(WithFieldAuthorization(ctx), action.AccessFor(permissionPrefix))
}
