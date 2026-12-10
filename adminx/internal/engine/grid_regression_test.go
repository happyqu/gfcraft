package engine

import (
	"context"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type gridRegressionPage struct {
	testPage
	grid   *pageconfig.Grid
	export *pageconfig.Export
}

func (p *gridRegressionPage) Grid() *pageconfig.Grid     { return p.grid }
func (p *gridRegressionPage) Export() *pageconfig.Export { return p.export }

func TestGridExportWhitelistAndFrom(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("id")
	grid.Column("secret").ExportableColumn(false)
	grid.Column("owner").From("owner_name").Resolve(func(_ context.Context, row pageconfig.Row) (any, error) {
		// Resolvers must still see non-exported dependencies before projection.
		return row["owner"].(string) + row["secret"].(string), nil
	})
	grid.Column("hidden").Hide()
	model := runtimeTestModel(t, func(_ context.Context, _ *gdb.HookSelectInput) (gdb.Result, error) {
		return gdb.Result{gdb.Record{"id": gvar.New(1), "secret": gvar.New("!"), "owner_name": gvar.New("Alice"), "name": gvar.New("form only"), "hidden": gvar.New("hidden")}}, nil
	})
	p := &gridRegressionPage{testPage: testPage{BasePage: pageconfig.NewBasePage("test").WithDao(runtimeTestDAO{model})}, grid: grid}
	row := normalizeRecord(p, gdb.Record{"owner_name": gvar.New("Alice")})
	if row["owner"] != "Alice" {
		t.Fatalf("list From mapping = %#v", row)
	}
	for _, req := range []*ListInput{{}, {Columns: []string{"owner", "secret"}}} {
		for _, column := range streamExportColumns(p, nil, req) {
			if column.Name == "secret" {
				t.Fatal("stream export included a forbidden column")
			}
		}
	}
	for _, req := range []*ListInput{{}, {Columns: []string{"owner", "secret"}}} {
		res, err := ExportData(context.Background(), p, req)
		if err != nil {
			t.Fatal(err)
		}
		row := res.List[0]
		if row["owner"] != "Alice!" {
			t.Fatalf("source/resolver = %#v", row)
		}
		for _, name := range []string{"secret", "name", "hidden"} {
			if _, ok := row[name]; ok {
				t.Fatalf("unexpected export field %s: %#v", name, row)
			}
		}
		if len(req.Columns) > 0 && len(row) != 1 {
			t.Fatalf("selected export = %#v", row)
		}
	}
	if grid.Columns[2].Column != "" {
		t.Fatal("From must not change the writable column")
	}
	p.export = pageconfig.NewExport()
	p.export.Column("owner")
	p.export.Column("secret")
	p.export.Column("name")
	columns := streamExportColumns(p, p.export, &ListInput{Columns: []string{"secret"}})
	names := []string{}
	for _, column := range columns {
		names = append(names, column.Name)
	}
	if !reflect.DeepEqual(names, []string{"owner", "name"}) {
		t.Fatalf("explicit columns = %#v", names)
	}
	res, err := ExportData(context.Background(), p, &ListInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.List[0]) != 2 || res.List[0]["name"] != "form only" {
		t.Fatalf("explicit export = %#v", res.List)
	}
}
