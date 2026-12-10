package menusync

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
)

func setTestTimezone(t *testing.T, zone string) {
	t.Helper()
	previous := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent("app:\n  timezone: " + zone + "\n")
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
}

func TestMySQLMenuPreviewIdentityAndRemovedDefinitions(t *testing.T) {
	db := mysqltest.New(t)
	setTestTimezone(t, "Asia/Shanghai")
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("SET time_zone = '+00:00'"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := migration.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	config := testConfig()
	preview, err := SyncConfig(ctx, db, config, Options{DryRun: true})
	if err != nil || preview.Created != 2 {
		t.Fatalf("preview: %+v %v", preview, err)
	}
	var n int
	if err = db.QueryRow("SELECT COUNT(*) FROM sys_menu").Scan(&n); err != nil || n != 0 {
		t.Fatalf("preview wrote menus: %d %v", n, err)
	}
	if err = db.QueryRow("SELECT COUNT(*) FROM sys_menu_sync").Scan(&n); err != nil || n != 0 {
		t.Fatal("preview wrote identities")
	}
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	lower := time.Now().In(location).Add(-time.Second).Format(time.DateTime)
	first, err := SyncConfig(ctx, db, config, Options{})
	if err != nil || first.Created != 2 {
		t.Fatalf("first sync: %+v %v", first, err)
	}
	second, err := SyncConfig(ctx, db, config, Options{})
	if err != nil || second.Created != 0 || second.Unchanged != 2 {
		t.Fatalf("repeated sync: %+v %v", second, err)
	}
	var userID, systemID int
	if err = db.QueryRow("SELECT menu_id FROM sys_menu_sync WHERE config_key='system/user'").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT menu_id FROM sys_menu_sync WHERE config_key='system'").Scan(&systemID); err != nil {
		t.Fatal(err)
	}
	var created, updated string
	if err = db.QueryRow("SELECT DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'), DATE_FORMAT(updated_at,'%Y-%m-%d %H:%i:%s') FROM sys_menu WHERE id=?", userID).Scan(&created, &updated); err != nil {
		t.Fatal(err)
	}
	if created < lower || created > time.Now().In(location).Add(time.Second).Format(time.DateTime) || updated != created {
		t.Fatalf("新菜单时间未按上海时区写入: created=%s updated=%s", created, updated)
	}
	if _, err = db.Exec("INSERT INTO sys_role_menu(role_id,menu_id) VALUES(77,?)", userID); err != nil {
		t.Fatal(err)
	}
	child := config.Modules[0].Pages[0]
	child.Title = "新用户管理"
	child.Path = "/new-user/list"
	child.Order = 3
	config.Modules[0].Title = "系统设置"
	config.Modules[0].Pages = []*PageConfig{{Key: "group", Title: "账号分组", Type: "custom", Children: []*PageConfig{child}}}
	// 模拟后台维护后的菜单：名称、路径和排序都不应被 YAML 同步覆盖。
	if _, err = db.Exec("UPDATE sys_menu SET name='后台用户管理', path='/admin-user', order_num=8 WHERE id=?", userID); err != nil {
		t.Fatal(err)
	}
	// 使用旧时间确认同步不会写入已有菜单。
	if _, err = db.Exec("UPDATE sys_menu SET created_at='2020-01-01 00:00:00', updated_at='2020-01-01 00:00:00' WHERE id=?", userID); err != nil {
		t.Fatal(err)
	}
	lower = time.Now().In(location).Add(-time.Second).Format(time.DateTime)
	if _, err = SyncConfig(ctx, db, config, Options{}); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'), DATE_FORMAT(updated_at,'%Y-%m-%d %H:%i:%s') FROM sys_menu WHERE id=?", userID).Scan(&created, &updated); err != nil {
		t.Fatal(err)
	}
	if created != "2020-01-01 00:00:00" || updated != "2020-01-01 00:00:00" {
		t.Fatalf("已存在菜单被同步修改: created=%s updated=%s", created, updated)
	}
	var name, path string
	var parent, order int
	if err = db.QueryRow("SELECT name,path,parent_id,order_num FROM sys_menu WHERE id=?", userID).Scan(&name, &path, &parent, &order); err != nil {
		t.Fatal(err)
	}
	if name != "后台用户管理" || path != "/admin-user" || order != 8 || parent != systemID {
		t.Fatalf("已存在菜单的字段被 YAML 覆盖: name=%s path=%s parent=%d wantParent=%d order=%d", name, path, parent, systemID, order)
	}
	var groupID int
	if err = db.QueryRow("SELECT menu_id FROM sys_menu_sync WHERE config_key='system/group'").Scan(&groupID); err != nil || groupID <= 0 {
		t.Fatalf("new menu not created: group=%d err=%v", groupID, err)
	}
	if err = db.QueryRow("SELECT COUNT(*) FROM sys_role_menu WHERE role_id=77 AND menu_id=?", userID).Scan(&n); err != nil || n != 1 {
		t.Fatal("role binding lost")
	}
	config.Modules[0].Pages = nil
	removed, err := SyncConfig(ctx, db, config, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(removed.Changes) != 2 {
		t.Fatalf("removed menu reports: %+v", removed.Changes)
	}
	if err = db.QueryRow("SELECT COUNT(*) FROM sys_menu WHERE id=? AND status=1 AND deleted_at IS NULL", userID).Scan(&n); err != nil || n != 1 {
		t.Fatal("removed configuration deleted/disabled menu")
	}
}

func TestMySQLUnboundMenusAndLoadAllModules(t *testing.T) {
	db := mysqltest.New(t)
	setTestTimezone(t, "UTC")
	ctx := context.Background()
	if err := migration.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO sys_menu(id,parent_id,name,status) VALUES(10,0,'系统管理',1)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO sys_menu(id,parent_id,name,path,perms,status) VALUES(20,10,'用户管理','/user/list','admin:sys:user',1)"); err != nil {
		t.Fatal(err)
	}
	result, err := SyncConfig(ctx, db, testConfig(), Options{})
	if err != nil || result.Created != 2 {
		t.Fatalf("unbound menu creation: %+v %v", result, err)
	}
	var id int
	if err = db.QueryRow("SELECT menu_id FROM sys_menu_sync WHERE config_key='system/user'").Scan(&id); err != nil || id == 20 {
		t.Fatal("未绑定菜单被自动关联")
	}
	t.Chdir(filepath.Join("..", "..", "..", "..", "..", ".."))
	config, err := LoadWithOptions(ctx, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = SyncConfig(ctx, db, config, Options{}); err != nil {
		t.Fatal(err)
	}
	result, err = SyncConfig(ctx, db, config, Options{})
	if err != nil || result.Created != 0 {
		t.Fatalf("all module idempotency: %+v %v", result, err)
	}
}
