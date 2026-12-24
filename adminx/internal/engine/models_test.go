package engine

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type modelTestDAO struct {
	db         gdb.DB
	table      string
	selectHook gdb.HookFuncSelect
}

func (d modelTestDAO) DB() gdb.DB    { return d.db }
func (d modelTestDAO) Table() string { return d.table }
func (d modelTestDAO) Ctx(ctx context.Context) *gdb.Model {
	return d.db.Model(d.table).Safe().Ctx(ctx).Hook(gdb.HookHandler{Select: d.selectHook})
}

type modelTestPage struct {
	testPage
	query     *pageconfig.Query
	relations *pageconfig.Relations
	scopes    []pageconfig.ModelScope
}

func (p *modelTestPage) Query() *pageconfig.Query         { return p.query }
func (p *modelTestPage) Relations() *pageconfig.Relations { return p.relations }
func (p *modelTestPage) Scope(ctx context.Context, scope pageconfig.ModelScope, model *gdb.Model) (*gdb.Model, error) {
	p.scopes = append(p.scopes, scope)
	return model.Where("status", 1), nil
}
func modelTestDatabase(t *testing.T) gdb.DB {
	// Register the test driver through the existing regression fixture.
	_ = runtimeTestModel(t, nil)
	db, err := gdb.New(gdb.ConfigNode{Type: "adminx_regression", Name: "model_regression"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	return db
}

func TestReadSourceOverrideDoesNotChangeWriteModel(t *testing.T) {
	db := modelTestDatabase(t)
	p := &modelTestPage{testPage: testPage{BasePage: pageconfig.NewBasePage("test").WithDao(modelTestDAO{db: db, table: "write_table"})}, query: pageconfig.NewQuery(modelTestDAO{db: db, table: "read_table"}).Table("archive")}
	ctx := context.Background()
	read, err := queryModel(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	write, err := pageModel(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for _, model := range []*gdb.Model{read, write} {
		_, err := model.Hook(gdb.HookHandler{Select: func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			tables = append(tables, strings.Trim(in.Table, "`"))
			if !strings.Contains(in.Sql, "status") {
				t.Fatalf("scope missing: %s", in.Sql)
			}
			return nil, nil
		}}).All()
		if err != nil {
			t.Fatal(err)
		}
	}
	if tables[0] != "archive" || tables[1] != "write_table" || p.scopes[0].Operation != pageconfig.ModelRead || p.scopes[1].Operation != pageconfig.ModelWrite {
		t.Fatalf("sources/scopes = %#v, %#v", tables, p.scopes)
	}
}

type tableScopedTestPage struct{ testPage }

func (p *tableScopedTestPage) Scope(_ context.Context, scope pageconfig.ModelScope, model *gdb.Model) (*gdb.Model, error) {
	if scope.Table == "write_table" {
		return model.Where("status", 1), nil
	}
	return model, nil
}

func TestWriteScopeUsesDAOTableInsteadOfPageMetadata(t *testing.T) {
	db := modelTestDatabase(t)
	p := &tableScopedTestPage{testPage{BasePage: pageconfig.NewBasePage("test").
		WithDao(modelTestDAO{db: db, table: "write_table"}).WithTable("display_table")}}
	for _, build := range []struct {
		name string
		fn   func(context.Context, pageconfig.Page) (*gdb.Model, error)
	}{{"read", queryModel}, {"write", pageModel}} {
		t.Run(build.name, func(t *testing.T) {
			model, err := build.fn(context.Background(), p)
			if err != nil {
				t.Fatal(err)
			}
			_, err = model.Hook(gdb.HookHandler{Select: func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
				if strings.Trim(in.Table, "`") != "write_table" || !strings.Contains(in.Sql, "`status`") || len(in.Args) != 1 || in.Args[0] != 1 {
					t.Fatalf("DAO table scope missing: %s, args=%v", in.Sql, in.Args)
				}
				return nil, nil
			}}).All()
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestWriteScopeFallsBackToPageTableForDAOWithoutTable(t *testing.T) {
	model := runtimeTestModel(t, nil)
	p := &modelTestPage{testPage: testPage{BasePage: pageconfig.NewBasePage("test").
		WithDao(runtimeTestDAO{model}).WithTable("fixture")}}
	if _, err := pageModel(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if len(p.scopes) != 1 || p.scopes[0].Table != "fixture" || p.scopes[0].Operation != pageconfig.ModelWrite {
		t.Fatalf("fallback scope = %#v", p.scopes)
	}
}

func TestReadScopeAndJoinUseSameMainTable(t *testing.T) {
	var statement string
	readModel := runtimeTestModel(t, func(_ context.Context, input *gdb.HookSelectInput) (gdb.Result, error) {
		statement = strings.ReplaceAll(input.Sql, "`", "")
		return nil, nil
	})
	page := &modelTestPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test").
			WithDao(modelTestDAO{table: "write_table"}).WithTable("fixture")},
		query: pageconfig.NewQuery(runtimeTestDAO{readModel}).LeftJoin("categories", "categories.id = fixture.id"),
	}
	model, err := queryModel(context.Background(), page)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.scopes) != 1 || page.scopes[0] != (pageconfig.ModelScope{Table: "fixture", Operation: pageconfig.ModelRead}) {
		t.Fatalf("read scope = %#v", page.scopes)
	}
	if _, err := query.ApplySelect(model, page).All(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(statement, "SELECT fixture.* FROM") {
		t.Fatalf("query must qualify the same table as the read scope: %s", statement)
	}
}

func TestBelongsToBatchesLookupAndFlattensDisplayFields(t *testing.T) {
	db := modelTestDatabase(t)
	calls := 0
	dao := modelTestDAO{db: db, table: "category", selectHook: func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		calls++
		if len(in.Args) != 3 {
			t.Fatalf("expected scope plus two distinct IDs, args = %#v", in.Args)
		}
		return gdb.Result{{"id": gvar.New(1), "name": gvar.New("one")}, {"id": gvar.New(2), "name": gvar.New("two")}}, nil
	}}
	p := &modelTestPage{relations: pageconfig.NewRelations()}
	p.relations.BelongsTo("category", dao).Display("name")
	records := gdb.Result{{"category_id": gvar.New(1)}, {"category_id": gvar.New(1)}, {"category_id": gvar.New(2)}}
	rows := []map[string]any{{}, {}, {}}
	if err := loadBelongsTo(context.Background(), p, records, rows); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || rows[0]["category.name"] != "one" || rows[2]["category"] != "two" {
		t.Fatalf("batched relations = %#v, calls = %d", rows, calls)
	}
	if err := loadBelongsTo(context.Background(), p, gdb.Result{{}}, []map[string]any{{}}); err == nil {
		t.Fatal("missing local key must not be silently ignored")
	}
}

func TestStreamCSVUsesBoundedCursorBatches(t *testing.T) {
	calls := 0
	model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		calls++
		if !strings.Contains(in.Sql, "LIMIT 2") {
			t.Fatalf("unbounded batch: %s", in.Sql)
		}
		start := 5
		if len(in.Args) > 0 {
			start = in.Args[0].(int) - 1
		}
		var records gdb.Result
		for id := start; id > 0 && len(records) < 2; id-- {
			records = append(records, gdb.Record{"id": gvar.New(id), "name": gvar.New("row")})
		}
		return records, nil
	})
	p := &testPage{BasePage: pageconfig.NewBasePage("test").WithDao(runtimeTestDAO{model})}
	model = applySort(model, p, &ListInput{})
	var output bytes.Buffer
	columns := []*pageconfig.ExportColumn{{Field: pageconfig.NewField("id", "ID")}, {Field: pageconfig.NewField("name", "Name")}}
	if err := writeStreamCSV(context.Background(), &output, p, &ListInput{}, columns, model, 2, 5); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&output).ReadAll()
	if err != nil || len(rows) != 6 || rows[1][0] != "5" || rows[5][0] != "1" || calls != 3 {
		t.Fatalf("CSV rows=%#v calls=%d err=%v", rows, calls, err)
	}
}

type nonSortablePage struct{ testPage }

func (p *nonSortablePage) Grid() *pageconfig.Grid {
	grid := pageconfig.NewGrid()
	grid.Column("id", "ID")
	return grid
}

// TestStreamCursorFollowsEffectiveSortWhenDefaultIsNotAllowed 页面声明的排序字段不可排序时，
// 模型上可能残留 DAO 默认排序与页面追加排序（同一列出现多个排序项）。
// SQL 中第一项优先，游标方向必须与之一致，否则导出会漏行或重复。
func TestStreamCursorFollowsEffectiveSortWhenDefaultIsNotAllowed(t *testing.T) {
	model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		start := 5
		if len(in.Args) > 0 {
			// 第一项 id DESC 决定顺序，游标必须向下翻页。
			if !strings.Contains(in.Sql, " < ") {
				t.Fatalf("cursor direction disagrees with effective descending sort: %s", in.Sql)
			}
			start = in.Args[0].(int) - 1
		}
		var records gdb.Result
		for id := start; id >= 1 && len(records) < 2; id-- {
			records = append(records, gdb.Record{"id": gvar.New(id)})
		}
		return records, nil
	})
	p := &nonSortablePage{testPage{BasePage: pageconfig.NewBasePage("test").WithDao(runtimeTestDAO{model})}}
	model = applySort(model, p, &ListInput{}).OrderAsc("id").OrderDesc("id")
	var output bytes.Buffer
	if err := writeStreamCSV(context.Background(), &output, p, &ListInput{}, []*pageconfig.ExportColumn{{Field: pageconfig.NewField("id", "ID")}}, model, 2, 5); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&output).ReadAll()
	if err != nil || len(rows) != 6 || rows[1][0] != "5" || rows[5][0] != "1" {
		t.Fatalf("descending export = %#v, %v", rows, err)
	}
}

func TestStreamExportPreservesPreexistingSortWithoutLosingRows(t *testing.T) {
	for _, source := range []string{"dao", "filter"} {
		t.Run(source, func(t *testing.T) {
			calls := 0
			model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
				calls++
				if len(in.Args) != 0 || !strings.Contains(in.Sql, "ORDER BY `name` ASC,`id` DESC,`id` ASC") {
					t.Fatalf("existing sort must use offset batches: %s, args=%v", in.Sql, in.Args)
				}
				if strings.HasSuffix(in.Sql, "LIMIT 2,2") {
					return gdb.Result{{"id": gvar.New(2)}}, nil
				}
				if !strings.HasSuffix(in.Sql, "LIMIT 0,2") {
					t.Fatalf("unexpected batch: %s", in.Sql)
				}
				return gdb.Result{{"id": gvar.New(3)}, {"id": gvar.New(1)}}, nil
			})
			if source == "dao" {
				model = model.OrderAsc("name")
			}
			p := &testPage{BasePage: pageconfig.NewBasePage("test").WithDao(runtimeTestDAO{model})}
			ctx := context.Background()
			model, err := queryModel(ctx, p)
			if err != nil {
				t.Fatal(err)
			}
			req := &ListInput{Filters: map[string]any{"keyword": "needle"}}
			if source == "filter" {
				filter := pageconfig.NewFilter()
				filter.Custom("keyword").Apply(func(_ context.Context, m *gdb.Model, _ any) (*gdb.Model, error) {
					return m.OrderAsc("name"), nil
				})
				model, err = applyFilters(ctx, model, p, filter, req)
				if err != nil {
					t.Fatal(err)
				}
			}
			model = applySort(model, p, req).OrderAsc("id")
			var output bytes.Buffer
			if err := writeStreamCSV(ctx, &output, p, req, []*pageconfig.ExportColumn{{Field: pageconfig.NewField("id", "ID")}}, model, 2, 3); err != nil {
				t.Fatal(err)
			}
			rows, err := csv.NewReader(&output).ReadAll()
			if err != nil || len(rows) != 4 || rows[1][0] != "3" || rows[2][0] != "1" || rows[3][0] != "2" || calls != 2 {
				t.Fatalf("export rows=%v, calls=%d, err=%v", rows, calls, err)
			}
		})
	}
}

func TestStreamCursorUsesActualModelShapeAndDirection(t *testing.T) {
	for _, test := range []struct {
		name      string
		build     func(*gdb.Model) *gdb.Model
		idColumn  string
		direction string
	}{
		{"ascending", func(m *gdb.Model) *gdb.Model { return m.OrderAsc("id").OrderDesc("id") }, "id", "asc"},
		{"descending", func(m *gdb.Model) *gdb.Model { return m.OrderDesc("id").OrderAsc("id") }, "id", "desc"},
		{"alias", func(m *gdb.Model) *gdb.Model { return m.As("f").OrderDesc("f.id") }, "f.id", "desc"},
		{"mapped sort", func(m *gdb.Model) *gdb.Model { return m.OrderAsc("name").OrderAsc("id") }, "id", ""},
		{"projection", func(m *gdb.Model) *gdb.Model { return m.Fields("id").OrderAsc("id") }, "id", ""},
		{"join", func(m *gdb.Model) *gdb.Model {
			return m.LeftJoin("child", "child.id = fixture.id").OrderAsc("fixture.id")
		}, "fixture.id", ""},
		{"group", func(m *gdb.Model) *gdb.Model { return m.Where("status", 1).Group("id").OrderAsc("id") }, "id", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := runtimeTestModel(t, nil)
			direction, err := streamCursorDirection(context.Background(), test.build(model), test.idColumn)
			if err != nil || direction != test.direction {
				t.Fatalf("direction=%q, want=%q, err=%v", direction, test.direction, err)
			}
		})
	}
}

// Using runs only on the read model, before the page's data scope.
func TestQueryUsingPreservesReadScopeAndWriteModel(t *testing.T) {
	db := modelTestDatabase(t)
	dao := modelTestDAO{db: db, table: "fixture"}
	type requestKey struct{}
	ctx := context.WithValue(context.Background(), requestKey{}, "request")
	calls := 0
	p := &modelTestPage{testPage: testPage{BasePage: pageconfig.NewBasePage("test").WithDao(dao)}}
	p.query = pageconfig.NewQuery(dao).Alias("t").Using(func(ctx context.Context, m *gdb.Model) (*gdb.Model, error) {
		calls++
		if ctx.Value(requestKey{}) != "request" || len(p.scopes) != 0 {
			t.Fatal("Using must receive request context and run before Scope")
		}
		return m.Where("t.name", "custom"), nil
	})
	read, err := queryModel(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	write, err := pageModel(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		model *gdb.Model
		read  bool
	}{{read, true}, {write, false}} {
		_, err := tc.model.Hook(gdb.HookHandler{Select: func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			if !strings.Contains(in.Sql, "status") || strings.Contains(in.Sql, "name") != tc.read {
				t.Fatalf("unexpected query: %s", in.Sql)
			}
			return nil, nil
		}}).All()
		if err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 || len(p.scopes) != 2 || p.scopes[0].Operation != pageconfig.ModelRead || p.scopes[1].Operation != pageconfig.ModelWrite {
		t.Fatalf("calls=%d scopes=%#v", calls, p.scopes)
	}

	failure := errors.New("custom query failed")
	p.query.Using(func(context.Context, *gdb.Model) (*gdb.Model, error) { return nil, failure })
	if _, err := queryModel(ctx, p); !errors.Is(err, failure) {
		t.Fatalf("callback error = %v", err)
	}
	p.query.Using(func(context.Context, *gdb.Model) (*gdb.Model, error) { return nil, nil })
	if _, err := queryModel(ctx, p); err == nil {
		t.Fatal("nil query model accepted")
	}
}
