package menusync

import (
	"context"
	"testing"
)

func testConfig() *Config {
	return &Config{Modules: []*ModuleConfig{{Key: "system", Title: "系统管理", Pages: []*PageConfig{{Key: "user", Title: "用户管理", Type: "custom", Path: "/user/list", Perms: "sys:user"}}}}}
}

func TestExistingMenusAreNotModified(t *testing.T) {
	config := testConfig()
	menus := []menuRow{{ID: 10, menuInput: menuInput{Name: "old root", Status: 1}}, {ID: 20, menuInput: menuInput{ParentId: 99, Name: "old user", Path: "/old", Status: 1}}}
	bindings := map[string]binding{"system": {Module: "system", MenuID: 10}, "system/user": {Module: "system", MenuID: 20}, "system/removed": {Module: "system", MenuID: 30}}
	ops, result, err := plan(config, menus, bindings, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 0 || result.Unchanged != 2 || ops[1].ID != 20 {
		t.Fatalf("identity lost: %+v %+v", ops, result)
	}
	if ops[1].Input.Name != "old user" || ops[1].Input.Path != "/old" || ops[1].Input.ParentId != 99 {
		t.Fatalf("已存在菜单被配置覆盖: %+v", ops[1].Input)
	}
	if last := result.Changes[len(result.Changes)-1]; last.Action != "removed" || last.MenuID != 30 {
		t.Fatalf("missing removed report: %+v", result)
	}
}

func TestUnboundMenusAreNotAdopted(t *testing.T) {
	config := testConfig()
	menus := []menuRow{{ID: 10, menuInput: menuInput{Name: "系统管理", Status: 1}}, {ID: 20, menuInput: menuInput{ParentId: 10, Name: "用户管理", Path: "/user/list", Perms: "admin:sys:user", Status: 1}}}
	ops, result, err := plan(config, menus, map[string]binding{}, Options{})
	if err != nil || result.Created != 2 || ops[0].ID >= 0 || ops[1].ID >= 0 {
		t.Fatalf("未绑定菜单不应按名称或路径自动关联: %+v %v", result, err)
	}
}

func TestBoundMenuIdentityConflicts(t *testing.T) {
	menus := []menuRow{
		{ID: 10, menuInput: menuInput{Name: "系统管理", Status: 1}},
		{ID: 20, menuInput: menuInput{ParentId: 10, Name: "用户管理", Path: "/user/list", Perms: "admin:sys:user", Status: 1}},
	}
	bindings := map[string]binding{"system": {Module: "system", MenuID: 10}, "system/user": {Module: "system", MenuID: 20}}
	for _, tc := range []struct{ name, path, perms string }{
		{"路径和权限均相同", "/user/list", "sys:user"},
		{"仅路径相同", "/user/list", "sys:newUser"},
		{"仅权限相同", "/new-user/list", "sys:user"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := testConfig()
			child := config.Modules[0].Pages[0]
			child.Key, child.Path, child.Perms = "newUser", tc.path, tc.perms
			if err := Validate(context.Background(), config); err != nil {
				t.Fatal(err)
			}
			if _, _, err := plan(config, menus, bindings, Options{}); err == nil {
				t.Fatal("不同稳定标识复用了已绑定菜单的路径或权限")
			}
		})
	}
	config := testConfig()
	config.Modules[0].Pages[0].Key = "newUser"
	config.Modules[0].Pages[0].Path = "/new-user/list"
	config.Modules[0].Pages[0].Perms = "sys:newUser"
	if err := Validate(context.Background(), config); err != nil {
		t.Fatal(err)
	}
	if _, result, err := plan(config, menus, bindings, Options{}); err != nil || result.Created != 1 {
		t.Fatalf("独立新菜单应可创建: %+v %v", result, err)
	}
}

func TestConfigurationChangesDoNotTouchExistingMenus(t *testing.T) {
	config := testConfig()
	if err := Validate(context.Background(), config); err != nil {
		t.Fatal(err)
	}
	menus := []menuRow{{ID: 1, menuInput: menuInput{Name: "系统管理", Status: 1}}}
	bindings := map[string]binding{"system": {Module: "system", MenuID: 1}}
	ops, _, err := plan(config, menus, bindings, Options{})
	if err != nil {
		t.Fatal(err)
	}
	menus = append(menus, menuRow{ID: 2, menuInput: ops[1].Input})
	bindings["system/user"] = binding{Module: "system", MenuID: 2}
	// 已存在菜单只登记身份，YAML 的排序和图标变化都不写库。
	config.Modules[0].Pages[0].Order = 9
	config.Modules[0].Pages[0].Icon = "User"
	unchanged, result, err := plan(config, menus, bindings, Options{})
	if err != nil || result.Unchanged != 2 || len(result.Changes) != 0 {
		t.Fatalf("已存在菜单不应产生变更: %+v %v", result, err)
	}
	if unchanged[1].Input.Icon != "" || unchanged[1].Input.OrderNum != 0 {
		t.Fatalf("已存在菜单被配置覆盖: %+v", unchanged[1].Input)
	}
	menus[1].Deleted = true
	if _, _, err = plan(config, menus, bindings, Options{}); err == nil {
		t.Fatal("silently recreated deleted menu")
	}
}

func TestBackendEditsArePreservedOnSync(t *testing.T) {
	config := testConfig()
	menus := []menuRow{
		{ID: 1, menuInput: menuInput{Name: "系统管理", Status: 1}},
		{ID: 2, menuInput: menuInput{ParentId: 1, Name: "后台用户管理", Path: "/admin-user", Perms: "admin:sys:user", Icon: "Setting", Status: 0, OrderNum: 8}},
	}
	bindings := map[string]binding{"system": {Module: "system", MenuID: 1}, "system/user": {Module: "system", MenuID: 2}}

	ops, result, err := plan(config, menus, bindings, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 0 || result.Unchanged != 2 || len(result.Changes) != 0 {
		t.Fatalf("已存在菜单不应产生变更: %+v", result)
	}
	if ops[1].Input.Name != "后台用户管理" || ops[1].Input.Path != "/admin-user" ||
		ops[1].Input.Status != 0 || ops[1].Input.OrderNum != 8 || ops[1].Input.Icon != "Setting" {
		t.Fatalf("后台修改的字段应保留: %+v", ops[1].Input)
	}
}
