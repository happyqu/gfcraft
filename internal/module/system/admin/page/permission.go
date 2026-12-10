package page

import (
	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/access"
)

type PermissionPage struct{ adminx.BasePage }

func NewPermissionPage() *PermissionPage {
	return &PermissionPage{BasePage: adminx.NewBasePage("sys:permission").WithTitle("权限管理").WithDao(dao.SysPermission)}
}

func (p *PermissionPage) Grid() *adminx.Grid {
	cols := dao.SysPermission.Columns()
	grid := adminx.NewGrid()
	grid.Column(cols.Id, "ID").Sortable().Width(80)
	grid.Column(cols.Name, "权限名称").MinWidth(180)
	grid.Column(cols.Code, "权限编码").MinWidth(220)
	grid.Column(cols.CreatedAt, "创建时间").Width(180)
	grid.Column(cols.UpdatedAt, "更新时间").Width(180).Hide()
	grid.DefaultSort("id", "desc")
	return grid
}

func (p *PermissionPage) Filter() *adminx.Filter {
	cols := dao.SysPermission.Columns()
	filter := adminx.NewFilter()
	filter.Text(cols.Name, "权限名称").Like()
	filter.Text(cols.Code, "权限编码").Like()
	filter.DateRange(cols.CreatedAt, "创建时间")
	return filter
}

func (p *PermissionPage) Form() *adminx.Form {
	cols := dao.SysPermission.Columns()
	form := adminx.NewForm()
	form.Text(cols.Name, "权限名称").Required()
	form.Text(cols.Code, "权限编码").Required().Placeholder("admin:lottery:win:audit").
		Regex(access.AdminPermissionPattern, "权限编码必须是完整的 admin: 编码，且不能包含空白或逗号")
	return form
}

func (p *PermissionPage) Actions() *adminx.Actions {
	return adminx.NewActions().
		BatchDelete(false).
		Export(false)
}
