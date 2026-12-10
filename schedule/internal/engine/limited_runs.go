package engine

import (
	"context"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/happyqu/gfcraft/internal/dao"
)

type limitedRunGenerationKey struct{}

func limitedRunMax(mode string, times int) int {
	switch mode {
	case ModeOnce:
		return 1
	case ModeTimes:
		return times
	default:
		return 0
	}
}

func limitedRunsExhausted(cfg taskConfig) bool {
	limit := limitedRunMax(cfg.Mode, cfg.Times)
	return cfg.LimitedRunGeneration != 0 && limit > 0 && cfg.LimitedRunCount >= limit
}

// 领取发生在处理器调用前，失败、超时及进程退出都不返还次数。
// 当前执行代次由 resetLimitedRunGeneration 在配置变更时推进，旧定时器不能领取新代次。
func claimLimitedRun(ctx context.Context, code string, generation uint64, limit int) (bool, error) {
	if generation == 0 || limit <= 0 {
		return false, nil
	}
	result, err := dao.SysScheduleTask.Ctx(ctx).
		Where("code", code).
		Where("enabled", 1).
		Where("limited_run_generation", generation).
		WhereLT("limited_run_count", limit).
		Data(gdb.Map{"limited_run_count": gdb.Raw("limited_run_count + 1")}).
		Update()
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// ResetLimitedRun 推进代次并清零已领取次数，使计入次数的任务重新可用。
//
// 早期版本由数据库触发器在 UPDATE 时隐式完成；触发器会限制云数据库能力且难以排查，
// 现改为显式调用：修改执行配置（后台页面、schedule:sync）或手动重置时触发。
func (s *Scheduler) ResetLimitedRun(ctx context.Context, code string) error {
	return resetLimitedRunGeneration(ctx, code)
}

// resetLimitedRunGeneration 推进代次并清零已领取次数。
func resetLimitedRunGeneration(ctx context.Context, code string) error {
	if strings.TrimSpace(code) == "" {
		return errors.New("task code is required")
	}
	_, err := dao.SysScheduleTask.Ctx(ctx).
		Where("code", code).
		Data(gdb.Map{
			"limited_run_generation": gdb.Raw("limited_run_generation + 1"),
			"limited_run_count":      0,
		}).
		Update()
	return err
}
