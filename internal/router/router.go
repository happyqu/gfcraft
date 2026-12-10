// Package router 提供所有 HTTP 路由的注册入口。
//
// 路由按类型组织：
//   - admin: 管理后台路由（需要 RBAC 权限）
//   - api: 前端 API 路由（小程序、H5 等）
//
// 每个类型下有独立的模块文件，便于维护和扩展。
package router

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
)

type ModuleRoute struct {
	Key      string
	Register func(*ghttp.RouterGroup)
}

type Options struct {
	API, Admin      []ModuleRoute
	DisabledModules []string
	GlobalActions   []*adminx.Action
	// HealthEnabled 为 false 时不注册 /healthz 与 /readyz。
	// 仍需探针的场景（容器编排、负载均衡摘流）保持默认开启即可。
	HealthEnabled bool
}

// Register 注册系统路由和启用模块的路由。
func Register(root *ghttp.RouterGroup, options Options) {
	root.GET("/hello", func(r *ghttp.Request) {
		r.Response.Writeln("Hello World!")
	})
	if options.HealthEnabled {
		registerHealth(root)
	}

	registerAdmin(root, options)

	registerAPI(root, options.API)
}
