// Package cmd 提供命令定义、参数解析和终端交互，调用应用层或模块服务。
package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/internal/app"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main [--env=name] [--config=path] [--mode=http|schedule|all] [command]",
		Brief: "start application (app.mode: http, schedule, all)",
		Arguments: []gcmd.Argument{
			{Name: "env", Brief: "select config.<name>.yaml or validate app.env (APP_ENV); defaults to config.local.yaml when no file is specified"},
			{Name: "config", Brief: "complete configuration file (APP_CONFIG); available on all commands"},
			{Name: "mode", Short: "m", Brief: "override app.mode for this process"},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 优先级：命令行 --mode > 环境变量 APP_MODE > 配置文件 app.mode。
			mode := parser.GetOpt("mode", "").String()
			if mode == "" {
				// GetEffective 才能让环境变量覆盖配置文件里已有的 app.mode；
				// MustGetWithEnv 只在配置缺失时才查环境变量。
				mode = g.Cfg().MustGetEffective(ctx, "app.mode", "all").String()
			}
			return app.Run(ctx, mode)
		},
	}
)

// Run dispatches the remaining CLI arguments with the selected environment.
func Run(ctx context.Context, args []string, env string) error {
	if len(args) > 1 && args[1] == "install" {
		args = installArgs(args)
	}
	ctx = context.WithValue(ctx, installEnvironmentKey{}, env)
	_, err := Main.RunWithSpecificArgs(ctx, args)
	return err
}

func init() {
	cmds := []*gcmd.Command{newVersionCommand()}
	cmds = append(cmds, newMenuCommands()...)
	cmds = append(cmds, newScheduleCommands()...)
	cmds = append(cmds, newDatabaseCommands()...)
	cmds = append(cmds, newInstallCommand(false))
	cmds = append(cmds, newSystemCommands()...)
	if err := Main.AddCommand(cmds...); err != nil {
		panic(err)
	}
	// 该命令只操作磁盘文件，不依赖配置与数据库。
	registerOfflineCommands("install")
}
