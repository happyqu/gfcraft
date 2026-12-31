package page

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/schedule"
	"github.com/happyqu/gfcraft/utils/exception"
)

type ScheduleTaskPage struct{ adminx.BasePage }

func NewScheduleTaskPage() *ScheduleTaskPage {
	return &ScheduleTaskPage{
		BasePage: adminx.NewBasePage("sys:scheduleTask").
			WithTitle("计划任务").
			WithDao(dao.SysScheduleTask),
	}
}

func (p *ScheduleTaskPage) Grid() *adminx.Grid {
	cols := dao.SysScheduleTask.Columns()
	grid := adminx.NewGrid()
	grid.Column(cols.Id, "ID").Sortable().Width(80)
	grid.Column(cols.Code, "任务编码").MinWidth(220).Copyable()
	grid.Column(cols.Name, "任务名称").MinWidth(160)
	grid.Column(cols.GroupName, "分组").Tag(scheduleGroupOptions()).Width(110)
	grid.Column(cols.Cron, "Cron").MinWidth(160).Copyable()
	grid.Column(cols.Enabled, "启用").Bool(map[int]bool{1: true, 0: false}).Width(90)
	grid.Column(cols.Mode, "模式").Tag(scheduleModeOptions()).Width(100)
	grid.Column("limited_run_count", "已领取次数").Width(110)
	grid.Column(cols.NoOverlap, "防重叠").Bool(map[int]bool{1: true, 0: false}).Width(100)
	grid.Column(cols.SingleNode, "单节点").Bool(map[int]bool{1: true, 0: false}).Width(100)
	grid.Column(cols.MaxRuntimeSeconds, "最长运行(秒)").Width(130)
	grid.Column(cols.Status, "状态").Tag(scheduleStatusOptions()).Width(100)
	grid.Column(cols.LastStatus, "最近结果").Tag(scheduleStatusOptions()).Width(110)
	grid.Column(cols.LastMessage, "最近消息").MinWidth(180).Hide()
	grid.Column(cols.LastRunAt, "最近执行").Width(180)
	grid.Column("request_id", "最近请求编号").Width(130).Copyable()
	grid.Column("request_status", "请求状态").Tag(scheduleRequestStatusOptions()).Width(110)
	grid.Column("request_message", "请求消息").MinWidth(220)
	grid.Resolver("request_id", scheduleRequestRows)
	grid.Column(cols.UpdatedAt, "更新时间").Width(180).Hide()
	grid.DefaultSort(dao.SysScheduleTask.Columns().Id, "desc")
	grid.RowAction("run", "立即执行").Type(adminx.ActionType.Primary).Icon("VideoPlay").Confirm("确认立即执行该计划任务？").Handle(scheduleRunAction)
	return grid
}

func (p *ScheduleTaskPage) Filter() *adminx.Filter {
	cols := dao.SysScheduleTask.Columns()
	filter := adminx.NewFilter()
	filter.Text(cols.Code, "任务编码").Like()
	filter.Text(cols.Name, "任务名称").Like()
	filter.Select(cols.GroupName, "分组").Options(scheduleGroupOptions())
	filter.Select(cols.Enabled, "启用").Options(enabledOptions())
	filter.Select(cols.Status, "状态").Options(scheduleStatusOptions())
	return filter
}

func (p *ScheduleTaskPage) Form() *adminx.Form {
	cols := dao.SysScheduleTask.Columns()
	form := adminx.NewForm()
	form.Text(cols.Code, "任务编码").Disabled().Help("任务编码由代码注册，后台不允许新增未知任务")
	form.Text(cols.Name, "任务名称").Disabled()
	form.Text(cols.GroupName, "分组").Disabled()
	form.Text(cols.Cron, "Cron 表达式").Required().Help("六段式：秒 分 时 日 月 周。每分钟执行一次为 0 * * * * *")
	form.Switch(cols.Enabled, "启用").ActiveValue(1).InactiveValue(0).Default(1)
	form.Select(cols.Mode, "运行模式").Options(scheduleModeOptions()).Required()
	form.Number(cols.Times, "执行次数").Default(0).Help("指定次数按定时处理器启动次数累计，重启不清零，手动执行不计入")
	form.Switch(cols.NoOverlap, "防止重叠执行").ActiveValue(1).InactiveValue(0)
	form.Switch(cols.SingleNode, "多节点仅执行一次").ActiveValue(1).InactiveValue(0)
	form.Number(cols.MaxRuntimeSeconds, "最长运行时间(秒)").Default(300).Required()
	form.Text(cols.RunWindowStart, "允许开始时间").Placeholder("00:00").Help("可选，格式 HH:mm")
	form.Text(cols.RunWindowEnd, "允许结束时间").Placeholder("23:59").Help("可选，格式 HH:mm，支持跨午夜，例如 22:00 至 02:00")
	form.Text(cols.Envs, "允许运行环境").Placeholder("uat,prod-cn").Help("填写自定义 app.env，区分大小写；逗号分隔，留空表示所有环境")
	form.Textarea(cols.Remark, "备注")
	form.Columns(2)
	return form
}

func (p *ScheduleTaskPage) Actions() *adminx.Actions {
	return adminx.NewActions().Create(false).Delete(false).BatchDelete(false).Export(false)
}

func (p *ScheduleTaskPage) Hooks() *adminx.Hooks {
	return adminx.NewHooks().
		Submitted(func(ctx context.Context, tx gdb.TX, data adminx.FormData) error {
			cols := dao.SysScheduleTask.Columns()
			if err := schedule.Validate(data.String(cols.Cron), data.String(cols.Mode),
				data.Int(cols.Times), data.Int(cols.MaxRuntimeSeconds)); err != nil {
				return err
			}
			return schedule.ValidateRunWindow(data.String(cols.RunWindowStart), data.String(cols.RunWindowEnd))
		}).
		Saving(func(_ context.Context, tx gdb.TX, data adminx.FormData) (*adminx.FormResult, error) {
			if err := resetScheduleTaskRunsOnChange(tx, data); err != nil {
				return nil, err
			}
			return &adminx.FormResult{Message: "保存成功，执行器将自动加载配置", RefreshGrid: adminx.Bool(true)}, nil
		})
}

func resetScheduleTaskRunsOnChange(tx gdb.TX, data adminx.FormData) error {
	cols := dao.SysScheduleTask.Columns()
	var changes []string
	var args []any
	for _, group := range []struct {
		condition string
		fields    []string
	}{
		{"NOT (`%s` <=> ?)", []string{cols.Enabled, cols.Times, cols.NoOverlap, cols.SingleNode, cols.MaxRuntimeSeconds}},
		// 数据库默认排序规则忽略大小写，运行环境等文本配置按原值比较。
		{"NOT (CAST(`%s` AS BINARY) <=> CAST(? AS BINARY))", []string{cols.Cron, cols.Mode, cols.RunWindowStart, cols.RunWindowEnd, cols.Envs}},
	} {
		for _, field := range group.fields {
			if value, ok := data[field]; ok {
				changes = append(changes, fmt.Sprintf(group.condition, field))
				args = append(args, value)
			}
		}
	}
	if len(changes) == 0 {
		return nil
	}
	_, err := tx.Model(dao.SysScheduleTask.Table()).WherePri(data.Int(cols.Id)).
		Where("("+strings.Join(changes, " OR ")+")", args...).
		Data(gdb.Map{
			"limited_run_generation": gdb.Raw("limited_run_generation + 1"),
			"limited_run_count":      0,
		}).Update()
	return err
}

func scheduleRunAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	code, err := scheduleTaskCodeByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	id, err := schedule.RequestRun(ctx, code)
	if err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: fmt.Sprintf("执行请求 #%d 已受理（重复提交沿用原请求），可在「执行请求」页面查询", id), RefreshGrid: true}, nil
}

func scheduleRequestRows(ctx context.Context, rows adminx.Rows) error {
	codes := make([]string, 0, len(rows))
	for _, row := range rows {
		codes = append(codes, row.String("code"))
	}
	requests, err := schedule.LatestRequests(ctx, codes)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if request, ok := requests[row.String("code")]; ok {
			row.Set("request_id", request.ID)
			row.Set("request_status", request.Status)
			row.Set("request_message", request.Message)
		}
	}
	return nil
}

func scheduleRequestStatusOptions() adminx.Options {
	return adminx.OptionItems("pending", "等待领取", "running", "执行中", "success", "成功", "failed", "失败", "timeout", "超时", "skipped", "跳过", "interrupted", "中断待核实", "expired", "等待超时")
}

func scheduleTaskCodeByID(ctx context.Context, id int) (string, error) {
	var task *entity.SysScheduleTask
	if err := dao.SysScheduleTask.Ctx(ctx).WherePri(id).Scan(&task); err != nil {
		return "", err
	}
	if task == nil || strings.TrimSpace(task.Code) == "" {
		return "", exception.Error("计划任务不存在")
	}
	return task.Code, nil
}

func scheduleModeOptions() adminx.Options {
	return adminx.OptionItems(
		schedule.ModeNormal, "普通",
		schedule.ModeOnce, "单次",
		schedule.ModeTimes, "指定次数",
	)
}

func scheduleStatusOptions() adminx.Options {
	return adminx.OptionItems(
		schedule.StatusIdle, "空闲",
		"stopped", "已暂停",
		schedule.StatusRunning, "运行中",
		schedule.StatusSuccess, "成功",
		schedule.StatusFailed, "失败",
		schedule.StatusTimeout, "超时",
		schedule.StatusSkipped, "跳过",
	)
}

func enabledOptions() adminx.Options {
	return adminx.OptionItems(
		1, "启用",
		0, "禁用",
	)
}

func scheduleGroupOptions() adminx.Options {
	return adminx.OptionItems(
		"system", "系统",
		"shop", "商城",
		"member", "会员",
		"point", "积分",
		"yuyue", "预约",
	)
}
