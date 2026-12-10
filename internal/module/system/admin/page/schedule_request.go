package page

import (
	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao"
)

type ScheduleRequestPage struct{ adminx.BasePage }

func NewScheduleRequestPage() *ScheduleRequestPage {
	return &ScheduleRequestPage{
		BasePage: adminx.NewBasePage("sys:scheduleRequest").
			WithTitle("执行请求").
			WithDao(dao.SysScheduleRequest),
	}
}

func (p *ScheduleRequestPage) Grid() *adminx.Grid {
	cols := dao.SysScheduleRequest.Columns()
	grid := adminx.NewGrid().DeferredPagination()
	grid.Column(cols.Id, "请求编号").Sortable().Width(100).Copyable()
	grid.Column(cols.TaskCode, "任务编码").MinWidth(220).Copyable()
	grid.Column(cols.Status, "状态").Tag(scheduleRequestStatusOptions()).Width(120)
	grid.Column(cols.Message, "消息").MinWidth(280)
	grid.Column(cols.CreatedAt, "创建时间").Width(180)
	grid.Column(cols.StartedAt, "开始时间").Width(180)
	grid.Column(cols.FinishedAt, "结束时间").Width(180)
	grid.Column(cols.HeartbeatAt, "心跳时间").Width(180).Hide()
	grid.DefaultSort(cols.Id, "desc")
	return grid
}

func (p *ScheduleRequestPage) Filter() *adminx.Filter {
	cols := dao.SysScheduleRequest.Columns()
	filter := adminx.NewFilter()
	filter.Number(cols.Id, "请求编号")
	filter.Text(cols.TaskCode, "任务编码").Like()
	filter.Select(cols.Status, "状态").Options(scheduleRequestStatusOptions())
	filter.DateRange(cols.CreatedAt, "创建时间")
	return filter
}

func (p *ScheduleRequestPage) Form() *adminx.Form {
	return adminx.NewForm()
}

func (p *ScheduleRequestPage) Detail() *adminx.Detail {
	return adminx.NewDetailFromGridAndForm(p.Grid(), nil)
}

func (p *ScheduleRequestPage) Actions() *adminx.Actions {
	return adminx.NewActions().Create(false).Edit(false).Delete(false).BatchDelete(false)
}
