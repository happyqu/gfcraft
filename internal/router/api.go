package router

import "github.com/gogf/gf/v2/net/ghttp"

func registerAPI(root *ghttp.RouterGroup, routes []ModuleRoute) {
	root.Group("/api", func(apiGroup *ghttp.RouterGroup) {
		for _, route := range routes {
			mount(apiGroup, route.Key, route.Register)
		}
	})
}
