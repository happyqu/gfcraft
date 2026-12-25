package page

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/model/entity"
)

func TestUserDetailFields(t *testing.T) {
	page := NewUserPage()
	selected := page.Query().SelectValues
	fields := map[string]bool{}
	for _, field := range page.Detail().Fields {
		fields[field.Name] = true
	}
	if slices.Contains(selected, "sys_user.*") || slices.Contains(selected, "*") {
		t.Fatal("用户详情应显式指定查询字段")
	}
	for _, field := range reflect.VisibleFields(reflect.TypeOf(entity.SysUser{})) {
		name := field.Tag.Get("orm")
		if name == "password" || name == "deleted_at" {
			if fields[name] || slices.Contains(selected, "sys_user."+name) {
				t.Errorf("用户详情不得查询或展示字段 %s", name)
			}
			continue
		}
		if name != "" && (!fields[name] || !slices.Contains(selected, "sys_user."+name)) {
			t.Errorf("用户详情缺少字段 %s", name)
		}
	}
}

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

func TestUserPasswordChangedAtEdit(t *testing.T) {
	for _, field := range userEditForm().Fields {
		if field.Name == "password_changed_at" && field.Type == "datetime" && !field.Disabled && !field.Readonly {
			return
		}
	}
	t.Fatal("编辑页应允许修改密码修改时间")
}

func TestUserGridLabels(t *testing.T) {
	for _, tc := range []struct {
		field, source string
		value         any
		label, color  string
	}{
		{"frozen_label", "isFrozen", 0, "正常", "primary"},
		{"frozen_label", "isFrozen", "1", "已冻结", "danger"},
		{"status_label", "status", 1, "启用", "primary"},
		{"status_label", "status", "0", "已注销", "danger"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			row := adminx.Row{tc.source: tc.value}
			for _, col := range NewUserPage().Grid().Columns {
				if col.Name != tc.field || col.Resolver == nil {
					continue
				}
				got, err := col.Resolver(t.Context(), row)
				colors, _ := col.Props["types"].(map[string]string)
				if err != nil || got != tc.label || colors[tc.label] != tc.color || row[tc.source] != tc.value {
					t.Fatalf("label=%v colors=%v row=%v err=%v", got, colors, row, err)
				}
				return
			}
			t.Fatalf("未配置标签 %s", tc.field)
		})
	}
}

func TestUserFreezeFields(t *testing.T) {
	var visible []string
	for _, col := range NewUserPage().Grid().Columns {
		if !col.HiddenValue {
			visible = append(visible, col.Name)
		}
	}
	if !strings.Contains(strings.Join(visible, ","), "frozen_label,status_label,created_at,updated_at") {
		t.Fatalf("用户列表列顺序异常 %v", visible)
	}
	for _, name := range visible {
		if name == "password_changed_at" {
			t.Fatal("用户列表不应显示密码修改时间")
		}
	}
	fields := userEditForm().Fields
	for i, field := range fields {
		if field.Name == "is_frozen" && i+1 < len(fields) && fields[i+1].Name == "status" {
			return
		}
	}
	t.Fatal("编辑页登录冻结应在状态前面")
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
