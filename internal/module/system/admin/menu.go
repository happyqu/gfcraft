package admin

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/module/system/admin/controller"
	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
	"github.com/happyqu/gfcraft/internal/module/system/admin/rbac"
)

// RegisterMenu 注册菜单管理路由。
func RegisterMenu(root *ghttp.RouterGroup, disabledModules []string) {
	menu := controller.NewMenu(disabledModules)

	// 菜单管理（需要 RBAC 权限）
	rbac.Resource(root, "/", "sys:menu", func(r *rbac.ResourceRouter) {
		r.Query("/list", handler.Wrap(menu.List))
		r.Query("/detail", handler.Wrap(menu.Detail))
		r.Query("/roles", handler.Wrap(menu.Roles))
		r.Create("/create", handler.Wrap(menu.Create))
		r.Custom("POST", "/quick-create", "create", handler.Wrap(menu.QuickCreate))
		r.Update("/update", handler.Wrap(menu.Update))
		r.Update("/reorder", handler.Wrap(menu.Reorder))
		r.Update("/assign-roles", handler.Wrap(menu.AssignRoles))
		r.Delete("/delete", handler.Wrap(menu.Delete))
		r.Export("/export", handler.Wrap(menu.Export))
	})

	// 获取当前用户菜单（需要登录，但不需要 RBAC 权限）
	root.Group("/", func(loginGroup *ghttp.RouterGroup) {
		loginGroup.Middleware(middleware.LoginRequired)
		loginGroup.GET("/user", handler.Wrap(menu.UserMenu))
	})
}
