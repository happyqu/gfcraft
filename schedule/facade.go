package schedule

import (
	"context"

	"github.com/happyqu/gfcraft/schedule/consts"
	"github.com/happyqu/gfcraft/schedule/internal/engine"
	scheduletask "github.com/happyqu/gfcraft/schedule/task"
)

const (
	ModeNormal = consts.ModeNormal
	ModeOnce   = consts.ModeOnce
	ModeTimes  = consts.ModeTimes

	StatusIdle    = consts.StatusIdle
	StatusRunning = consts.StatusRunning
	StatusSuccess = consts.StatusSuccess
	StatusFailed  = consts.StatusFailed
	StatusTimeout = consts.StatusTimeout
	StatusSkipped = consts.StatusSkipped

	TriggerSchedule = consts.TriggerSchedule
	TriggerManual   = consts.TriggerManual

	WhenBusySkip = consts.WhenBusySkip
	WhenBusyWait = consts.WhenBusyWait
)

func Register(task scheduletask.Task) {
	engine.Register(task)
}

func RegisterAll(tasks []scheduletask.Task) {
	for _, task := range tasks {
		Register(task)
	}
}

func Start(ctx context.Context) error {
	return engine.Start(ctx)
}

func Shutdown(ctx context.Context) error { return engine.Default().Shutdown(ctx) }

func PrepareExecution(ctx context.Context) error { return engine.Default().PrepareExecution(ctx) }

func CheckTaskModule(code string) error { return engine.Default().CheckTaskModule(code) }

func RunNow(ctx context.Context, code string) error { return engine.Default().RunNow(ctx, code) }

func SyncKnownTasks(ctx context.Context) error { return engine.Default().SyncKnownTasks(ctx) }

// ResetLimitedRun 清空指定任务已领取的执行次数并推进执行代次。
//
// 用于手工修改数据库中的执行配置后，让 once / times 模式的任务重新可用。
func ResetLimitedRun(ctx context.Context, code string) error {
	return engine.Default().ResetLimitedRun(ctx, code)
}

// RequestRun queues a manual execution for a worker; it never executes in HTTP.
func RequestRun(ctx context.Context, code string) (int64, error) { return engine.RequestRun(ctx, code) }

type RequestStatus = engine.RequestStatus

func GetRequest(ctx context.Context, id int64) (*RequestStatus, error) {
	return engine.GetRequest(ctx, id)
}

func LatestRequests(ctx context.Context, codes []string) (map[string]RequestStatus, error) {
	return engine.LatestRequests(ctx, codes)
}

func Validate(cron, mode string, times, maxRuntime int) error {
	return engine.Validate(cron, mode, times, maxRuntime)
}

func ValidateRunWindow(start, end string) error { return engine.ValidateRunWindow(start, end) }
