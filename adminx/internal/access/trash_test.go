package access_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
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

func (p *trashPage) Grid() *pageconfig.Grid     { return p.grid }
func (p *trashPage) Filter() *pageconfig.Filter { return nil }
func (p *trashPage) Form() *pageconfig.Form     { return nil }
func (p *trashPage) Query() *pageconfig.Query   { return p.query }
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
	p.grid.WithTrashed()
	check(true, false)
	p.grid.WithRestore(pageconfig.Roles("staff"))
	check(true, false)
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

type trashDriver struct{ *mysql.Driver }

func (d *trashDriver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &trashDriver{&mysql.Driver{Core: core}}, nil
}
func (d *trashDriver) TableFields(context.Context, string, ...string) (map[string]*gdb.TableField, error) {
	return map[string]*gdb.TableField{"id": {Name: "id", Type: "int", Key: "PRI"}, "deleted_at": {Name: "deleted_at", Type: "datetime", Index: 1}}, nil
}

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
		if v, ok := data["deleted_at"]; !ok || v != nil || !strings.Contains(s, "tenant_id") || !strings.Contains(s, "deleted_at is not null") || !strings.Contains(s, "id=") {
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
	p.query = pageconfig.NewQuery(dao).Alias("i").LeftJoin("owners o", "o.id=i.owner_id").Select("i.id")
	dao.hooks.Select = func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		s := strings.ToLower(strings.ReplaceAll(in.Sql, "`", ""))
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
	if _, err := engine.RestoreRecord(ctx, p, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.RestoreRecord(ctx, p, 7); err == nil {
		t.Fatal("stale restore succeeded")
	}
}
