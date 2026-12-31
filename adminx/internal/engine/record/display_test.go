package record

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type displayTestPage struct {
	pageconfig.BasePage
	grid    *pageconfig.Grid
	form    *pageconfig.Form
	detail  *pageconfig.Detail
	actions *pageconfig.Actions
}

func (p *displayTestPage) Grid() *pageconfig.Grid       { return p.grid }
func (p *displayTestPage) Filter() *pageconfig.Filter   { return nil }
func (p *displayTestPage) Form() *pageconfig.Form       { return p.form }
func (p *displayTestPage) Detail() *pageconfig.Detail   { return p.detail }
func (p *displayTestPage) Actions() *pageconfig.Actions { return p.actions }

type exportFieldsTestPage struct {
	pageconfig.BasePage
}

func (p *exportFieldsTestPage) Grid() *pageconfig.Grid     { return nil }
func (p *exportFieldsTestPage) Filter() *pageconfig.Filter { return nil }
func (p *exportFieldsTestPage) Form() *pageconfig.Form     { return nil }

func (p *exportFieldsTestPage) Export() *pageconfig.Export {
	export := pageconfig.NewExport()
	export.Column("export_only", "export only")
	return export
}

func TestGridDisplayResolvesCurrentValueAndRow(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("title", "标题").Display(func(value any, row pageconfig.Row) string {
		return "<span style='color:blue'>" + fmt.Sprint(value) + "</span>"
	})
	grid.Column("full_name", "姓名").Display(func(value any, row pageconfig.Row) string {
		return row.String("first_name") + " " + row.String("last_name")
	})
	page := &displayTestPage{grid: grid}
	rows := []map[string]any{{
		"title":     "标题A",
		"first_name": "Ada",
		"last_name":  "Lovelace",
	}}

	if err := applyGridResolvers(context.Background(), page, rows); err != nil {
		t.Fatalf("applyGridResolvers() error = %v", err)
	}
	if rows[0]["title"] != "<span style='color:blue'>标题A</span>" {
		t.Fatalf("title = %v", rows[0]["title"])
	}
	if rows[0]["full_name"] != "Ada Lovelace" {
		t.Fatalf("full_name = %v", rows[0]["full_name"])
	}
}

func TestGridDisplayValueCanResolveArrayValue(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("pictures", "图片").DisplayValue(func(value any, row pageconfig.Row) any {
		var list []string
		_ = json.Unmarshal([]byte(row.String("pictures")), &list)
		return list
	}).Image("http://xxx.com", 100, 100)
	page := &displayTestPage{grid: grid}
	rows := []map[string]any{{
		"pictures": `["a.jpg","b.jpg"]`,
	}}

	if err := applyGridResolvers(context.Background(), page, rows); err != nil {
		t.Fatalf("applyGridResolvers() error = %v", err)
	}
	pictures, ok := rows[0]["pictures"].([]string)
	if !ok || len(pictures) != 2 || pictures[0] != "a.jpg" || pictures[1] != "b.jpg" {
		t.Fatalf("pictures = %#v, want []string", rows[0]["pictures"])
	}
}

func TestListProjectionKeepsRowActionConditionDependencies(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("name")
	grid.Column("status_label").From("status").DisplayValue(func(value any, _ pageconfig.Row) any {
		if fmt.Sprint(value) == "1" {
			return "启用"
		}
		return "停用"
	})
	actions := pageconfig.NewActions()
	actions.Row("publish", "发布").VisibleWhen("status", "eq", 1)
	page := &displayTestPage{grid: grid, actions: actions}

	rows, err := NormalizeRecords(context.Background(), page, []gdb.Record{{
		"name": gvar.New("文章"), "status": gvar.New(1),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if rows[0]["status_label"] != "启用" || rows[0]["status"] != 1 {
		t.Fatalf("列表行模型未保留操作条件字段: %#v", rows[0])
	}

	if _, err := NormalizeRecords(context.Background(), page, []gdb.Record{{
		"name": gvar.New("文章"),
	}}); err == nil {
		t.Fatal("行操作条件字段未加载时应返回配置错误")
	}
}

func TestListProjectionKeepsDeclaredColumnsAndConcurrencyTokens(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("name")
	grid.Column("internal_status").Hide()
	grid.Column("summary").Resolve(func(_ context.Context, row pageconfig.Row) (any, error) {
		row.Set("resolver_private", "not a declared column")
		return row.String("form_only") + ":" + row.String("detail_only"), nil
	})
	form := pageconfig.NewForm()
	form.Password("secret")
	form.Text("form_only")
	form.Hidden("updated_at").OptimisticLock()
	detail := pageconfig.NewDetail()
	detail.Field("detail_only")
	page := &displayTestPage{grid: grid, form: form, detail: detail}
	row := gdb.Record{
		"id": gvar.New(7), "name": gvar.New("visible"), "secret": gvar.New("private"),
		"form_only": gvar.New("form"), "detail_only": gvar.New("detail"),
		"internal_status": gvar.New(1), "updated_at": gvar.New("client-token"),
	}
	rows, err := NormalizeRecords(context.Background(), page, []gdb.Record{row})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"id": 7, "name": "visible", "summary": "form:detail", "internal_status": 1, "updated_at": "client-token"}
	if !reflect.DeepEqual(rows[0], want) {
		t.Fatalf("list response = %#v, want %#v", rows[0], want)
	}
	hydrated := NormalizeRecord(page, row)
	if hydrated["form_only"] != "form" || hydrated["detail_only"] != "detail" {
		t.Fatalf("detail hydration changed: %#v", hydrated)
	}
}

func TestListProjectionPreservesIDMappingsAndResolvers(t *testing.T) {
	for _, scenario := range []struct {
		name      string
		configure func(*pageconfig.Grid)
		want      any
	}{
		{"fallback", func(g *pageconfig.Grid) { g.Column("name") }, 7},
		{"from", func(g *pageconfig.Grid) { g.Column("id").From("source_id") }, 42},
		{"display", func(g *pageconfig.Grid) {
			g.Column("id").Display(func(value any, _ pageconfig.Row) string { return "ID-" + fmt.Sprint(value) })
		}, "ID-7"},
		{"resolve", func(g *pageconfig.Grid) {
			g.Column("id").Resolve(func(context.Context, pageconfig.Row) (any, error) { return "custom-id", nil })
		}, "custom-id"},
		{"explicit nil", func(g *pageconfig.Grid) {
			g.Column("id").Resolve(func(context.Context, pageconfig.Row) (any, error) { return nil, nil })
		}, nil},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			grid := pageconfig.NewGrid()
			scenario.configure(grid)
			page := &displayTestPage{grid: grid}
			rows, err := NormalizeRecords(context.Background(), page, []gdb.Record{{
				"id": gvar.New(7), "source_id": gvar.New(42), "name": gvar.New("row"),
			}})
			if err != nil {
				t.Fatal(err)
			}
			value, exists := rows[0]["id"]
			if !exists || !reflect.DeepEqual(value, scenario.want) {
				t.Fatalf("id = %#v (present=%v), want %#v", value, exists, scenario.want)
			}
		})
	}
}

func TestExportOnlyFieldsDoNotAppearInList(t *testing.T) {
	page := &exportFieldsTestPage{BasePage: pageconfig.NewBasePage("test")}
	row := gdb.Record{"name": gvar.New("visible"), "export_only": gvar.New("private export column")}
	list, err := NormalizeRecords(context.Background(), page, gdb.Result{row})
	if err != nil {
		t.Fatal(err)
	}
	if _, found := list[0]["export_only"]; found {
		t.Fatal("export-only field leaked into list")
	}
	exported, err := NormalizeBatch(context.Background(), page, gdb.Result{row}, ExportFields(page))
	if err != nil || exported[0]["export_only"] != "private export column" {
		t.Fatalf("export fields = %#v, %v", exported, err)
	}
}

// A second grid name for a restricted source must not expose or edit that source.
func TestGridSourceAliasesRespectViewAndEditAccess(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("cost_price").ViewAccess(pageconfig.Permission("cost:view"))
	alias := grid.Column("purchase_price").From("cost_price").EditableMoney()
	grid.Column("name")
	form := pageconfig.NewForm()
	form.Number("cost_price")
	page := &displayTestPage{BasePage: pageconfig.NewBasePage("test"), grid: grid, form: form}
	ctx := context.Background()
	rows, err := NormalizeRecords(ctx, page, []gdb.Record{{
		"id": gvar.New(7), "cost_price": gvar.New(99), "name": gvar.New("visible"),
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"id": 7, "name": "visible"}
	if !reflect.DeepEqual(rows[0], want) {
		t.Fatalf("list response = %#v, want %#v", rows[0], want)
	}
	if access.GridColumnAllowed(ctx, access.GridPermissionFields(grid), alias, true) {
		t.Fatal("alias bypassed grid edit permission")
	}
	detail := pageconfig.NewDetailFromGridAndForm(grid, form)
	for _, field := range detail.Fields {
		if field.Name == "purchase_price" && access.CanView(ctx, field.Field) {
			t.Fatal("generated detail exposed restricted alias")
		}
	}

	grid = pageconfig.NewGrid()
	grid.Column("cost_price").EditAccess(pageconfig.Permission("cost:edit"))
	alias = grid.Column("purchase_price").From("cost_price").EditableMoney()
	restricted := access.GridPermissionFields(grid)
	if !access.GridColumnAllowed(ctx, restricted, alias, false) || access.GridColumnAllowed(ctx, restricted, alias, true) {
		t.Fatal("edit restriction must not hide the alias but must deny writes")
	}
}
