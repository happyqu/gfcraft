package router

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
	systemadmin "github.com/happyqu/gfcraft/internal/module/system/admin"
	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
)

func registerAdmin(root *ghttp.RouterGroup, options Options) {
	root.Group("/admin", func(adminGroup *ghttp.RouterGroup) {
		mount := newMounter(adminGroup)

		mount("", systemadmin.RegisterPublic)
		mount("user", systemadmin.RegisterUser)
		mount("role", systemadmin.RegisterRole)
		mount("menu", func(group *ghttp.RouterGroup) { systemadmin.RegisterMenu(group, options.DisabledModules) })
		mount("runtime-log", systemadmin.RegisterLogFiles)
		mount("adminx", systemadmin.RegisterAdminx)
		mount("global-action", func(group *ghttp.RouterGroup) {
			adminx.MountGlobalActions(group, options.GlobalActions...)
		})
		for _, route := range options.Admin {
			mountAdminModule(adminGroup, route)
		}
	})
}

// Business admin routes always require a valid login. Resource permissions
// remain the responsibility of the module or AdminX.
func mountAdminModule(root *ghttp.RouterGroup, route ModuleRoute) {
	mount(root, route.Key, func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.LoginRequired)
		route.Register(group)
	})
}
