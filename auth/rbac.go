package auth

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/internal/module/system/admin/rbac"
)

type ResourceRouter = rbac.ResourceRouter

const (
	ActionQuery = rbac.ActionQuery
	ActionCreate = rbac.ActionCreate
	ActionUpdate = rbac.ActionUpdate
	ActionDelete = rbac.ActionDelete
	ActionExport = rbac.ActionExport
)

func Resource(root *ghttp.RouterGroup, path, prefix string, register func(*ResourceRouter)) {
	rbac.Resource(root, path, prefix, register)
}
