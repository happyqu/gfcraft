package transport

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
)

type globalActionSchemaRes struct {
	Actions []schema.ActionSchema `json:"actions"`
}

// MountGlobalActions 挂载全局操作 schema 和自动分发接口。
func MountGlobalActions(root *ghttp.RouterGroup, actions ...*pageconfig.Action) {
	root.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.LoginRequired)
		group.GET("/schema", handler.WrapEmpty(func(ctx context.Context) (*globalActionSchemaRes, error) {
			return &globalActionSchemaRes{
				Actions: schema.BuildActionSchemas(ctx, pageconfig.GlobalActionPermissionPrefix, actions),
			}, nil
		}))
	})

	mountActions(root, pageconfig.GlobalActionPermissionPrefix, pageconfig.GlobalActionPermissionPrefix, actions, nil)
}
