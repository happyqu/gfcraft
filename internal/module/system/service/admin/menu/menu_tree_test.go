package menu

import (
	"context"
	"slices"
	"testing"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
)

func TestBuildMenuTree(t *testing.T) {
	menus := []*entity.SysMenu{
		{Id: 5, ParentId: 2}, {Id: 2}, {Id: 3, ParentId: 2}, {Id: 1},
		{Id: 4, ParentId: 99}, {Id: 6, ParentId: 7}, {Id: 7, ParentId: 6},
	}
	roles := map[int][]string{3: {"editor", "operator"}}
	tree := buildMenuTree(menus, roles)
	if len(tree) != 2 || tree[0]["id"] != 2 || tree[1]["id"] != 1 {
		t.Fatalf("根菜单或顺序错误: %v", tree)
	}
	children := tree[0]["children"].([]map[string]interface{})
	if len(children) != 2 || children[0]["id"] != 5 || children[1]["id"] != 3 {
		t.Fatalf("子菜单或顺序错误: %v", children)
	}
	if !slices.Equal(children[1]["roles"].([]string), roles[3]) || children[0]["roles"].([]string) != nil {
		t.Fatalf("菜单角色不匹配: %v", children)
	}
	if leaf := children[0]["children"].([]map[string]interface{}); leaf == nil || len(leaf) != 0 {
		t.Fatalf("叶子菜单应返回空数组: %v", leaf)
	}
	if _, ok := buildMenuTree(menus, nil)[0]["roles"]; ok {
		t.Fatal("用户菜单不应包含角色列表")
	}
}

func testMenuParentAndRoleList(t *testing.T, ctx context.Context) {
	if _, err := Create(ctx, &v1.MenuCreateReq{Name: "孤立菜单", ParentId: 99}); err == nil {
		t.Fatal("不应允许创建孤立菜单")
	}
	var parent int
	var ids []int
	for _, name := range []string{"根菜单", "子菜单", "孙菜单"} {
		res, err := Create(ctx, &v1.MenuCreateReq{Name: name, ParentId: parent, Status: 1})
		if err != nil {
			t.Fatal(err)
		}
		parent = res.Id
		ids = append(ids, parent)
	}
	for _, target := range []int{99, ids[2]} {
		if _, err := Update(ctx, &v1.MenuUpdateReq{Id: ids[0], Name: "根菜单", ParentId: target}); err == nil {
			t.Fatalf("不应允许父菜单 %d", target)
		}
	}
	if _, err := dao.SysRoleMenu.Ctx(ctx).Data(map[string]any{"role_id": 1, "menu_id": ids[1]}).Insert(); err != nil {
		t.Fatal(err)
	}
	res, err := List(ctx, &v1.MenuListReq{})
	if err != nil {
		t.Fatal(err)
	}
	tree := res.List.([]map[string]interface{})
	if len(tree) != 1 || tree[0]["id"] != ids[0] {
		t.Fatalf("非法移动不应改变原树: %v", tree)
	}
	child := tree[0]["children"].([]map[string]interface{})[0]
	if !slices.Equal(child["roles"].([]string), []string{"admin:administrator"}) {
		t.Fatalf("菜单角色错误: %v", child)
	}

	// 模拟旧数据中已经存在的父子环，删除不得无限遍历或部分删除。
	if _, err := dao.SysMenu.Ctx(ctx).Where("id", ids[0]).Data("parent_id", ids[2]).Update(); err != nil {
		t.Fatal(err)
	}
	if _, err := Delete(ctx, &v1.MenuDeleteReq{Id: ids[0]}); err == nil || activeMenuCount(t, ctx, ids...) != 3 {
		t.Fatal("存在循环引用时应拒绝删除")
	}
	if _, err := Update(ctx, &v1.MenuUpdateReq{Id: ids[0], Name: "根菜单", ParentId: 0, Status: 1}); err != nil {
		t.Fatalf("修正为根菜单失败: %v", err)
	}
}
