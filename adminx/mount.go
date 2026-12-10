package adminx

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx/internal/transport"
)

func Route(path string, page Page) transport.PageRoute { return transport.Route(path, page) }

func FormRoute(path string, page AdminFormPage) transport.FormPageRoute {
	return transport.FormRoute(path, page)
}

func Mount(group *ghttp.RouterGroup, page Page) { transport.Mount(group, page) }

func MountRoutes(root *ghttp.RouterGroup, routes ...transport.PageRoute) {
	transport.MountRoutes(root, routes...)
}

func MountForm(group *ghttp.RouterGroup, page AdminFormPage) { transport.MountForm(group, page) }

func MountFormRoutes(root *ghttp.RouterGroup, routes ...transport.FormPageRoute) {
	transport.MountFormRoutes(root, routes...)
}

func MountPages(root *ghttp.RouterGroup, pages ...Page) {
	transport.MountPages(root, pages...)
}

func MountGlobalActions(root *ghttp.RouterGroup, actions ...*Action) {
	transport.MountGlobalActions(root, actions...)
}
