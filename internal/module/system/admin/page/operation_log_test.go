package page

import (
	"slices"
	"testing"

	"github.com/happyqu/gfcraft/internal/dao"
)

func TestOperationLogOnDemandFields(t *testing.T) {
	page := NewOperationLogPage()
	cols := dao.SysOperationLog().Columns()
	want := []string{cols.RequestData, cols.ResponseData, cols.UserAgent, cols.ErrorMsg}
	var got, detail []string
	for _, field := range page.Detail().Fields {
		detail = append(detail, field.Name)
	}
	for _, column := range page.Grid().Columns {
		if !column.OnDemandValue {
			continue
		}
		got = append(got, column.Name)
		if !column.HiddenValue || !slices.Contains(detail, column.Name) {
			t.Errorf("按需字段 %s 应默认隐藏且可在详情中查看", column.Name)
		}
		if column.ExportableValue != (column.Name == cols.ErrorMsg) {
			t.Errorf("字段 %s 导出设置错误", column.Name)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("按需字段 = %v，期望 %v", got, want)
	}
}

func TestOperationLogPage(t *testing.T) {
	page := NewOperationLogPage()
	if page.Permission() != "sys:operationLog" {
		t.Fatalf("权限标识=%s", page.Permission())
	}
	if page.Table() != "sys_operation_log" {
		t.Fatalf("数据表=%s", page.Table())
	}

	actions := page.Actions()
	if actions.CreateEnabled || actions.EditEnabled {
		t.Fatal("操作日志页面不允许新增或编辑")
	}
	if !actions.DeleteEnabled || !actions.BatchDeleteEnabled || !actions.ExportEnabled ||
		!actions.SearchEnabled || !actions.DetailEnabled {
		t.Fatal("操作日志页面应保留删除、批量删除、导出、搜索和详情")
	}
	if len(actions.PageActions) != 1 {
		t.Fatalf("页面级操作数量=%d", len(actions.PageActions))
	}
	clearAction := actions.PageActions[0]
	if clearAction.Name != "clear" || clearAction.AccessRule == nil ||
		clearAction.AccessRule.Permission != "sys:operationLog:delete" {
		t.Fatalf("清空操作权限配置不正确：%+v", clearAction)
	}

	grid := page.Grid()
	if grid.DefaultSortBy != "id" || grid.DefaultSortDir != "desc" {
		t.Fatalf("默认排序=%s %s", grid.DefaultSortBy, grid.DefaultSortDir)
	}
	if detail := page.Detail(); detail == nil || len(detail.Fields) == 0 {
		t.Fatal("操作日志详情配置不能为空")
	}
}
