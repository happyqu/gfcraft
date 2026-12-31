package app

import (
	"context"
	"sort"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/router"
	"github.com/happyqu/gfcraft/internal/webcontext"
)

// routerOptions 汇集已启用模块的路由和应用级全局操作，保留停用模块的 key 供后台过滤菜单。
func (modules moduleCatalog) routerOptions(ctx context.Context) router.Options {
	options := router.Options{
		HealthEnabled: healthEnabled(ctx),
		GlobalActions: businessGlobalActions,
	}
	for _, module := range modules {
		if module.Disabled {
			options.DisabledModules = append(options.DisabledModules, module.Key)
			continue
		}
		if module.API != nil {
			options.API = append(options.API, router.ModuleRoute{Key: module.Key, Register: module.API})
		}
		if module.Admin != nil {
			options.Admin = append(options.Admin, router.ModuleRoute{Key: module.Key, Register: module.Admin})
		}
	}
	sort.Strings(options.DisabledModules)
	return options
}

// healthEnabled 读取探针开关，未配置时默认开启；显式配置会覆盖默认值。
// 关闭后 /healthz 与 /readyz 不再注册（请求返回 404）。
func healthEnabled(ctx context.Context) bool {
	value, err := g.Cfg().Get(ctx, "server.healthEnabled", true)
	if err != nil {
		return true
	}
	return value.Bool()
}

// startHTTP 初始化并启动 HTTP，退出由根入口统一处理。
func startHTTP(ctx context.Context, options router.Options) (*ghttp.Server, error) {
	s := g.Server()
	clientIP, err := appconfig.ClientIPMiddleware(ctx)
	if err != nil {
		return nil, err
	}
	cors, err := appconfig.CORSMiddleware(ctx)
	if err != nil {
		return nil, err
	}
	if cors != nil {
		s.BindMiddlewareDefault(cors)
	}
	if _, err := appconfig.AdminTokenLifetime(ctx); err != nil {
		return nil, err
	}
	if err := appconfig.ConfigureSession(ctx, s); err != nil {
		return nil, err
	}
	// GoFrame 的 Shutdown 排空在途请求的时限来自 GracefulTimeout，
	// 默认只有 2 秒；这里与 app.shutdownTimeout 对齐，避免改配置却不生效。
	s.SetGracefulTimeout(int(shutdownTimeout(ctx).Seconds()))
	// 上传文件的公开读取由前置 nginx 托管 resource/public，
	// 服务本身不开启静态文件服务，避免绕过网关直接暴露目录。
	s.SetFileServerEnabled(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(clientIP, webcontext.Capture(ctx))
		router.Register(group, options)
	})
	// 使用 Start 启动服务，由命令入口统一监听信号和清理组件，
	// 避免 Run 安装的进程级退出处理提前结束其他组件。
	if err := s.Start(); err != nil {
		return nil, err
	}
	return s, nil
}
