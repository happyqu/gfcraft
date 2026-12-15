package menu

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
	"github.com/happyqu/gfcraft/manifest/migrations"
)

// setupMenuDeleteTest 初始化独立测试库，并把 DAO 默认连接指向该库。
func TestMenuMySQL(t *testing.T) {
	redisAddr := os.Getenv("CACHE_TEST_REDIS_ADDR")
	if redisAddr == "" {
		t.Skip("set CACHE_TEST_REDIS_ADDR to an isolated Redis instance")
	}
	db := mysqltest.New(t)
	ctx := context.Background()
	t.Chdir(filepath.Join("..", "..", "..", "..", "..", ".."))
	all, err := migration.LoadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	// 仅初始化系统表和菜单同步表，避免依赖其他业务模块的迁移数据。
	for _, item := range all {
		if item.Version > "000002" {
			break
		}
		for _, statement := range item.Statements {
			if _, err := db.Exec(statement); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.Exec("INSERT INTO sys_role(name,code,status) VALUES('超级管理员','admin:administrator',1)"); err != nil {
		t.Fatal(err)
	}

	var name string
	if err := db.QueryRow("SELECT DATABASE()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf("app:\n  env: test\nredis:\n  prefix: %q\n  cache:\n    address: %q\n", name, redisAddr))
	if err != nil {
		t.Fatal(err)
	}
	previousAdapter := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() {
		_, _ = g.Redis("cache").Do(ctx, "DEL", name+":test:casbin:policy:version")
		g.Cfg().SetAdapter(previousAdapter)
	})
	config, err := mysqltest.ParseConfig(os.Getenv("GFCRAFT_BOOTSTRAP_TEST_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	config.Name = name
	previous := gdb.GetAllConfig()
	if err := gdb.SetConfig(gdb.Config{"default": {config}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gdb.SetConfig(previous) })
	// GoFrame 缓存默认 DAO 连接；这些用例共用本次创建的测试库，每个用例清空菜单数据。
	for _, tc := range []struct {
		name string
		run  func(*testing.T, context.Context)
	}{
		{"delete subtree", testDeleteRemovesWholeSubtree},
		{"delete role bindings and permissions", testDeleteCascadesRoleBindingsAndPermissions},
		{"validate parent and load roles", testMenuParentAndRoleList},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, table := range []string{"sys_menu", "sys_menu_sync", "sys_role_menu", "sys_permission", "casbin_rule"} {
				if _, err := db.Exec("TRUNCATE TABLE " + table); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := db.Exec("DELETE FROM sys_role WHERE code <> 'admin:administrator'"); err != nil {
				t.Fatal(err)
			}
			tc.run(t, ctx)
		})
	}
}

func activeMenuCount(t *testing.T, ctx context.Context, ids ...int) int {
	t.Helper()
	count, err := dao.SysMenu.Ctx(ctx).WhereIn(dao.SysMenu.Columns().Id, ids).Count()
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func testDeleteRemovesWholeSubtree(t *testing.T, ctx context.Context) {
	cols := dao.SysMenu.Columns()
	for _, item := range []struct {
		id, parent int
		name       string
	}{
		{1, 0, "根菜单"},
		{2, 1, "子菜单"},
		{3, 2, "孙菜单"},
		{4, 0, "其他菜单"},
	} {
		if _, err := dao.SysMenu.Ctx(ctx).Data(map[string]any{
			cols.Id:       item.id,
			cols.ParentId: item.parent,
			cols.Name:     item.name,
			cols.Status:   1,
		}).Insert(); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := Delete(ctx, &v1.MenuDeleteReq{Id: 1}); err != nil {
		t.Fatal(err)
	}

	if count := activeMenuCount(t, ctx, 1, 2, 3); count != 0 {
		t.Fatalf("子树未全部删除: %d", count)
	}
	if count := activeMenuCount(t, ctx, 4); count != 1 {
		t.Fatalf("非子树菜单被误删: %d", count)
	}
}

func testDeleteCascadesRoleBindingsAndPermissions(t *testing.T, ctx context.Context) {
	cols := dao.SysMenu.Columns()
	for _, item := range []struct {
		id, parent  int
		name, perms string
	}{
		{1, 0, "根菜单", "admin:sys:user"},
		{2, 1, "子菜单", ""},
		{3, 0, "其他菜单", "admin:sys:order"},
	} {
		if _, err := dao.SysMenu.Ctx(ctx).Data(map[string]any{
			cols.Id:       item.id,
			cols.ParentId: item.parent,
			cols.Name:     item.name,
			cols.Perms:    item.perms,
			cols.Status:   1,
		}).Insert(); err != nil {
			t.Fatal(err)
		}
	}

	roleResult, err := dao.SysRole.Ctx(ctx).Data(map[string]any{
		dao.SysRole.Columns().Name:   "编辑",
		dao.SysRole.Columns().Code:   "admin:editor",
		dao.SysRole.Columns().Status: 1,
	}).Insert()
	if err != nil {
		t.Fatal(err)
	}
	roleID, err := roleResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = dao.SysRoleMenu.Ctx(ctx).Data(map[string]any{
		dao.SysRoleMenu.Columns().RoleId: roleID,
		dao.SysRoleMenu.Columns().MenuId: 2,
	}).Insert(); err != nil {
		t.Fatal(err)
	}
	if _, err = dao.SysMenu.DB().Model("sys_menu_sync").Ctx(ctx).Data(map[string]any{
		"config_key": "system/user",
		"module_key": "system",
		"menu_id":    1,
	}).Insert(); err != nil {
		t.Fatal(err)
	}
	if _, err = dao.SysPermission.Ctx(ctx).Data(map[string]any{
		dao.SysPermission.Columns().Name: "用户查询",
		dao.SysPermission.Columns().Code: "admin:sys:user:query",
	}).Insert(); err != nil {
		t.Fatal(err)
	}
	for _, permission := range []string{
		"admin:sys:user:query",
		"admin:sys:user:update",
		"admin:sys:order:query",
		"admin:custom:read",
	} {
		if _, err = dao.CasbinRule.Ctx(ctx).Data(map[string]any{
			dao.CasbinRule.Columns().Ptype: "p",
			dao.CasbinRule.Columns().V0:    "role:admin:editor",
			dao.CasbinRule.Columns().V1:    permission,
			dao.CasbinRule.Columns().V2:    "*",
		}).Insert(); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := Delete(ctx, &v1.MenuDeleteReq{Id: 1}); err != nil {
		t.Fatal(err)
	}

	if count := activeMenuCount(t, ctx, 1, 2); count != 0 {
		t.Fatalf("菜单子树未删除: %d", count)
	}
	if count := activeMenuCount(t, ctx, 3); count != 1 {
		t.Fatalf("非子树菜单被误删: %d", count)
	}
	roleMenuCount, err := dao.SysRoleMenu.Ctx(ctx).
		Where(dao.SysRoleMenu.Columns().RoleId, roleID).
		Where(dao.SysRoleMenu.Columns().MenuId, 2).
		Count()
	if err != nil {
		t.Fatal(err)
	}
	if roleMenuCount != 0 {
		t.Fatalf("角色菜单关联未清理: %d", roleMenuCount)
	}
	syncCount, err := dao.SysMenu.DB().Model("sys_menu_sync").Ctx(ctx).
		Where("menu_id", 1).
		Count()
	if err != nil {
		t.Fatal(err)
	}
	if syncCount != 0 {
		t.Fatalf("菜单同步关联未清理: %d", syncCount)
	}
	for permission, want := range map[string]int{
		"admin:sys:user:query":  1,
		"admin:sys:user:update": 0,
		"admin:sys:order:query": 1,
		"admin:custom:read":     1,
	} {
		count, err := dao.CasbinRule.Ctx(ctx).
			Where(dao.CasbinRule.Columns().V0, "role:admin:editor").
			Where(dao.CasbinRule.Columns().V1, permission).
			Count()
		if err != nil {
			t.Fatal(err)
		}
		if count != want {
			t.Fatalf("权限 %s 数量=%d，期望 %d", permission, count, want)
		}
	}
}
