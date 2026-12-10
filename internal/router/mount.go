// Package router 提供路由挂载辅助方法。
package router

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

// registerFunc 是模块路由注册函数。
type registerFunc func(root *ghttp.RouterGroup)

// newMounter 创建绑定到指定根路由组的挂载函数。
func newMounter(root *ghttp.RouterGroup) func(prefix string, register registerFunc) {
	return func(prefix string, register registerFunc) {
		mount(root, prefix, register)
	}
}

// mount 将模块路由挂载到指定前缀下。
func mount(root *ghttp.RouterGroup, prefix string, register registerFunc) {
	prefix = strings.Trim(prefix, "/")
	if prefix == "" {
		register(root)
		return
	}

	root.Group("/"+prefix, register)
}
