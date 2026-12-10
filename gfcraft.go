// Package gfcraft 提供基于 GoFrame 的后台应用启动入口。
package gfcraft

import (
	"fmt"
	"os"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/app"
	"github.com/happyqu/gfcraft/internal/cmd"
)

// Module 定义业务模块的路由、任务与启停状态。
type Module = app.Module

// Options 保存应用启动配置，并兼容旧版结构体形式的 Run 调用。
type Options struct {
	Modules []Module
}

// Run 是进程入口，失败时返回非零退出码。
// 每个进程仅调用一次。推荐使用 WithModule / WithModules 组合业务模块。
func Run(opts ...Option) {
	if err := run(resolveOptions(opts...)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(options Options) error {
	ctx := gctx.GetInitCtx()
	if err := app.ConfigureModules(options.Modules); err != nil {
		return err
	}
	configOptions, args, err := appconfig.Parse(os.Args[1:], os.Getenv)
	if err != nil {
		return err
	}
	help := false
	offline := false
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			help = true
		}
	}
	// 离线命令只操作磁盘文件；全新项目上配置里的环境变量往往尚未就绪，
	// 若强制加载配置会让 migrate:create 之类的命令无法使用。
	if len(args) > 0 {
		offline = cmd.IsOfflineCommand(args[0])
	}
	if !help && !offline {
		path, err := appconfig.Initialize(ctx, configOptions)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "app_name=%s environment=%s config=%s\n",
			g.Cfg().MustGet(ctx, "app.app_name", "").String(),
			g.Cfg().MustGet(ctx, "app.env").String(), path)
	}
	_, err = cmd.Main.RunWithSpecificArgs(ctx, append([]string{os.Args[0]}, args...))
	return err
}
