package page

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/schedule"
	"github.com/happyqu/gfcraft/utils/exception"
)

type ScheduleLogPage struct{ adminx.BasePage }

func NewScheduleLogPage() *ScheduleLogPage {
	return &ScheduleLogPage{
		BasePage: adminx.NewBasePage("sys:scheduleLog").
			WithTitle("计划任务日志").
			WithDao(dao.SysScheduleLog),
	}
}

func (p *ScheduleLogPage) Grid() *adminx.Grid {
	cols := dao.SysScheduleLog.Columns()
	grid := adminx.NewGrid().DeferredPagination()
	grid.Column(cols.Id, "ID").Sortable().Width(90)
	grid.Column(cols.TaskCode, "任务编码").MinWidth(220).Copyable()
	grid.Column(cols.TaskName, "任务名称").MinWidth(160)
	grid.Column(cols.Status, "状态").Tag(scheduleStatusOptions()).Width(100)
	grid.Column(cols.TriggerType, "触发方式").Tag(triggerTypeOptions()).Width(110)
	grid.Column(cols.StartedAt, "开始时间").Width(180)
	grid.Column(cols.FinishedAt, "结束时间").Width(180)
	grid.Column(cols.DurationMs, "耗时(ms)").Width(110)
	grid.Column(cols.Message, "消息").MinWidth(180)
	grid.Column(cols.Error, "错误").MinWidth(260).Hide()
	grid.DefaultSort(dao.SysScheduleLog.Columns().Id, "desc")
	return grid
}

func (p *ScheduleLogPage) Filter() *adminx.Filter {
	cols := dao.SysScheduleLog.Columns()
	filter := adminx.NewFilter()
	filter.Text(cols.TaskCode, "任务编码").Like()
	filter.Select(cols.Status, "状态").Options(scheduleStatusOptions())
	filter.Select(cols.TriggerType, "触发方式").Options(triggerTypeOptions())
	filter.DateRange(cols.CreatedAt, "创建时间")
	return filter
}

func (p *ScheduleLogPage) Form() *adminx.Form {
	cols := dao.SysScheduleLog.Columns()
	form := adminx.NewForm()
	form.Text(cols.TaskCode, "任务编码").Disabled()
	form.Text(cols.TaskName, "任务名称").Disabled()
	form.Text(cols.Status, "状态").Disabled()
	form.Text(cols.TriggerType, "触发方式").Disabled()
	form.Text(cols.StartedAt, "开始时间").Disabled()
	form.Text(cols.FinishedAt, "结束时间").Disabled()
	form.Number(cols.DurationMs, "耗时(ms)").Disabled()
	form.Textarea(cols.Message, "消息").Disabled()
	form.Textarea(cols.Error, "错误").Disabled()
	return form
}

func (p *ScheduleLogPage) Actions() *adminx.Actions {
	actions := adminx.NewActions().Create(false).Edit(false).Delete(false).BatchDelete(false).Export(false)
	actions.Page("clearBeforeDays", "清理日志").
		Type(adminx.ActionType.Warning).
		Icon("Delete").
		Confirm("确认物理删除指定天数前的计划任务日志吗？").
		Form(scheduleLogClearForm()).
		Handle(scheduleLogClearBeforeDaysAction)
	return actions
}

func triggerTypeOptions() adminx.Options {
	return adminx.OptionItems(
		schedule.TriggerSchedule, "定时",
		schedule.TriggerManual, "手动",
	)
}

func scheduleLogClearForm() *adminx.Form {
	form := adminx.NewForm()
	form.Number("days", "删除多少天前").Default(30).Required().Help("物理删除创建时间早于该天数的日志，例如 30 表示删除 30 天前的日志")
	return form
}

func scheduleLogClearBeforeDaysAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	days := gconv.Int(req.Payload["days"])
	if days <= 0 {
		return nil, exception.Error("天数必须大于 0")
	}

	cutoff := time.Now().AddDate(0, 0, -days)
	result, err := dao.SysScheduleLog.Ctx(ctx).
		WhereLT(dao.SysScheduleLog.Columns().CreatedAt, cutoff).
		Delete()
	if err != nil {
		return nil, err
	}

	affected, _ := result.RowsAffected()
	return &adminx.ActionResult{
		Message:     "已物理删除 " + gconv.String(affected) + " 条日志",
		RefreshGrid: true,
		CloseModal:  true,
	}, nil
}
