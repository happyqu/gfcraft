package page

import "testing"

func TestScheduleRequestPageReadOnly(t *testing.T) {
	page := NewScheduleRequestPage()
	if page.Permission() != "sys:scheduleRequest" {
		t.Fatalf("权限标识=%s", page.Permission())
	}
	if page.Table() != "sys_schedule_request" {
		t.Fatalf("数据表=%s", page.Table())
	}

	actions := page.Actions()
	if actions.CreateEnabled || actions.EditEnabled || actions.DeleteEnabled || actions.BatchDeleteEnabled {
		t.Fatal("执行请求页面不允许新增、编辑、删除或批量删除")
	}
	if !actions.SearchEnabled || !actions.DetailEnabled || !actions.ExportEnabled {
		t.Fatal("执行请求页面应保留搜索、详情和导出")
	}

	grid := page.Grid()
	if grid.DefaultSortBy != "id" || grid.DefaultSortDir != "desc" {
		t.Fatalf("默认排序=%s %s", grid.DefaultSortBy, grid.DefaultSortDir)
	}
}
