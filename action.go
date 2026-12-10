package gfcraft

import (
	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/app"
)

// GlobalActions 返回应用级全局操作注册器，复用 AdminX Action Builder。
// 默认不包含任何操作，业务在 Run 前通过 Action() 主动注册。
func GlobalActions() *adminx.GlobalActions {
	return app.GlobalActions()
}
