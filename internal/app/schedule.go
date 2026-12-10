package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/schedule"
	"github.com/happyqu/gfcraft/schedule/task"
)

// PrepareTasks 设置应用时区并注册模块任务，不建表或写入数据库。
func PrepareTasks(ctx context.Context) error {
	if err := appconfig.ConfigureTimezone(ctx); err != nil {
		return err
	}
	tasks := KnownTasks()
	if err := validateTaskDefinitions(tasks); err != nil {
		return err
	}
	schedule.RegisterAll(tasks)
	return nil
}

func validateTaskDefinitions(tasks []task.Task) error {
	codes := make(map[string]struct{}, len(tasks))
	for _, definition := range tasks {
		if definition.Code == "" || strings.TrimSpace(definition.Code) != definition.Code {
			return fmt.Errorf("invalid schedule task code %q", definition.Code)
		}
		if _, exists := codes[definition.Code]; exists {
			return fmt.Errorf("duplicate schedule task code %q", definition.Code)
		}
		if definition.Handler == nil && definition.Command == "" {
			return fmt.Errorf("schedule task %q requires a handler or command", definition.Code)
		}
		codes[definition.Code] = struct{}{}
	}
	return nil
}

// RunTask 为单次执行准备依赖，不启动定时器或后台请求轮询。
func RunTask(ctx context.Context, code string) (err error) {
	if code == "" {
		// 缺少 --task 时直接报错，避免误以为任务已执行却只看到任务清单。
		return errors.New("schedule:run 需要 --task=TASK_CODE；查看任务清单请执行 schedule:list")
	}
	if err = PrepareTasks(ctx); err != nil {
		return err
	}
	if err = schedule.CheckTaskModule(code); err != nil {
		return err
	}
	ctx, cancel := processContext(ctx)
	defer cancel()
	if err = schedule.PrepareExecution(ctx); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, stopScheduler(ctx)) }()
	// 单次任务也响应退出通知；清理由 defer 在退出时限内等待。
	done := make(chan error, 1)
	go func() { done <- schedule.RunNow(ctx, code) }()
	select {
	case err = <-done:
		return err
	case <-ctx.Done():
		return nil
	}
}

// rollbackScheduler 在后续组件启动失败时回滚已启动的调度器。
func rollbackScheduler(ctx context.Context, running *bool, err *error) {
	if *running {
		*err = errors.Join(*err, stopScheduler(ctx))
	}
}

// scheduleEnabled 报告当前配置是否允许本进程启动调度执行器。
func scheduleEnabled(ctx context.Context) bool {
	return g.Cfg().MustGet(ctx, "schedule.enabled", true).Bool()
}

// stopScheduler 使用独立于运行上下文的超时上下文，等待已接收的任务结束。
// 此时运行上下文通常已取消，不能直接用它等待清理。
func stopScheduler(ctx context.Context) error {
	stopCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout(ctx))
	defer cancel()
	return schedule.Shutdown(stopCtx)
}
