package admin

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/module/system/admin/controller"
	"github.com/happyqu/gfcraft/internal/module/system/admin/rbac"
)

// RegisterRole 注册角色管理路由。
func RegisterRole(root *ghttp.RouterGroup) {
	role := controller.NewRole()

	rbac.Resource(root, "/", "sys:role", func(r *rbac.ResourceRouter) {
		r.Query("/list", handler.Wrap(role.List))
		r.Query("/detail", handler.Wrap(role.Detail))
		r.Query("/permissions", handler.Wrap(role.Permissions))
		r.Query("/custom-permissions", handler.Wrap(role.CustomPermissionOptions))
		r.Create("/create", handler.Wrap(role.Create))
		r.Update("/update", handler.Wrap(role.Update))
		r.Update("/status", handler.Wrap(role.ChangeStatus))
		r.Update("/assign-permissions", handler.Wrap(role.AssignPermissions))
		r.Delete("/delete", handler.Wrap(role.Delete))
	})
}
