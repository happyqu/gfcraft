package page

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/util/gconv"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao"
	adminRole "github.com/happyqu/gfcraft/internal/module/system/service/admin/role"
)

type RolePage struct{ adminx.BasePage }

func NewRolePage() *RolePage {
	return &RolePage{
		BasePage: adminx.NewBasePage("sys:role").
			WithTitle("角色管理").
			WithDao(dao.SysRole),
	}
}

func (p *RolePage) Grid() *adminx.Grid {
	cols := dao.SysRole.Columns()
	grid := adminx.NewGrid()
	grid.Column(cols.Id, "ID").Sortable().Width(80)
	grid.Column(cols.Name, "角色名称").MinWidth(160)
	grid.Column(cols.Code, "角色编码").MinWidth(220).Copyable()
	grid.Column(cols.Status, "状态").Tag(enabledOptions()).Width(90)
	grid.Column(cols.CreatedAt, "创建时间").Width(180).Sortable()
	grid.Column(cols.UpdatedAt, "更新时间").Width(180).Hide()
	grid.DefaultSort(cols.Id, "desc")
	return grid
}

func (p *RolePage) Filter() *adminx.Filter {
	cols := dao.SysRole.Columns()
	filter := adminx.NewFilter()
	filter.Text(cols.Name, "角色名称").Like()
	filter.Text(cols.Code, "角色编码").Like()
	filter.Select(cols.Status, "状态").Options(enabledOptions())
	filter.DateRange(cols.CreatedAt, "创建时间")
	return filter
}

func (p *RolePage) Form() *adminx.Form {
	return adminx.NewForm()
}

func (p *RolePage) Detail() *adminx.Detail {
	cols := dao.SysRole.Columns()
	detail := adminx.NewDetail()
	detail.Field(cols.Id, "ID")
	detail.Field(cols.Name, "角色名称")
	detail.Field(cols.Code, "角色编码")
	detail.Field(cols.Status, "状态").Using(enabledOptions())
	detail.Field(cols.CreatedAt, "创建时间")
	detail.Field(cols.UpdatedAt, "更新时间")
	return detail
}

func (p *RolePage) Actions() *adminx.Actions {
	actions := adminx.NewActions().Create(false).Edit(false).Delete(false).BatchDelete(false)

	actions.Page("create", "添加角色").
		Pinned().
		Type(adminx.ActionType.Primary).
		Access(adminx.Permission("sys:role:create")).
		Form(roleCreateForm(false)).
		Handler(roleCreateAction)

	actions.Row("edit", "编辑").
		Access(adminx.Permission("sys:role:update")).
		Form(roleEditForm()).
		Handler(roleEditAction)

	actions.Row("permissions", "权限").
		Access(adminx.Permission("sys:role:update")).
		Iframe("/embed/user/role-permission").
		Query("permissionRoleId", "id").
		LinkSize("80vw", "min(720px, 76vh)")

	actions.Row("copy", "复制角色").
		Access(adminx.Permission("sys:role:create")).
		Form(roleCreateForm(true)).
		Handler(roleCopyAction)

	actions.Row("delete", "删除").
		Type(adminx.ActionType.Danger).
		Access(adminx.Permission("sys:role:delete")).
		Confirm("确认删除该角色？角色下存在用户时不能删除。").
		Handler(roleDeleteAction)

	actions.Batch("batchDelete", "批量删除").
		Type(adminx.ActionType.Danger).
		Access(adminx.Permission("sys:role:delete")).
		Confirm("确认删除选中的角色？").
		Handler(roleBatchDeleteAction)

	return actions
}

func roleCreateForm(copying bool) *adminx.Form {
	cols := dao.SysRole.Columns()
	form := adminx.NewForm()
	name := form.Text(cols.Name, "角色名称").
		Required().
		Regex(`^.{2,50}$`, "角色名称长度必须为 2-50 位")
	code := form.Text(cols.Code, "角色编码").
		Required().
		Placeholder("admin:operator").
		Regex(`^admin:[a-zA-Z0-9][a-zA-Z0-9_-]*$`, "角色编码必须使用 admin: 前缀，名称只能包含字母、数字、下划线和短横线")
	status := form.Switch(cols.Status, "状态")
	if copying {
		name.Default("").Placeholder("请输入新角色名称")
		code.Default("").Placeholder("请输入新的 admin: 角色编码")
	} else {
		status.Default(1)
	}
	return form
}

func roleEditForm() *adminx.Form {
	cols := dao.SysRole.Columns()
	form := adminx.NewForm()
	form.Text(cols.Name, "角色名称").
		Required().
		Regex(`^.{2,50}$`, "角色名称长度必须为 2-50 位")
	form.Text(cols.Code, "角色编码").
		Required().
		Regex(`^admin:[a-zA-Z0-9][a-zA-Z0-9_-]*$`, "角色编码必须使用 admin: 前缀，名称只能包含字母、数字、下划线和短横线")
	form.Switch(cols.Status, "状态")
	return form
}

func roleCreateInput(payload map[string]any) *v1.RoleCreateReq {
	status := 1
	if value, ok := payload["status"]; ok {
		status = gconv.Int(value)
	}
	return &v1.RoleCreateReq{
		Name:   gconv.String(payload["name"]),
		Code:   gconv.String(payload["code"]),
		Status: status,
	}
}

func roleCreateAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	if _, err := adminRole.Create(ctx, roleCreateInput(req.Payload)); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "角色创建成功", RefreshGrid: true, CloseModal: true}, nil
}

func roleCopyAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	if err := adminRole.Copy(ctx, req.ID, roleCreateInput(req.Payload)); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "角色复制成功", RefreshGrid: true, CloseModal: true}, nil
}

func roleEditAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	if _, err := adminRole.Update(ctx, &v1.RoleUpdateReq{
		Id:     req.ID,
		Name:   gconv.String(req.Payload["name"]),
		Code:   gconv.String(req.Payload["code"]),
		Status: gconv.Int(req.Payload["status"]),
	}); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "角色保存成功", RefreshGrid: true, CloseModal: true}, nil
}

func roleDeleteAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	if _, err := adminRole.Delete(ctx, &v1.RoleDeleteReq{Id: req.ID}); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "角色删除成功", RefreshGrid: true}, nil
}

func roleBatchDeleteAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	succeeded, failures := 0, make([]string, 0)
	for _, id := range req.IDs {
		if _, err := adminRole.Delete(ctx, &v1.RoleDeleteReq{Id: id}); err != nil {
			failures = append(failures, fmt.Sprintf("%d: %v", id, err))
			continue
		}
		succeeded++
	}
	message := fmt.Sprintf("已删除 %d 个角色", succeeded)
	if len(failures) > 0 {
		message += fmt.Sprintf("，%d 个失败：%v", len(failures), failures)
	}
	return &adminx.ActionResult{Message: message, RefreshGrid: true, CloseModal: true}, nil
}
