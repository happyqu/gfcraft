package schedule

import (
	"context"
	"fmt"
	"time"

	"github.com/happyqu/gfcraft/internal/module/system/service/admin/menusync"
	"github.com/happyqu/gfcraft/schedule/task"
)

// Tasks 返回本模块的任务定义，不注册或启动任务。
func Tasks() []task.Task {
	return task.BuildAll(
		task.New("system.menu-sync", "同步系统菜单", func(ctx context.Context) error {
			_, err := menusync.SyncWithOptions(ctx, menusync.Options{})
			return err
		}).
			DailyAt("03:00").
			Disabled().
			Timeout(2*time.Minute),

		task.New("system.test", "测试任务", func(ctx context.Context) error {
			fmt.Println("执行测试任务")
			return nil
		}).
			Disabled().
			Timeout(2*time.Minute),
	)
}
