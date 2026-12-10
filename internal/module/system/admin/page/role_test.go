package page

import "testing"

func TestRolePageActions(t *testing.T) {
	page := NewRolePage()
	if page.Permission() != "sys:role" {
		t.Fatalf("权限标识=%s", page.Permission())
	}
	if page.Table() != "sys_role" {
		t.Fatalf("数据表=%s", page.Table())
	}

	actions := page.Actions()
	if actions.CreateEnabled || actions.EditEnabled || actions.DeleteEnabled || actions.BatchDeleteEnabled {
		t.Fatal("角色管理应使用自定义操作，不能开启内置写操作")
	}
	if !actions.SearchEnabled || !actions.DetailEnabled || !actions.ExportEnabled {
		t.Fatal("角色管理应保留搜索、详情和导出")
	}
	assertActionList(t, "页面级", actions.PageActions, map[string]string{
		"create": "sys:role:create",
	})
	assertActionList(t, "行级", actions.RowActions, map[string]string{
		"edit":        "sys:role:update",
		"permissions": "sys:role:update",
		"copy":        "sys:role:create",
		"delete":      "sys:role:delete",
	})
	assertActionList(t, "批量", actions.BatchActions, map[string]string{
		"batchDelete": "sys:role:delete",
	})

	for _, action := range actions.RowActions {
		if action.Name != "permissions" {
			continue
		}
		if action.LinkValue == nil || action.LinkValue.Path != "/embed/user/role-permission" ||
			action.LinkValue.Query["permissionRoleId"] != "id" {
			t.Fatalf("角色权限操作配置不正确：%+v", action.LinkValue)
		}
	}
}
