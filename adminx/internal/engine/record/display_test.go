package record

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type displayTestPage struct {
	pageconfig.BasePage
	grid   *pageconfig.Grid
	form   *pageconfig.Form
	detail *pageconfig.Detail
}

func (p *displayTestPage) Grid() *pageconfig.Grid     { return p.grid }
func (p *displayTestPage) Filter() *pageconfig.Filter { return nil }
func (p *displayTestPage) Form() *pageconfig.Form     { return p.form }
func (p *displayTestPage) Detail() *pageconfig.Detail { return p.detail }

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
		return row.String("firstName") + " " + row.String("lastName")
	})
	page := &displayTestPage{grid: grid}
	rows := []map[string]any{{
		"title":     "标题A",
		"firstName": "Ada",
		"lastName":  "Lovelace",
	}}

	if err := applyGridResolvers(context.Background(), page, rows); err != nil {
		t.Fatalf("applyGridResolvers() error = %v", err)
	}
	if rows[0]["title"] != "<span style='color:blue'>标题A</span>" {
		t.Fatalf("title = %v", rows[0]["title"])
	}
	if rows[0]["fullName"] != "Ada Lovelace" {
		t.Fatalf("fullName = %v", rows[0]["fullName"])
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

func TestListProjectionKeepsDeclaredColumnsAndConcurrencyTokens(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("name")
	grid.Column("internal_status").Hide()
	grid.Column("summary").Resolve(func(_ context.Context, row pageconfig.Row) (any, error) {
		row.Set("resolverPrivate", "not a declared column")
		return row.String("formOnly") + ":" + row.String("detailOnly"), nil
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
	want := map[string]any{"id": 7, "name": "visible", "summary": "form:detail", "internalStatus": 1, "updatedAt": "client-token"}
	if !reflect.DeepEqual(rows[0], want) {
		t.Fatalf("list response = %#v, want %#v", rows[0], want)
	}
	hydrated := NormalizeRecord(page, row)
	if hydrated["formOnly"] != "form" || hydrated["detailOnly"] != "detail" {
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
	if _, found := list[0]["exportOnly"]; found {
		t.Fatal("export-only field leaked into list")
	}
	exported, err := NormalizeBatch(context.Background(), page, gdb.Result{row}, ExportFields(page))
	if err != nil || exported[0]["exportOnly"] != "private export column" {
		t.Fatalf("export fields = %#v, %v", exported, err)
	}
}
