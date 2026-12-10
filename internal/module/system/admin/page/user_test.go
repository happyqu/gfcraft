package page

import (
	"strings"
	"testing"

	"github.com/happyqu/gfcraft/adminx"
)

func TestUserPageActions(t *testing.T) {
	page := NewUserPage()
	if page.Permission() != "sys:user" {
		t.Fatalf("权限标识=%s", page.Permission())
	}
	if page.Table() != "sys_user" {
		t.Fatalf("数据表=%s", page.Table())
	}

	actions := page.Actions()
	if actions.CreateEnabled || actions.EditEnabled || actions.DeleteEnabled || actions.BatchDeleteEnabled {
		t.Fatal("用户管理应使用自定义操作，不能开启内置写操作")
	}
	if !actions.SearchEnabled || !actions.DetailEnabled || !actions.ExportEnabled {
		t.Fatal("用户管理应保留搜索、详情和导出")
	}
	assertActionList(t, "页面级", actions.PageActions, map[string]string{
		"create": "sys:user:create",
	})
	assertActionList(t, "行级", actions.RowActions, map[string]string{
		"edit":           "sys:user:update",
		"changePassword": "sys:user:update",
		"delete":         "sys:user:delete",
	})
	assertActionList(t, "批量", actions.BatchActions, map[string]string{
		"batchDelete":  "sys:user:delete",
		"batchDisable": "sys:user:update",
	})

	query := page.Query()
	if query.DefaultSortBy != "id" || query.DefaultSortDir != "desc" {
		t.Fatalf("默认排序=%s %s", query.DefaultSortBy, query.DefaultSortDir)
	}
	var hasRoleIDs, hasRoleNames bool
	for _, field := range query.SelectValues {
		if field == "" {
			continue
		}
		if strings.Contains(field, "AS role_ids") {
			hasRoleIDs = true
		}
		if strings.Contains(field, "AS role_names") {
			hasRoleNames = true
		}
	}
	if !hasRoleIDs || !hasRoleNames {
		t.Fatal("用户列表查询必须同时返回角色 ID 和角色名称")
	}
}

func TestParseIDList(t *testing.T) {
	for _, test := range []struct {
		name  string
		value any
		want  []int
	}{
		{name: "逗号字符串", value: "3,5, 3,0", want: []int{3, 5}},
		{name: "单个数字", value: 7, want: []int{7}},
		{name: "数组", value: []any{"2", 4, 2}, want: []int{2, 4}},
		{name: "空值", value: nil, want: []int{}},
	} {
		got := parseIDList(test.value)
		if len(got) != len(test.want) {
			t.Fatalf("%s: got=%v want=%v", test.name, got, test.want)
		}
		for index := range test.want {
			if got[index] != test.want[index] {
				t.Fatalf("%s: got=%v want=%v", test.name, got, test.want)
			}
		}
	}
}

func assertActionList(t *testing.T, scope string, actions []*adminx.Action, expected map[string]string) {
	t.Helper()
	if len(actions) != len(expected) {
		t.Fatalf("%s操作数量=%d，期望=%d", scope, len(actions), len(expected))
	}
	for _, action := range actions {
		permission, ok := expected[action.Name]
		if !ok {
			t.Fatalf("%s存在未知操作：%s", scope, action.Name)
		}
		if action.AccessRule == nil || action.AccessRule.Permission != permission {
			t.Fatalf("%s操作 %s 的权限配置不正确", scope, action.Name)
		}
	}
}
