package schedule

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/happyqu/gfcraft/schedule/internal/engine"
	scheduletask "github.com/happyqu/gfcraft/schedule/task"
)

func List(ctx context.Context) error {
	s := engine.Default()
	configs, err := s.LoadTaskConfigs(ctx)
	if err != nil {
		return err
	}
	for _, task := range s.Tasks() {
		cfg, synced := configs[task.Code]
		if synced {
			task.Name, task.Cron, task.Mode, task.Enabled = cfg.Name, cfg.Cron, cfg.Mode, cfg.Enabled
		}
		g.Log().Info(ctx, taskListLine(task, synced))
	}
	return nil
}

func taskListLine(task scheduletask.Task, synced bool) string {
	if !synced {
		return fmt.Sprintf("%s | %s | pending-sync (run schedule:sync)", task.Code, task.Name)
	}
	status := "disabled"
	if task.Enabled {
		status = "enabled"
	}
	if task.ModuleDisabled {
		status = "module-disabled"
	}
	return fmt.Sprintf("%s | %s | %s | %s | %s | synced", task.Code, task.Name, task.Cron, task.Mode, status)
}
