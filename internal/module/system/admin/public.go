package admin

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/module/system/admin/controller"
)

// RegisterPublic 注册管理后台公开路由（无需认证）。
func RegisterPublic(root *ghttp.RouterGroup) {
	auth := controller.NewAuth()
	config := controller.NewConfig()

	root.POST("/login", handler.Wrap(auth.Login))
	root.POST("/logout", handler.Wrap(auth.Logout))
	root.GET("/config", handler.Wrap(config.AdminConfig))
}
