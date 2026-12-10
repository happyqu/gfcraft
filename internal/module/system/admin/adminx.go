package admin

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
	systemPage "github.com/happyqu/gfcraft/internal/module/system/admin/page"
)

// RegisterAdminx 注册按前端配置页 path 约定暴露的系统配置型页面路由。
func RegisterAdminx(root *ghttp.RouterGroup) {
	adminx.MountPages(root,
		systemPage.NewPermissionPage(),
	)
	adminx.MountRoutes(root,
		adminx.Route("/login-ip-rule", systemPage.NewLoginIPRulePage()),
		adminx.Route("/schedule-task", systemPage.NewScheduleTaskPage()),
		adminx.Route("/schedule-request", systemPage.NewScheduleRequestPage()),
		adminx.Route("/schedule-log", systemPage.NewScheduleLogPage()),
		adminx.Route("/operation-log", systemPage.NewOperationLogPage()),
		adminx.Route("/user", systemPage.NewUserPage()),
		adminx.Route("/role", systemPage.NewRolePage()),
	)
}

func RegisterForm(root *ghttp.RouterGroup) {
	adminx.MountFormRoutes(root,
		adminx.FormRoute("/site-config", systemPage.NewSiteConfigPage()),
	)
}
