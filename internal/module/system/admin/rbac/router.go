package rbac

import (
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
)

type ResourceRouter struct {
	group  *ghttp.RouterGroup
	prefix string
}

func Resource(root *ghttp.RouterGroup, path, prefix string, register func(r *ResourceRouter)) {
	root.Group(path, func(group *ghttp.RouterGroup) {
		register(&ResourceRouter{group: group, prefix: prefix})
	})
}

func (r *ResourceRouter) Query(path string, handler any) {
	r.GET(path, ActionQuery, handler)
}

func (r *ResourceRouter) Create(path string, handler any) {
	r.POST(path, ActionCreate, handler)
}

func (r *ResourceRouter) Update(path string, handler any) {
	r.PUT(path, ActionUpdate, handler)
}

func (r *ResourceRouter) Delete(path string, handler any) {
	r.DELETE(path, ActionDelete, handler)
}

func (r *ResourceRouter) Export(path string, handler any) {
	r.GET(path, ActionExport, handler)
}

// Attachment is shared by create/edit forms. The same resource permission
// authorizes uploads and removal; handlers must enforce the attachment's resource
// directory with adminx.UploadForResource / adminx.WithUploadResource.
func (r *ResourceRouter) Attachment(path string, handler any) {
	r.group.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.PermissionAny(r.Permission(ActionCreate), r.Permission(ActionUpdate)))
		group.Middleware(middleware.OperationLog(r.prefix, "attachment"))
		group.POST(normalizePath(path), handler)
	})
}

func (r *ResourceRouter) GET(path, action string, handler any) {
	r.withPermission(action, func(group *ghttp.RouterGroup) {
		group.GET(normalizePath(path), handler)
	})
}

func (r *ResourceRouter) POST(path, action string, handler any) {
	r.withPermission(action, func(group *ghttp.RouterGroup) {
		group.POST(normalizePath(path), handler)
	})
}

func (r *ResourceRouter) PUT(path, action string, handler any) {
	r.withPermission(action, func(group *ghttp.RouterGroup) {
		group.PUT(normalizePath(path), handler)
	})
}

func (r *ResourceRouter) DELETE(path, action string, handler any) {
	r.withPermission(action, func(group *ghttp.RouterGroup) {
		group.DELETE(normalizePath(path), handler)
	})
}

func (r *ResourceRouter) Custom(method, path, action string, handler any) {
	switch strings.ToUpper(method) {
	case "GET":
		r.GET(path, action, handler)
	case "POST":
		r.POST(path, action, handler)
	case "PUT":
		r.PUT(path, action, handler)
	case "DELETE":
		r.DELETE(path, action, handler)
	default:
		panic(fmt.Sprintf("unsupported RBAC route method: %s", method))
	}
}

func (r *ResourceRouter) Permission(action string) string {
	if r.prefix == "" {
		return action
	}
	return r.prefix + ":" + action
}

func normalizePath(path string) string {
	if strings.TrimSpace(path) == "" {
		return "/"
	}
	return path
}

func (r *ResourceRouter) withPermission(action string, register func(group *ghttp.RouterGroup)) {
	r.group.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Permission(r.Permission(action)))
		group.Middleware(middleware.OperationLog(r.prefix, action))
		register(group)
	})
}
