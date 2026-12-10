package engine

import (
	"context"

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
// 当前执行代次由数据库在配置变更时更新，旧定时器不能领取新代次。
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
