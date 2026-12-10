package router

import (
	"github.com/gogf/gf/v2/net/ghttp"

	systemadmin "github.com/happyqu/gfcraft/internal/module/system/admin"
)

func registerAdmin(root *ghttp.RouterGroup, options Options) {
	root.Group("/admin", func(adminGroup *ghttp.RouterGroup) {
		mount := newMounter(adminGroup)

		mount("", systemadmin.RegisterPublic)
		mount("user", systemadmin.RegisterUser)
		mount("role", systemadmin.RegisterRole)
		mount("menu", func(group *ghttp.RouterGroup) { systemadmin.RegisterMenu(group, options.DisabledModules) })
		mount("adminx", systemadmin.RegisterAdminx)
		mount("system", systemadmin.RegisterForm)
		mount("global-action", systemadmin.RegisterGlobalAction)
		for _, route := range options.Admin {
			mount(route.Key, route.Register)
		}
	})
}
