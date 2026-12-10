package admin

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
)

// RegisterGlobalAction 注册布局级后台全局操作。
func RegisterGlobalAction(root *ghttp.RouterGroup) {
	adminx.MountGlobalActions(root, GlobalActions().Items()...)
}
