package access_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
)

type trashPage struct {
	pageconfig.BasePage
	grid  *pageconfig.Grid
	query *pageconfig.Query
}

func (p *trashPage) Actions() *pageconfig.Actions { return pageconfig.NewActions().Edit(false) }
func (p *trashPage) Grid() *pageconfig.Grid       { return p.grid }
func (p *trashPage) Filter() *pageconfig.Filter   { return nil }
func (p *trashPage) Form() *pageconfig.Form       { return nil }
func (p *trashPage) Query() *pageconfig.Query     { return p.query }
func (p *trashPage) Scope(_ context.Context, scope pageconfig.ModelScope, m *gdb.Model) (*gdb.Model, error) {
	return m.Where("tenant_id", 42), nil
}

func TestTrashPermissions(t *testing.T) {
	p := &trashPage{BasePage: pageconfig.NewBasePage("item"), grid: pageconfig.NewGrid()}
	grants := map[string]bool{"item:query": true}
	ctx := access.WithTestAuthorizer(context.Background(), func(code string) bool { return grants[code] }, func(roles []string) bool { return roles[0] == "staff" })
	check := func(view, restore bool) {
		t.Helper()
		trash := schema.BuildRequestSchema(ctx, p).Grid.Trash
		if (trash != nil) != view || (trash != nil && trash.Restore) != restore {
			t.Fatalf("unexpected schema %#v", trash)
		}
		for _, mode := range []string{"deleted", "all"} {
			if (query.CheckTrashMode(ctx, p, mode) == nil) != view {
				t.Fatalf("unexpected access for %s", mode)
			}
		}
		if !restore {
			if _, err := engine.RestoreRecord(ctx, p, 1); err == nil || !strings.Contains(err.Error(), "无权") {
				t.Fatalf("restore: %v", err)
			}
		}
	}
	check(false, false)
	p.grid.WithForceDelete()
	grants["item:delete"] = true
	if access.CanForceDelete(ctx, p) {
		t.Fatal("未开启回收站")
	}
	delete(grants, "item:delete")
	p.grid.WithTrashed()
	if _, err := engine.ForceDeleteRecord(ctx, p, 7); err == nil || !strings.Contains(err.Error(), "无权") {
		t.Fatal(err)
	}
	grants["item:delete"] = true
	if !schema.BuildRequestSchema(ctx, p).Grid.Trash.ForceDelete {
		t.Fatal("缺少彻底删除权限")
	}
	p.grid.WithForceDelete(pageconfig.Roles("other"))
	if access.CanForceDelete(ctx, p) {
		t.Fatal("绕过角色限制")
	}
	delete(grants, "item:delete")
	check(true, false)
	p.grid.WithRestore()
	check(true, false)
	p.grid.WithRestore(pageconfig.Permission("item:recover"))
	check(true, false)
	grants["item:recover"] = true
	check(true, true)
	p.grid.WithRestore(pageconfig.Roles("staff"))
	check(true, true)
	p.grid.WithRestore()
	grants["item:update"] = true
	check(true, true)
	p.grid.WithTrashed(pageconfig.Permission("item:delete"))
	check(false, false)
	grants["item:delete"] = true
	check(true, true)
	p.grid.WithRestore(pageconfig.Roles("other"))
	check(true, false)
	grants["item:query"] = false
	check(false, false)
	if query.CheckTrashMode(ctx, p, "normal") != nil || query.CheckTrashMode(ctx, p, "bad") == nil {
		t.Fatal("invalid mode handling")
	}
}

type unscopedActionPage struct{ pageconfig.BasePage }

func (*unscopedActionPage) Grid() *pageconfig.Grid     { return pageconfig.NewGrid().WithTrashed() }
func (*unscopedActionPage) Form() *pageconfig.Form     { return nil }
func (*unscopedActionPage) Filter() *pageconfig.Filter { return nil }

type trashDriver struct{ *mysql.Driver }

func (d *trashDriver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &trashDriver{&mysql.Driver{Core: core}}, nil
}
func (d *trashDriver) TableFields(_ context.Context, table string, _ ...string) (map[string]*gdb.TableField, error) {
	if table == "events" {
		return map[string]*gdb.TableField{"removed_on": {Name: "removed_on", Type: "bigint"}}, nil
	}
	if table == "" {
		return nil, nil
	}
	return map[string]*gdb.TableField{"id": {Name: "id", Type: "int", Key: "PRI"}, "deleted_at": {Name: "deleted_at", Type: "datetime", Index: 1}}, nil
}

// 不连接真实数据库，仅提供事务边界，实际读写 SQL 由 ORM Hook 校验。
type trashConnector struct{}

func (trashConnector) Connect(context.Context) (driver.Conn, error) { return trashConn{}, nil }
func (trashConnector) Driver() driver.Driver                        { return nil }

type trashConn struct{}

func (trashConn) Close() error                        { return nil }
func (trashConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (trashConn) Begin() (driver.Tx, error)           { return trashTx{}, nil }

type trashTx struct{}

func (trashTx) Commit() error   { return nil }
func (trashTx) Rollback() error { return nil }
func (d *trashDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(trashConnector{}), nil
}

type ctxOnlyDAO struct{ dao *trashDAO }

func (d ctxOnlyDAO) Ctx(ctx context.Context) *gdb.Model { return d.dao.Ctx(ctx) }

type trashDAO struct {
	db    gdb.DB
	hooks gdb.HookHandler
}

func (d *trashDAO) Table() string { return "items" }
func (d *trashDAO) DB() gdb.DB    { return d.db }
func (d *trashDAO) Ctx(ctx context.Context) *gdb.Model {
	return d.db.Model("items").Safe().Ctx(ctx).Hook(d.hooks)
}

func TestTrashListAndRestore(t *testing.T) {
	old := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent("{}")
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(old) })
	ctx := access.WithTestAuthorizer(context.Background(), func(string) bool { return true }, nil)
	if err := gdb.Register("adminx_trash", &trashDriver{&mysql.Driver{}}); err != nil {
		t.Fatal(err)
	}
	db, err := gdb.New(gdb.ConfigNode{Type: "adminx_trash", Name: "trash"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx)
	dao := &trashDAO{db: db}
	p := &trashPage{BasePage: pageconfig.NewBasePage("item").WithDao(dao), grid: pageconfig.NewGrid().WithTrashed().WithRestore()}
	p.grid.Column("id")
	t.Run("仅声明Ctx的DAO不能回退到默认库", func(t *testing.T) {
		unknown := &trashPage{BasePage: pageconfig.NewBasePage("item").WithDao(ctxOnlyDAO{dao}).WithTable("items"), grid: p.grid}
		for _, mode := range []string{"deleted", "all"} {
			if _, err := engine.GetList(ctx, unknown, &engine.ListInput{TrashMode: mode}); err == nil || !strings.Contains(err.Error(), "无法确认软删除数据源") {
				t.Fatalf("未知数据源未拒绝: %v", err)
			}
		}
		unknown.query = pageconfig.NewQuery(unknown.Dao()).Table("items")
		if _, err := engine.GetList(ctx, unknown, &engine.ListInput{TrashMode: "all"}); err == nil || !strings.Contains(err.Error(), "无法确认软删除数据源") {
			t.Fatalf("显式表名不能替代数据库来源: %v", err)
		}
		unknown.query = pageconfig.NewQuery(dao)
		if _, err := engine.RestoreRecord(ctx, unknown, 7); err == nil || !strings.Contains(err.Error(), "无法确认软删除数据源") {
			t.Fatalf("未知写库未拒绝: %v", err)
		}
	})
	mode := "deleted"
	writes := 0
	dao.hooks.Select = func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		s := strings.ToLower(strings.ReplaceAll(in.Sql, "`", ""))
		if !strings.Contains(s, "tenant_id") || (mode == "deleted") != strings.Contains(s, "deleted_at is not null") || (mode == "normal") != strings.Contains(s, "deleted_at is null") {
			t.Fatalf("%s SQL: %s", mode, s)
		}
		if strings.Contains(s, "count(") {
			return gdb.Result{{"count": gvar.New(1)}}, nil
		}
		return gdb.Result{{"id": gvar.New(7), "deleted_at": gvar.New("2026-05-01 00:00:00")}}, nil
	}
	dao.hooks.Update = func(_ context.Context, in *gdb.HookUpdateInput) (sql.Result, error) {
		s := strings.ToLower(strings.ReplaceAll(in.Condition, "`", ""))
		data := in.Data.(map[string]any)
		if v, ok := data["deleted_at"]; !ok || v != nil || !strings.Contains(s, "tenant_id") || !strings.Contains(s, "deleted_at=") || !strings.Contains(s, "id=") || !in.IsTransaction() {
			t.Fatalf("unexpected update %s %#v", s, data)
		}
		writes++
		return driver.RowsAffected(2 - writes), nil
	}
	for _, mode = range []string{"normal", "all", "deleted"} {
		if _, err := engine.ExportData(ctx, p, &engine.ListInput{TrashMode: mode}); err != nil {
			t.Fatal(err)
		}
		res, err := engine.GetList(ctx, p, &engine.ListInput{TrashMode: mode})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.List) != 1 || (res.List[0]["_deleted"] == true) != (mode != "normal") {
			t.Fatalf("%s rows: %#v", mode, res)
		}
	}
	lockHeld := false
	p.query = pageconfig.NewQuery(dao).Alias("i").LeftJoin("owners o", "o.id=i.owner_id").Select("i.id")
	dao.hooks.Select = func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		s := strings.ToLower(strings.ReplaceAll(in.Sql, "`", ""))
		if !strings.Contains(s, " join ") {
			if !in.IsTransaction() || !strings.Contains(s, "for update") || !strings.Contains(s, "tenant_id") || !strings.Contains(s, "from items ") || strings.Contains(s, "deleted_at is null") {
				t.Fatalf("未锁定主表: %s", s)
			}
			lockHeld = true
			return gdb.Result{{"deleted_at": gvar.New("2026-05-01 00:00:00")}}, nil
		}
		if !strings.Contains(s, "from items as i") || strings.Contains(s, "i.deleted_at is null") {
			t.Fatalf("主表软删除限制异常: %s", s)
		}
		if strings.Contains(s, "limit 1") && (!lockHeld || !in.IsTransaction() || !strings.Contains(s, "for update")) {
			t.Fatalf("恢复未锁定读取: %s", s)
		}
		if !strings.Contains(s, "i.deleted_at is not null") || !strings.Contains(s, "o.deleted_at is null") || !strings.Contains(s, "tenant_id") {
			t.Fatalf("join scoping: %s", s)
		}
		if strings.Contains(s, "count(") {
			return gdb.Result{{"count": gvar.New(1)}}, nil
		}
		if !strings.Contains(s, "i.deleted_at as adminx_deleted_at") {
			t.Fatalf("projection: %s", s)
		}
		return gdb.Result{{"id": gvar.New(7), "adminx_deleted_at": gvar.New("2026-05-01 00:00:00")}}, nil
	}
	res, err := engine.GetList(ctx, p, &engine.ListInput{TrashMode: "deleted"})
	if err != nil || len(res.List) != 1 || res.List[0]["_deletedAt"] != "2026-05-01 00:00:00" {
		t.Fatalf("join: %#v %v", res, err)
	}
	p.query = pageconfig.NewQuery(dao).Alias("i").Select("i.id").Using(func(_ context.Context, m *gdb.Model) (*gdb.Model, error) {
		return m.LeftJoin("owners o", "o.id=i.owner_id"), nil
	})
	if _, err := engine.GetList(ctx, p, &engine.ListInput{TrashMode: "deleted"}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.RestoreRecord(ctx, p, 7); err != nil {
		t.Fatal(err)
	}
	lockHeld = false
	if _, err := engine.RestoreRecord(ctx, p, 7); err == nil {
		t.Fatal("stale restore succeeded")
	}
	newTrashFixture := func() (*trashPage, *trashDAO) {
		d := &trashDAO{db: db}
		return &trashPage{
			BasePage: pageconfig.NewBasePage("item").WithDao(d),
			grid:     pageconfig.NewGrid().WithTrashed().WithRestore(),
			query:    pageconfig.NewQuery(d).Alias("i").LeftJoin("owners o", "o.id=i.owner_id").Select("i.id"),
		}, d
	}
	t.Run("仅对锁定的已删除记录执行物理删除", func(t *testing.T) {
		p, dao := newTrashFixture()
		if _, err := engine.ForceDeleteRecord(ctx, p, 7); err == nil || !strings.Contains(err.Error(), "无权") {
			t.Fatal("默认不应允许物理删除")
		}
		p.grid.WithForceDelete()
		lockHeld := false
		dao.hooks.Select = func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			if !in.IsTransaction() || !strings.Contains(in.Sql, "FOR UPDATE") {
				t.Fatalf("未锁定记录: %s", in.Sql)
			}
			stamp := gvar.New("2026-05-01 00:00:00")
			if !strings.Contains(in.Sql, "JOIN") {
				lockHeld = true
				return gdb.Result{{"deleted_at": stamp}}, nil
			}
			if !lockHeld {
				t.Fatal("应先锁定写表再检查读取范围")
			}
			return gdb.Result{{query.DeleteAlias: stamp}}, nil
		}
		calls := 0
		dao.hooks.Delete = func(_ context.Context, in *gdb.HookDeleteInput) (sql.Result, error) {
			calls++
			s := strings.ReplaceAll(in.Condition, "`", "")
			if !lockHeld || !in.IsTransaction() || !strings.Contains(s, "tenant_id") || !strings.Contains(s, "deleted_at=") || !strings.Contains(s, "id=") {
				t.Fatal(s)
			}
			lockHeld = false
			return driver.RowsAffected(2 - calls), nil
		}
		if _, err := engine.ForceDeleteRecord(ctx, p, 7); err != nil || calls != 1 {
			t.Fatalf("物理删除失败: %v", err)
		}
		if _, err := engine.ForceDeleteRecord(ctx, p, 7); err == nil {
			t.Fatal("删除零行不应成功")
		}
	})
	t.Run("写库已恢复时中止", func(t *testing.T) {
		p, dao := newTrashFixture()
		p.grid.WithForceDelete()
		dao.hooks.Select = func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			if !in.IsTransaction() || !strings.Contains(in.Sql, "FOR UPDATE") || strings.Contains(in.Sql, "JOIN") {
				t.Fatalf("未先锁定写表: %s", in.Sql)
			}
			return gdb.Result{{"deleted_at": gvar.New(nil)}}, nil
		}
		dao.hooks.Update = func(context.Context, *gdb.HookUpdateInput) (sql.Result, error) {
			t.Fatal("已恢复记录不应写入")
			return nil, nil
		}
		dao.hooks.Delete = func(context.Context, *gdb.HookDeleteInput) (sql.Result, error) {
			t.Fatal("不允许删除正常记录")
			return nil, nil
		}
		if _, err := engine.ForceDeleteRecord(ctx, p, 7); err == nil || !strings.Contains(err.Error(), "已恢复") {
			t.Fatalf("应拒绝删除正常记录: %v", err)
		}
		if _, err := engine.RestoreRecord(ctx, p, 7); err == nil || !strings.Contains(err.Error(), "已恢复") {
			t.Fatalf("错误: %v", err)
		}
	})
	t.Run("DAO拒绝读取时不允许查询导出或恢复", func(t *testing.T) {
		old := dao.hooks
		defer func() { dao.hooks = old }()
		denied := errors.New("DAO refused read")
		dao.hooks.Select = func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			if !strings.Contains(in.Sql, "JOIN") {
				return old.Select(ctx, in)
			}
			return nil, denied
		}
		dao.hooks.Update = func(context.Context, *gdb.HookUpdateInput) (sql.Result, error) {
			t.Fatal("拒绝读取后不应更新")
			return nil, nil
		}
		for _, mode := range []string{"all", "deleted"} {
			req := &engine.ListInput{TrashMode: mode}
			if _, err := engine.GetList(ctx, p, req); !errors.Is(err, denied) {
				t.Fatalf("列表 Hook: %v", err)
			}
			if _, err := engine.ExportData(ctx, p, req); !errors.Is(err, denied) {
				t.Fatalf("导出 Hook: %v", err)
			}
		}
		if _, err := engine.RestoreRecord(ctx, p, 7); !errors.Is(err, denied) {
			t.Fatalf("恢复 Hook: %v", err)
		}
	})
	t.Run("非Scope页面也拒绝已删除记录", func(t *testing.T) {
		page := &unscopedActionPage{BasePage: p.BasePage}
		dao.hooks.Select = func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			if !strings.Contains(strings.ToLower(strings.ReplaceAll(in.Sql, "`", "")), "deleted_at is null") {
				t.Fatal(in.Sql)
			}
			return gdb.Result{{"id": gvar.New(1)}}, nil
		}
		actions := pageconfig.NewActions()
		for _, a := range []*pageconfig.Action{actions.Row("inspect", "检查"), actions.Batch("run", "运行")} {
			a.Handler(func(context.Context, *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
				t.Fatal("已删除记录进入操作")
				return nil, nil
			})
			req := pageconfig.ActionRequest{ID: 7}
			if a.ScopeValue == pageconfig.ActionScopeBatch {
				req = pageconfig.ActionRequest{IDs: []int{1, 7}}
			}
			if _, err := engine.ExecutePageAction(ctx, page, a, req); err == nil || !strings.Contains(err.Error(), "记录不存在") {
				t.Fatalf("预检查失败 %v", err)
			}
		}
	})
	t.Run("自定义整数删除列", func(t *testing.T) {
		custom, err := gdb.New(gdb.ConfigNode{Type: "adminx_trash", Name: "custom", DeletedAt: "removed_on"})
		if err != nil {
			t.Fatal(err)
		}
		defer custom.Close(ctx)
		f, err := query.ResolveDeleteField(ctx, custom, custom.Model("events"), "events")
		if err != nil || f.Name != "removed_on" || f.ActiveValue != 0 {
			t.Fatalf("删除字段处理失败 %#v %v", f, err)
		}
		if f.IsDeleted(gvar.New(0)) || !f.IsDeleted(gvar.New(1700000000)) || !strings.Contains(f.DisplayTime(gvar.New(1700000000)), "2023-") {
			t.Fatal("整数软删除时间处理异常")
		}
		if _, err := query.ResolveDeleteField(ctx, custom, custom.Model("items"), "items"); err == nil {
			t.Fatal("缺少配置字段时不应放开查询")
		}
	})
}
