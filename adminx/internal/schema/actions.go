package schema

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// BuildActionSchemas 构建当前用户可见的操作 schema。
func BuildActionSchemas(ctx context.Context, permissionPrefix string, actions []*pageconfig.Action) []ActionSchema {
	if ctx == nil {
		return buildActionSchemas(nil, permissionPrefix, actions)
	}
	return buildActionSchemas(access.WithFieldAuthorization(ctx), permissionPrefix, actions)
}
