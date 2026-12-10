package admin

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/module/system/admin/controller"
	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
	"github.com/happyqu/gfcraft/internal/module/system/admin/rbac"
)

// RegisterUser 注册用户管理路由。
func RegisterUser(root *ghttp.RouterGroup) {
	user := controller.NewUser()

	// 当前登录用户信息（需要登录，但不需要 RBAC 权限）
	root.Group("/current", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.LoginRequired)
		group.GET("/permissions", handler.Wrap(user.CurrentPermissions))
		group.PUT("/password", handler.Wrap(user.CurrentChangePassword))
	})

	// 用户管理（需要 RBAC 权限）
	rbac.Resource(root, "/", "sys:user", func(r *rbac.ResourceRouter) {
		r.Query("/list", handler.Wrap(user.List))
		r.Query("/detail", handler.Wrap(user.Detail))
		r.Query("/permissions", handler.Wrap(user.Permissions))
		r.Create("/create", handler.Wrap(user.Create))
		r.Update("/update", handler.Wrap(user.Update))
		r.Update("/status", handler.Wrap(user.ChangeStatus))
		r.Update("/change-password", handler.Wrap(user.ChangePassword))
		r.Delete("/delete", handler.Wrap(user.Delete))
	})
}
