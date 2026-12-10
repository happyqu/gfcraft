package gfcraft

import "github.com/happyqu/gfcraft/internal/app"

// Module 是业务模块的注册器，由 RegisterModule 创建。
type Module = app.Module

// RegisterModule 注册业务模块。所有模块必须在 Run 前完成注册。
func RegisterModule(key string) *Module {
	return app.RegisterModule(key)
}
