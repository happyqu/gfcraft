package engine

import (
	"context"
	"errors"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	schemaadmin "github.com/happyqu/gfcraft/adminx/internal/schema"
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type filterRuntimePage struct {
	testPage
	grid   *pageconfig.Grid
	filter *pageconfig.Filter
}

func (p *filterRuntimePage) Grid() *pageconfig.Grid { return p.grid }
func (p *filterRuntimePage) Filter() *pageconfig.Filter {
	if p.filter != nil {
		return p.filter
	}
	return p.testPage.Filter()
}

func TestFilterPredicatesBuildBoundSQL(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*pageconfig.Filter)
		input     map[string]any
		fragments []string
		args      []any
		invalid   bool
	}{
		{"not equal zero", func(f *pageconfig.Filter) { f.Number("status").NotEqual() }, map[string]any{"status": 0}, []string{"!="}, []any{0}, false},
		{"greater", func(f *pageconfig.Filter) { f.Number("price").Gt() }, map[string]any{"price": 12}, []string{">"}, []any{12}, false},
		{"greater equal", func(f *pageconfig.Filter) { f.Number("price").Gte() }, map[string]any{"price": 0}, []string{">="}, []any{0}, false},
		{"less", func(f *pageconfig.Filter) { f.Number("price").Lt() }, map[string]any{"price": 12}, []string{"<"}, []any{12}, false},
		{"less equal", func(f *pageconfig.Filter) { f.Number("price").Lte() }, map[string]any{"price": 12}, []string{"<="}, []any{12}, false},
		{"suffix", func(f *pageconfig.Filter) { f.Text("name").EndsWith() }, map[string]any{"name": "tail"}, []string{"LIKE"}, []any{"%tail"}, false},
		{"not in", func(f *pageconfig.Filter) { f.Select("status").NotIn() }, map[string]any{"status": []int{0, 2}}, []string{"NOT IN"}, []any{0, 2}, false},
		{"cascader single", func(f *pageconfig.Filter) { f.Cascader("category_id") }, map[string]any{"category_id": 0}, []string{"="}, []any{0}, false},
		{"cascader multiple", func(f *pageconfig.Filter) { f.Cascader("category_id").Multiple() }, map[string]any{"category_id": []int{0, 2}}, []string{"IN"}, []any{0, 2}, false},
		{"cascader back to single", func(f *pageconfig.Filter) { f.Cascader("category_id").Multiple().Multiple(false) }, map[string]any{"category_id": 2}, []string{"="}, []any{2}, false},
		{"cascader rejects paths", func(f *pageconfig.Filter) { f.Cascader("category_id").Multiple() }, map[string]any{"category_id": []any{[]int{1, 2}}}, nil, nil, true},
		{"numeric range", func(f *pageconfig.Filter) { f.Number("price").Between() }, map[string]any{"price_start": 0, "price_end": 12}, []string{">=", "<="}, []any{0, 12}, false},
		{"upper bound", func(f *pageconfig.Filter) { f.Number("price").Between().RangeParams("min", "max") }, map[string]any{"max": 0}, []string{"<="}, []any{0}, false},
		{"lower bound", func(f *pageconfig.Filter) { f.Number("price").Between() }, map[string]any{"price": []any{0, nil}}, []string{">="}, []any{0}, false},
		{"date equality", func(f *pageconfig.Filter) { f.Date("created_at") }, map[string]any{"created_at": "2026-11-03"}, []string{">=", "<"}, []any{"2026-11-03", "2026-11-04"}, false},
		{"date exclusion", func(f *pageconfig.Filter) { f.Date("created_at").NotEqual() }, map[string]any{"created_at": "2026-11-03"}, []string{"OR", "<", ">="}, []any{"2026-11-03", "2026-11-04"}, false},
		{"inclusive date range", func(f *pageconfig.Filter) { f.DateRange("created_at") }, map[string]any{"created_at_start": "2026-10-31", "created_at_end": "2026-11-03"}, []string{">=", "<"}, []any{"2026-10-31", "2026-11-04"}, false},
		{"datetime range", func(f *pageconfig.Filter) { f.DatetimeRange("created_at") }, map[string]any{"created_at_end": "2026-11-03 18:00:00"}, []string{"<="}, []any{"2026-11-03 18:00:00"}, false},
		{"time equality", func(f *pageconfig.Filter) { f.Time("open_at").Format("HH:mm") }, map[string]any{"open_at": "00:00:00"}, []string{"="}, []any{"00:00:00"}, false},
		{"time range", func(f *pageconfig.Filter) { f.TimeRange("open_at") }, map[string]any{"open_at_start": "08:30:00", "open_at_end": "18:00:00"}, []string{">=", "<="}, []any{"08:30:00", "18:00:00"}, false},
		{"time upper bound", func(f *pageconfig.Filter) { f.Time("open_at").Between().RangeParams("start", "end") }, map[string]any{"end": "09:00:00"}, []string{"<="}, []any{"09:00:00"}, false},
		{"invalid time", func(f *pageconfig.Filter) { f.Time("open_at") }, map[string]any{"open_at": "24:00:00"}, nil, nil, true},
		{"reverse time range", func(f *pageconfig.Filter) { f.TimeRange("open_at") }, map[string]any{"open_at_start": "22:00:00", "open_at_end": "02:00:00"}, nil, nil, true},
		{"invalid calendar day", func(f *pageconfig.Filter) { f.Date("created_at") }, map[string]any{"created_at": "2026-02-30"}, nil, nil, true},
		{"reverse numeric range", func(f *pageconfig.Filter) { f.Number("price").Between() }, map[string]any{"price_start": 10, "price_end": 0}, nil, nil, true},
		{"reverse date range", func(f *pageconfig.Filter) { f.DateRange("created_at") }, map[string]any{"created_at_start": "2026-11-04", "created_at_end": "2026-11-03"}, nil, nil, true},
		{"invalid number", func(f *pageconfig.Filter) { f.Number("price").Gte() }, map[string]any{"price": "NaN"}, nil, nil, true},
		{"invalid shape", func(f *pageconfig.Filter) { f.Text("name") }, map[string]any{"name": map[string]any{"sql": "forged"}}, nil, nil, true},
		{"invalid range shape", func(f *pageconfig.Filter) { f.Number("price").Between() }, map[string]any{"price": []int{1, 2, 3}}, nil, nil, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var sql string
			var args []any
			model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
				sql, args = in.Sql, in.Args
				return gdb.Result{}, nil
			})
			filter := pageconfig.NewFilter()
			test.configure(filter)
			filtered, err := applyFilters(context.Background(), model, &testPage{}, filter, &ListInput{Filters: test.input})
			if test.invalid {
				if err == nil {
					t.Fatal("invalid filter accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = filtered.All(); err != nil {
				t.Fatal(err)
			}
			for _, fragment := range test.fragments {
				if !strings.Contains(sql, fragment) {
					t.Fatalf("missing %s in %s", fragment, sql)
				}
			}
			if !reflect.DeepEqual(args, test.args) {
				t.Fatalf("args=%#v, want %#v (SQL=%s)", args, test.args, sql)
			}
		})
	}
}

func TestQuickSearchAndScopePreserveOuterConditions(t *testing.T) {
	var sql string
	var args []any
	model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		sql, args = in.Sql, in.Args
		return gdb.Result{}, nil
	})
	grid := pageconfig.NewGrid()
	grid.Search("name", "code")
	p := &filterRuntimePage{grid: grid}
	filter := pageconfig.NewFilter().Scope("pending", "待审核", func(ctx context.Context, m *gdb.Model) (*gdb.Model, error) { return m.Where("status", 0), nil })
	input := map[string]any{"_search": "needle' OR 1=1", "_scope": "pending", "unlisted": "ignored"}
	filtered, err := applyFilters(context.Background(), model.Where("tenant_id", 7), p, filter, &ListInput{Filters: input})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := filtered.All(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "AND (") || !strings.Contains(sql, " OR ") || strings.Contains(sql, "needle") || strings.Contains(sql, "unlisted") {
		t.Fatalf("ungrouped or unbound search: %s", sql)
	}
	if len(args) != 4 || args[0] != 7 || args[3] != 0 {
		t.Fatalf("lost scope conditions: %#v", args)
	}
	if _, err := applyFilters(context.Background(), model, p, filter, &ListInput{Filters: map[string]any{"_scope": "forged"}}); err == nil {
		t.Fatal("unknown scope accepted")
	}
	filter.Scope("broken", "broken", func(context.Context, *gdb.Model) (*gdb.Model, error) { return nil, nil })
	if _, err := applyFilters(context.Background(), model, p, filter, &ListInput{Filters: map[string]any{"_scope": "broken"}}); err == nil {
		t.Fatal("nil scope model accepted")
	}
	failure := errors.New("scope failed")
	filter.Scope("failure", "failure", func(context.Context, *gdb.Model) (*gdb.Model, error) { return nil, failure })
	if _, err := applyFilters(context.Background(), model, p, filter, &ListInput{Filters: map[string]any{"_scope": "failure"}}); !errors.Is(err, failure) {
		t.Fatalf("scope error=%v", err)
	}
	// Quick search also works when a page has no advanced filters.
	if m, err := applyFilters(context.Background(), model, p, nil, &ListInput{Filters: map[string]any{"_search": "plain"}}); err != nil {
		t.Fatal(err)
	} else if _, err := m.All(); err != nil {
		t.Fatal(err)
	}
}

func TestFilterSchemaControlsAndDefaults(t *testing.T) {
	f := pageconfig.NewFilter().Expand().Columns(2)
	f.Number("price").Between().RangeParams("min_price", "max_price").Default([]int{0, 10}).Placeholder("金额").Help("单位：分")
	f.Datetime("created_at").Between()
	f.Radio("status").Options(pageconfig.OptionItems(0, "禁用", 1, "启用")).Default(0)
	f.Checkbox("kind").Options(pageconfig.OptionItems(1, "A", 2, "B"))
	f.Scope("active", "启用", func(ctx context.Context, m *gdb.Model) (*gdb.Model, error) { return m.Where("status", 1), nil })
	schema := schemaadmin.BuildFilterSchema(f)
	if !schema.Expanded || schema.Columns != 2 || len(schema.Scopes) != 1 {
		t.Fatalf("filter metadata=%#v", schema)
	}
	want := []string{pageconfig.FilterFieldNumberRange, pageconfig.FormFieldDatetimeRange, pageconfig.FilterFieldRadio, pageconfig.FilterFieldCheckbox}
	for index, typ := range want {
		if schema.Fields[index].Type != typ {
			t.Fatalf("field %d type=%s", index, schema.Fields[index].Type)
		}
	}
	if schema.Fields[0].Placeholder != "金额" || schema.Fields[0].Help != "单位：分" || !reflect.DeepEqual(schema.Fields[0].Default, []int{0, 10}) || schema.Fields[2].Default != 0 {
		t.Fatalf("field configuration lost: %#v", schema.Fields)
	}
}

func TestListAndExportApplyIdenticalFilters(t *testing.T) {
	var queries [][]any
	model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		queries = append(queries, append([]any(nil), in.Args...))
		if strings.Contains(strings.ToUpper(in.Sql), "COUNT(") {
			return gdb.Result{{"count": gvar.New(1)}}, nil
		}
		return gdb.Result{}, nil
	})
	grid := pageconfig.NewGrid()
	grid.Column("id")
	grid.Column("name")
	grid.Search("name")
	filter := pageconfig.NewFilter().Scope("pending", "待审核", func(ctx context.Context, m *gdb.Model) (*gdb.Model, error) { return m.Where("status", 0), nil })
	filter.DateRange("created_at")
	p := &filterRuntimePage{testPage: testPage{BasePage: pageconfig.NewBasePage("test:filter").WithDao(runtimeTestDAO{model})}, grid: grid, filter: filter}
	req := &ListInput{Filters: map[string]any{"_search": "needle", "_scope": "pending", "created_at_end": "2026-11-03"}}
	if _, err := GetList(context.Background(), p, req); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportData(context.Background(), p, req); err != nil {
		t.Fatal(err)
	}
	if len(queries) < 3 {
		t.Fatalf("missing list/count/export SQL: %#v", queries)
	}
	for _, args := range queries {
		if !reflect.DeepEqual(args, []any{"%needle%", 0, "2026-11-04"}) {
			t.Fatalf("different list/export filters: %#v", queries)
		}
	}
}
