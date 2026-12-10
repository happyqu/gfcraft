package menu

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
	"github.com/happyqu/gfcraft/manifest/migrations"
)

// setupMenuDeleteTest 初始化独立测试库，并把 DAO 默认连接指向该库。
func setupMenuDeleteTest(t *testing.T) context.Context {
	t.Helper()
	db := mysqltest.New(t)
	ctx := context.Background()
	_, source, _, _ := runtime.Caller(0)
	t.Chdir(filepath.Join(filepath.Dir(source), "../../../../.."))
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

	var name string
	if err := db.QueryRow("SELECT DATABASE()").Scan(&name); err != nil {
		t.Fatal(err)
	}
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
	return ctx
}

func activeMenuCount(t *testing.T, ctx context.Context, ids ...int) int {
	t.Helper()
	count, err := dao.SysMenu.Ctx(ctx).WhereIn(dao.SysMenu.Columns().Id, ids).Count()
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func TestDeleteRemovesWholeSubtree(t *testing.T) {
	ctx := setupMenuDeleteTest(t)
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

func TestDeleteRejectsSubtreeAssignedToRole(t *testing.T) {
	ctx := setupMenuDeleteTest(t)
	cols := dao.SysMenu.Columns()
	if _, err := dao.SysMenu.Ctx(ctx).Data(map[string]any{
		cols.Id:       1,
		cols.ParentId: 0,
		cols.Name:     "根菜单",
		cols.Status:   1,
	}).Insert(); err != nil {
		t.Fatal(err)
	}
	if _, err := dao.SysMenu.Ctx(ctx).Data(map[string]any{
		cols.Id:       2,
		cols.ParentId: 1,
		cols.Name:     "子菜单",
		cols.Status:   1,
	}).Insert(); err != nil {
		t.Fatal(err)
	}
	if _, err := dao.SysRoleMenu.Ctx(ctx).Data(map[string]any{
		dao.SysRoleMenu.Columns().RoleId: 1,
		dao.SysRoleMenu.Columns().MenuId: 2,
	}).Insert(); err != nil {
		t.Fatal(err)
	}

	if _, err := Delete(ctx, &v1.MenuDeleteReq{Id: 1}); err == nil {
		t.Fatal("子树存在角色关联时仍删除了菜单")
	}
	if count := activeMenuCount(t, ctx, 1, 2); count != 2 {
		t.Fatalf("拒绝删除后菜单发生变化: %d", count)
	}
}
