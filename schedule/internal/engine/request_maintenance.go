package engine

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/happyqu/gfcraft/internal/dao"
)

const (
	defaultRequestPendingTimeout = 1800 // seconds
	defaultRequestRetentionDays = 30
	requestMaintenanceBatch = 500
)

func requestPendingTimeout(ctx context.Context) int {
	seconds := g.Cfg().MustGet(ctx, "schedule.requestPendingTimeout", defaultRequestPendingTimeout).Int()
	if seconds <= 0 {
		return defaultRequestPendingTimeout
	}
	return seconds
}

func requestRetentionDays(ctx context.Context) int {
	days := g.Cfg().MustGet(ctx, "schedule.requestRetentionDays", defaultRequestRetentionDays).Int()
	if days < 0 {
		return defaultRequestRetentionDays
	}
	return days
}

// Both expiry and claiming use the same database clock and complementary
// predicates, so a request cannot be claimed after its waiting deadline.
func pendingAgePredicate(operator string, timeout int) string {
	return fmt.Sprintf("created_at %s DATE_SUB(CURRENT_TIMESTAMP, INTERVAL %d SECOND)", operator, timeout)
}

func expirePendingOn(model *gdb.Model, timeout int) error {
	_, err := model.Where("status", "pending").
		Where(pendingAgePredicate("<", timeout)).
		Data(g.Map{
			"status": requestStatusExpired,
			"message": "等待执行超时，请重新提交",
			"finished_at": gdb.Raw("CURRENT_TIMESTAMP"),
		}).Update()
	return err
}

// Each poll expires at most one batch across the queue. Selection and claim
// also reject expired rows, even if an old backlog takes several polls to mark.
func expirePendingRequests(ctx context.Context, timeout int) error {
	model := backgroundModel(ctx, dao.SysScheduleRequest.DB(), requestTable).
		OrderAsc("created_at").Limit(requestMaintenanceBatch)
	return expirePendingOn(model, timeout)
}

// Delete only conclusively ended requests. Keep interrupted/unknown outcomes
// for operator investigation; never delete pending or running requests.
func purgeRequestHistory(ctx context.Context, days int) error {
	if days <= 0 {
		return nil
	}
	_, err := backgroundModel(ctx, dao.SysScheduleRequest.DB(), requestTable).
		Unscoped().
		WhereIn("status", []string{StatusSuccess, StatusFailed, StatusTimeout, StatusSkipped, requestStatusExpired}).
		Where(fmt.Sprintf("finished_at < DATE_SUB(CURRENT_TIMESTAMP, INTERVAL %d DAY)", days)).
		OrderAsc("finished_at").Limit(requestMaintenanceBatch).Delete()
	return err
}
