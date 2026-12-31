package page

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao"
	adminOperationLog "github.com/happyqu/gfcraft/internal/module/system/service/admin/operationlog"
	"github.com/happyqu/gfcraft/utils/exception"
)

type OperationLogPage struct{ adminx.BasePage }

func NewOperationLogPage() *OperationLogPage {
	return &OperationLogPage{
		BasePage: adminx.NewBasePage("sys:operationLog").
			WithTitle("操作日志").
			WithDao(dao.SysOperationLog()),
	}
}

func (p *OperationLogPage) Grid() *adminx.Grid {
	cols := dao.SysOperationLog().Columns()
	grid := adminx.NewGrid().DeferredPagination()
	grid.Column(cols.Id, "ID").Sortable().Width(90)
	grid.Column(cols.Username, "用户名").MinWidth(120)
	grid.Column(cols.Module, "操作模块").MinWidth(120)
	grid.Column(cols.Action, "操作类型").Tag(operationLogActionOptions()).Width(110)
	grid.Column(cols.Description, "操作描述").MinWidth(220)
	grid.Column(cols.ResourceType, "资源类型").MinWidth(110)
	grid.Column(cols.ResourceId, "资源ID").Width(100).Hide()
	grid.Column(cols.IpAddress, "IP地址").Width(140)
	grid.Column(cols.Status, "状态").Tag(operationLogStatusOptions()).Width(90)
	grid.Column(cols.Duration, "耗时(ms)").Width(100)
	grid.Column(cols.CreatedAt, "操作时间").Width(180).Sortable()
	grid.Column(cols.RequestData, "请求数据").OnDemand().ExportableColumn(false)
	grid.Column(cols.ResponseData, "响应数据").OnDemand().ExportableColumn(false)
	grid.Column(cols.UserAgent, "用户代理").OnDemand().ExportableColumn(false)
	grid.Column(cols.ErrorMsg, "错误信息").OnDemand()
	grid.DefaultSort(cols.Id, "desc")
	return grid
}

func (p *OperationLogPage) Filter() *adminx.Filter {
	cols := dao.SysOperationLog().Columns()
	filter := adminx.NewFilter()
	filter.Text(cols.Username, "用户名").Like()
	filter.Text(cols.Module, "操作模块")
	filter.Select(cols.Action, "操作类型").Options(operationLogActionOptions())
	filter.Select(cols.Status, "状态").Options(operationLogStatusOptions())
	filter.DateRange(cols.CreatedAt, "操作时间")
	return filter
}

func (p *OperationLogPage) Form() *adminx.Form {
	return adminx.NewForm()
}

func (p *OperationLogPage) Detail() *adminx.Detail {
	cols := dao.SysOperationLog().Columns()
	detail := adminx.NewDetail()
	detail.Field(cols.Id, "ID")
	detail.Field(cols.UserId, "用户ID")
	detail.Field(cols.Username, "用户名")
	detail.Field(cols.Module, "操作模块")
	detail.Field(cols.Action, "操作类型")
	detail.Field(cols.ResourceType, "资源类型")
	detail.Field(cols.ResourceId, "资源ID")
	detail.Field(cols.Description, "操作描述")
	detail.Field(cols.IpAddress, "IP地址")
	detail.Field(cols.Status, "状态")
	detail.Field(cols.Duration, "执行时长(ms)")
	detail.Field(cols.CreatedAt, "操作时间")
	detail.Divider("请求信息")
	detail.Field(cols.UserAgent, "用户代理")
	detail.Field(cols.RequestData, "请求数据")
	detail.Field(cols.ResponseData, "响应数据")
	detail.Field(cols.ErrorMsg, "错误信息")
	return detail
}

func (p *OperationLogPage) Actions() *adminx.Actions {
	actions := adminx.NewActions().Create(false).Edit(false)
	actions.Page("clear", "清空日志").
		Type(adminx.ActionType.Warning).
		Icon("Delete").
		Access(adminx.Permission("sys:operationLog:delete")).
		Confirm("确认清空操作日志吗？仅保留指定数量的最近日志。").
		Form(operationLogClearForm()).
		Handler(operationLogClearAction)
	return actions
}

func operationLogClearForm() *adminx.Form {
	form := adminx.NewForm()
	form.Number("keep_count", "保留数量").
		Default(1000).
		Required().
		Help("保留最近多少条日志，其余记录物理删除")
	return form
}

func operationLogClearAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	keepCount := gconv.Int(req.Payload["keep_count"])
	if keepCount <= 0 {
		return nil, exception.Error("保留数量必须大于 0")
	}

	if err := adminOperationLog.Clear(ctx, keepCount); err != nil {
		return nil, err
	}

	return &adminx.ActionResult{
		Message:     "操作日志已清理，保留最近 " + gconv.String(keepCount) + " 条",
		RefreshGrid: true,
		CloseModal:  true,
	}, nil
}

func operationLogActionOptions() adminx.Options {
	return adminx.OptionItems(
		"create", "新增",
		"update", "修改",
		"delete", "删除",
		"export", "导出",
		"query", "查询",
		"login", "登录",
		"logout", "登出",
		"other", "其他",
	)
}

func operationLogStatusOptions() adminx.Options {
	return adminx.OptionItems(
		1, "成功",
		0, "失败",
	)
}
