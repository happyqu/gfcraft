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

	// 登录直接接收原始请求，业务端替换 LoginHandler 后可使用任意请求体。
	root.POST("/login", auth.Login)
	root.POST("/login/recover", handler.Wrap(auth.RecoverPassword))
	root.POST("/logout", handler.Wrap(auth.Logout))
	root.GET("/config", handler.Wrap(config.AdminConfig))
}
