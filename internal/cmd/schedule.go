package cmd

import (
	"context"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/internal/app"
	"github.com/happyqu/gfcraft/schedule"
)

func newScheduleCommands() []*gcmd.Command {
	return []*gcmd.Command{
		{Name: "schedule:list", Usage: "schedule:list", Brief: "list schedule tasks (read only)", Func: func(ctx context.Context, _ *gcmd.Parser) error {
			if err := app.PrepareTasks(ctx); err != nil {
				return err
			}
			return schedule.List(ctx)
		}},
		{
			Name: "schedule:run", Usage: "schedule:run --task=TASK_CODE", Brief: "run one schedule task immediately",
			Arguments: []gcmd.Argument{{Name: "task", Short: "t", Brief: "task code"}},
			Func: func(ctx context.Context, parser *gcmd.Parser) error {
				return app.RunTask(ctx, parser.GetOpt("task", "").String())
			},
		},
		{Name: "schedule:work", Usage: "schedule:work", Brief: "run schedule worker in foreground", Func: func(ctx context.Context, _ *gcmd.Parser) error {
			return app.Run(ctx, "schedule")
		}},
		{Name: "schedule:sync", Usage: "schedule:sync", Brief: "sync code-known task definitions to existing tables", Func: func(ctx context.Context, _ *gcmd.Parser) error {
			if err := app.PrepareTasks(ctx); err != nil {
				return err
			}
			return schedule.SyncKnownTasks(ctx)
		}},
	}
}
