//go:build integration

package engine

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
)

type integrationDAO struct {
	db    gdb.DB
	table string
}

func (d integrationDAO) DB() gdb.DB    { return d.db }
func (d integrationDAO) Table() string { return d.table }
func (d integrationDAO) Ctx(ctx context.Context) *gdb.Model {
	return d.db.Model(d.table).Safe().Ctx(ctx)
}

type integrationPage struct {
	pageconfig.BasePage
	query     *pageconfig.Query
	relations *pageconfig.Relations
	export    *pageconfig.Export
	hooks     *pageconfig.Hooks
	scoped    bool
}

func (p *integrationPage) Query() *pageconfig.Query {
	if p.query != nil {
		return p.query
	}
	return nil
}
func (p *integrationPage) Relations() *pageconfig.Relations { return p.relations }
func (p *integrationPage) Export() *pageconfig.Export       { return p.export }
func (p *integrationPage) Hooks() *pageconfig.Hooks         { return p.hooks }
func (p *integrationPage) Grid() *pageconfig.Grid {
	grid := pageconfig.NewGrid()
	grid.Column("id", "ID").Sortable()
	grid.Column("name", "名称").Sortable()
	grid.Column("category.name", "分类")
	return grid
}
func (p *integrationPage) Filter() *pageconfig.Filter {
	filter := pageconfig.NewFilter()
	filter.Select("category_id").In()
	return filter
}
func (p *integrationPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Text("name", "名称").Required()
	form.Number("tenant_id", "租户").Disabled()
	form.Select("category_id", "分类").From("categories", "id", "name")
	form.HasOne("profile", "资料").Table("profiles").ForeignKey("parent_id").Fields(func(f *fields.EmbeddedFields) {
		f.Text("name", "名称").Required()
	})
	form.HasMany("items", "明细").Table("items").ForeignKey("parent_id").Fields(func(f *fields.EmbeddedFields) {
		f.Text("name", "名称").Required()
	})
	return form
}
func (p *integrationPage) Scope(ctx context.Context, scope pageconfig.ModelScope, model *gdb.Model) (*gdb.Model, error) {
	if !p.scoped {
		return model, nil
	}
	column := "tenant_id"
	if scope.Alias != "" {
		column = scope.Alias + ".tenant_id"
	}
	return model.Where(column, 1), nil
}

// 每个用例创建随机 adminx_test_ 数据库，结束时只删除自己创建的库，不使用 DSN 指定的库。
func integrationDatabases(t testing.TB) (gdb.DB, gdb.DB) {
	t.Helper()
	dsn := os.Getenv("ADMINX_MYSQL_TEST_DSN")
	if dsn == "" {
		t.Skip("set ADMINX_MYSQL_TEST_DSN to an isolated MySQL server")
	}
	config, err := mysqltest.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if config.Name != "" && !strings.HasPrefix(config.Name, "adminx_test_") {
		t.Fatal("test DSN database must start with adminx_test_")
	}
	if config.Protocol != "tcp" {
		t.Fatal("integration tests require a TCP MySQL DSN")
	}
	config.Name = ""
	admin, err := gdb.New(config)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = admin.Close(ctx) })
	if err := admin.PingMaster(); err != nil {
		t.Fatal(err)
	}
	create := func() gdb.DB {
		name := "adminx_test_" + strings.ToLower(grand.S(16))
		if _, err := admin.Exec(ctx, "CREATE DATABASE `"+name+"` CHARACTER SET utf8mb4"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP DATABASE `"+name+"`") })
		node := config
		node.Name = name
		if err := gdb.SetConfigGroup(name, gdb.ConfigGroup{node}); err != nil {
			t.Fatal(err)
		}
		db := g.DB(name)
		t.Cleanup(func() { _ = db.Close(ctx) })
		for _, table := range []string{"parents", "archive", "categories", "profiles", "items"} {
			_, err := db.Exec(ctx, "CREATE TABLE `"+table+"` (id INT PRIMARY KEY AUTO_INCREMENT, name VARCHAR(128) NOT NULL, tenant_id INT NOT NULL DEFAULT 1, category_id INT DEFAULT NULL, parent_id INT DEFAULT NULL) ENGINE=InnoDB")
			if err != nil {
				t.Fatal(err)
			}
		}
		return db
	}
	return create(), create()
}

func fixturePage(db gdb.DB) *integrationPage {
	return &integrationPage{BasePage: pageconfig.NewBasePage("test:parents").WithTitle("测试导出").WithDao(integrationDAO{db, "parents"}), scoped: true}
}

func mustExec(t testing.TB, db gdb.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(context.Background(), query, args...); err != nil {
		t.Fatal(err)
	}
}
func dbNameValue(t testing.TB, db gdb.DB, table string, id int) string {
	t.Helper()
	value, err := db.Model(table).WherePri(id).Value("name")
	if err != nil {
		t.Fatal(err)
	}
	return value.String()
}

func TestMySQLCRUDGroupsAndRollback(t *testing.T) {
	writeDB, otherDB := integrationDatabases(t)
	p := fixturePage(writeDB)
	ctx := context.Background()
	mustExec(t, otherDB, "INSERT INTO parents(id,name) VALUES(1,'other-database')")
	req := CreateInput{"name": "parent", "tenant_id": 2, "profile": map[string]any{"name": "profile", "tenant_id": 2}, "items": []any{map[string]any{"name": "item", "tenant_id": 2}}}
	result, err := Create(ctx, p, &req)
	if err != nil {
		t.Fatal(err)
	}
	id := result.ID
	if id != 1 || dbNameValue(t, writeDB, "parents", id) != "parent" || dbNameValue(t, otherDB, "parents", id) != "other-database" {
		t.Fatal("create used the wrong database")
	}
	profile, err := writeDB.Model("profiles").Where("parent_id", id).One()
	if err != nil || profile["tenant_id"].Int() != 1 {
		t.Fatalf("child whitelist failed: %#v, %v", profile, err)
	}
	UpdateInput := UpdateInput{"name": "updated"}
	if _, err := Update(ctx, p, &UpdateInput, id); err != nil {
		t.Fatal(err)
	}
	if dbNameValue(t, writeDB, "profiles", profile["id"].Int()) != "profile" {
		t.Fatal("omitted HasOne was deleted")
	}
	UpdateInput["profile"] = map[string]any{"id": profile["id"].Int(), "name": "profile"}
	if _, err := Update(ctx, p, &UpdateInput, id); err != nil {
		t.Fatalf("unchanged HasOne failed: %v", err)
	}
	UpdateInput["name"], UpdateInput["profile"] = "must-rollback", "invalid"
	if _, err := Update(ctx, p, &UpdateInput, id); err == nil {
		t.Fatal("invalid relation should fail")
	}
	if dbNameValue(t, writeDB, "parents", id) != "updated" {
		t.Fatal("relation error did not roll back parent")
	}
	p.hooks = pageconfig.NewHooks().Saved(func(context.Context, gdb.TX, pageconfig.ModelData) (*pageconfig.FormResult, error) {
		return nil, errors.New("forced rollback")
	})
	req = CreateInput{"name": "rollback", "profile": map[string]any{"name": "rollback-child"}}
	if _, err := Create(ctx, p, &req); err == nil {
		t.Fatal("Saved hook should fail")
	}
	for _, table := range []string{"parents", "profiles", "items"} {
		count, err := writeDB.Model(table).Count()
		if err != nil || count != 1 {
			t.Fatalf("transaction did not roll back %s: %d, %v", table, count, err)
		}
	}
	p.hooks = nil
	UpdateInput = map[string]any{"name": "updated", "profile": nil}
	if _, err := Update(ctx, p, &UpdateInput, id); err != nil {
		t.Fatal(err)
	}
	count, _ := writeDB.Model("profiles").Count()
	if count != 0 {
		t.Fatal("explicit HasOne clear did not delete")
	}
}

func TestMySQLQuerySourcesRelationsAndOptions(t *testing.T) {
	writeDB, readDB := integrationDatabases(t)
	p := fixturePage(writeDB)
	mustExec(t, writeDB, "INSERT INTO parents(id,name) VALUES(1,'write-parent')")
	mustExec(t, writeDB, "INSERT INTO categories(id,name) VALUES(1,'wrong-category')")
	mustExec(t, readDB, "INSERT INTO parents(id,name) VALUES(1,'wrong-table')")
	mustExec(t, readDB, "INSERT INTO archive(id,name,category_id,tenant_id) VALUES(1,'archive-one',1,1),(2,'archive-hidden',2,2),(3,'archive-three',1,1)")
	mustExec(t, readDB, "INSERT INTO categories(id,name,tenant_id) VALUES(1,'read-category',1),(2,'hidden-category',2)")
	mustExec(t, readDB, "INSERT INTO profiles(name,parent_id) VALUES('read-profile',1)")
	p.query = pageconfig.NewQuery(integrationDAO{readDB, "parents"}).Table("archive").Alias("a").DefaultSort("id", "asc")
	p.relations = pageconfig.NewRelations()
	p.relations.BelongsTo("category", integrationDAO{readDB, "categories"}).LocalKey("category_id").Display("name")
	ctx := context.Background()
	list, err := GetList(ctx, p, &ListInput{PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != 2 || len(list.List) != 2 || list.List[0]["name"] != "archive-one" || list.List[0]["category.name"] != "read-category" {
		t.Fatalf("query/relations result = %#v", list)
	}
	detail, err := GetDetail(ctx, p, &DetailInput{ID: 1})
	if err != nil || detail.Record["profile"].(map[string]any)["name"] != "read-profile" {
		t.Fatalf("detail source = %#v, %v", detail, err)
	}
	if _, leaked := detail.Record["profile"].(map[string]any)["tenant_id"]; leaked {
		t.Fatal("undeclared child fields must not be returned")
	}
	options, err := GetOptions(ctx, p, "category_id", nil)
	if err != nil || len(options.Options) != 1 || options.Options[0].Label != "read-category" {
		t.Fatalf("options source/scope = %#v, %v", options, err)
	}
	filtered, err := GetList(ctx, p, &ListInput{Filters: map[string]any{"category_id": []any{2}}})
	if err != nil || filtered.Total != 0 {
		t.Fatalf("IN filter did not execute: %#v, %v", filtered, err)
	}
	req := UpdateInput{"name": "write-updated"}
	if _, err := Update(ctx, p, &req, 1); err != nil {
		t.Fatal(err)
	}
	if dbNameValue(t, writeDB, "parents", 1) != "write-updated" || dbNameValue(t, readDB, "archive", 1) != "archive-one" {
		t.Fatal("query override redirected writes")
	}
	// Group can override a DAO's read group while retaining its table configuration.
	p.query = pageconfig.NewQuery(integrationDAO{writeDB, "parents"}).Group(readDB.GetGroup()).Table("archive").Alias("a")
	if _, err := GetDetail(ctx, p, &DetailInput{ID: 1}); err != nil {
		t.Fatal(err)
	}
	type requestKey struct{}
	requestCtx := context.WithValue(ctx, requestKey{}, "retained")
	model, err := queryModel(requestCtx, p)
	if err != nil || model.GetCtx().Value(requestKey{}) != "retained" {
		t.Fatalf("group override lost request context: %v", err)
	}
}

func TestMySQLScopeRejectsHooksAndChildWrites(t *testing.T) {
	db, _ := integrationDatabases(t)
	p := fixturePage(db)
	mustExec(t, db, "INSERT INTO parents(id,name,tenant_id) VALUES(1,'visible',1),(2,'hidden',2)")
	mustExec(t, db, "INSERT INTO profiles(id,name,parent_id,tenant_id) VALUES(2,'hidden-child',2,2)")
	hookCalls := 0
	p.hooks = pageconfig.NewHooks().Submitted(func(context.Context, gdb.TX, pageconfig.FormData) error { hookCalls++; return nil }).Deleting(func(context.Context, gdb.TX, int) error { hookCalls++; return nil })
	ctx := context.Background()
	req := UpdateInput{"name": "forged", "profile": nil}
	if _, err := Update(ctx, p, &req, 2); err == nil {
		t.Fatal("out-of-scope update accepted")
	}
	if _, err := DeleteRecord(ctx, p, &DeleteInput{ID: 2}); err == nil {
		t.Fatal("out-of-scope delete accepted")
	}
	if _, err := BatchDeleteRecord(ctx, p, &BatchDeleteInput{IDs: []int{1, 2}}); err == nil {
		t.Fatal("mixed-scope batch delete accepted")
	}
	if hookCalls != 0 || dbNameValue(t, db, "profiles", 2) != "hidden-child" || dbNameValue(t, db, "parents", 1) != "visible" {
		t.Fatal("rejected operation changed data or ran hooks")
	}
}

func TestMySQLBatchedExport(t *testing.T) {
	db, _ := integrationDatabases(t)
	p := fixturePage(db)
	mustExec(t, db, "INSERT INTO parents(id,name,tenant_id) VALUES(1,'same',1),(2,'same',1),(3,'=formula',1),(4,'hidden',2)")
	p.export = pageconfig.NewExport().Stream(2).Filename("分批测试")
	ctx := context.Background()
	readRows := func(input *ListInput) [][]string {
		t.Helper()
		result, handled, err := ExportCustomData(ctx, p, input)
		if err != nil || !handled || result == nil {
			t.Fatalf("stream export = %#v, %v", result, err)
		}
		content, err := os.ReadFile(result.Path)
		result.Cleanup()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(result.Path); !os.IsNotExist(err) {
			t.Fatalf("temporary export file still present: %v", err)
		}
		rows, err := csv.NewReader(bytes.NewReader(content)).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows := readRows(&ListInput{SortBy: "name", SortDir: "asc", Columns: []string{"id", "name"}})
	if len(rows) != 4 || !strings.Contains(rows[1][1], "'=formula") {
		t.Fatalf("CSV result = %#v", rows)
	}
	selected := readRows(&ListInput{IDs: []int{1, 3}, SortBy: "id", SortDir: "asc", Columns: []string{"id", "name"}})
	if len(selected) != 3 || selected[1][0] != "1" || selected[2][0] != "3" {
		t.Fatalf("selected export = %#v", selected)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := ExportCustomData(cancelled, p, &ListInput{}); err == nil {
		t.Fatal("cancelled export should fail")
	}
}

func BenchmarkMySQLExport(b *testing.B) {
	db, _ := integrationDatabases(b)
	p := fixturePage(db)
	ctx := context.Background()
	for batch := 0; batch < 10; batch++ {
		items := make([]map[string]any, 1000)
		for index := range items {
			items[index] = map[string]any{"name": "record-" + strconv.Itoa(batch*1000+index)}
		}
		if _, err := db.Model("parents").Data(items).Insert(); err != nil {
			b.Fatal(err)
		}
	}
	b.Run("AllRows", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := ExportData(ctx, p, &ListInput{}); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("BatchedCSV", func(b *testing.B) {
		b.ReportAllocs()
		export := pageconfig.NewExport().Stream(1000)
		columns := streamExportColumns(p, export, &ListInput{Columns: []string{"id", "name"}})
		for i := 0; i < b.N; i++ {
			model, err := queryModel(ctx, p)
			if err != nil {
				b.Fatal(err)
			}
			model = applySort(model, p, &ListInput{})
			if err := writeStreamCSV(ctx, io.Discard, p, &ListInput{}, columns, model, 1000, 10000); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestMySQLLargeExportMemoryAndCompleteness(t *testing.T) {
	if testing.Short() {
		t.Skip("large export validation")
	}
	db, _ := integrationDatabases(t)
	p := fixturePage(db)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	const total = 100000
	for batch := 0; batch < total/5000; batch++ {
		items := make([]map[string]any, 5000)
		for index := range items {
			items[index] = map[string]any{"name": fmt.Sprintf("record-%d-%s", batch*5000+index, strings.Repeat("x", 64))}
		}
		if _, err := db.Model("parents").Data(items).Insert(); err != nil {
			t.Fatal(err)
		}
	}
	p.export = pageconfig.NewExport().Stream(1000)
	runtime.GC()
	var baseline runtime.MemStats
	runtime.ReadMemStats(&baseline)
	var peak atomic.Uint64
	peak.Store(baseline.HeapAlloc)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				var stats runtime.MemStats
				runtime.ReadMemStats(&stats)
				for old := peak.Load(); stats.HeapAlloc > old; old = peak.Load() {
					if peak.CompareAndSwap(old, stats.HeapAlloc) {
						break
					}
				}
			}
		}
	}()
	started := time.Now()
	result, _, err := ExportCustomData(ctx, p, &ListInput{Columns: []string{"id", "name"}})
	elapsed := time.Since(started)
	close(stop)
	<-done
	if err != nil {
		t.Fatal(err)
	}
	defer result.Cleanup()
	delta := peak.Load() - baseline.HeapAlloc
	if delta > 64*1024*1024 {
		t.Fatalf("100k-row batched export retained too much heap: %.2f MiB", float64(delta)/1024/1024)
	}
	file, err := os.Open(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	if _, err := reader.Read(); err != nil {
		t.Fatal(err)
	}
	count := 0
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		id, err := strconv.Atoi(row[0])
		if err != nil || id != total-count {
			t.Fatalf("row %d has unexpected ID: %q", count, row[0])
		}
		count++
	}
	if count != total {
		t.Fatalf("exported %d rows, expected %d", count, total)
	}
	t.Logf("100000 rows, batch=1000, generation=%s, sampled incremental peak heap=%.2f MiB", elapsed, float64(delta)/1024/1024)
}

func TestMySQLStreamExportDuplicateSort(t *testing.T) {
	db, _ := integrationDatabases(t)
	ctx := t.Context()
	mustExec(t, db, "INSERT INTO parents(id,name) VALUES(1,'a'),(2,'b'),(3,'c'),(4,'d'),(5,'e')")
	model := db.Model("parents").Safe().Ctx(ctx).OrderDesc("id").OrderAsc("id")
	var output bytes.Buffer
	columns := []*pageconfig.ExportColumn{{Field: pageconfig.NewField("id", "ID")}}
	if err := writeStreamCSV(ctx, &output, fixturePage(db), &ListInput{}, columns, model, 2, 5); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&output).ReadAll()
	if err != nil || len(rows) != 6 {
		t.Fatalf("export rows=%v, err=%v", rows, err)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i][0] != strconv.Itoa(6-i) {
			t.Fatalf("export ordering incorrect: %v", rows)
		}
	}
}

func TestMySQLDeferredPagination(t *testing.T) {
	db, _ := integrationDatabases(t)
	ctx := context.Background()
	mustExec(t, db, "INSERT INTO parents(id,name,tenant_id) VALUES(1,'a',1),(2,'b',2),(3,'c',1),(4,'d',1),(5,'e',2),(6,'f',1),(7,'g',1)")
	for _, direction := range []string{"asc", "desc"} {
		model := db.Model("parents").Safe().Ctx(ctx).Where("tenant_id", 1)
		if direction == "asc" {
			model = model.OrderAsc("id")
		} else {
			model = model.OrderDesc("id")
		}
		for page := 1; page <= 4; page++ {
			want, err := model.Clone().Page(page, 2).All()
			if err != nil {
				t.Fatal(err)
			}
			got, err := readDeferredPage(model, page, 2)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(want) {
				t.Fatalf("%s page %d rows=%d want=%d", direction, page, len(got), len(want))
			}
			for i := range got {
				if got[i]["id"].Int() != want[i]["id"].Int() || got[i]["tenant_id"].Int() != 1 || got[i]["name"].String() != want[i]["name"].String() {
					t.Fatalf("%s page %d result=%v want=%v", direction, page, got, want)
				}
			}
		}
	}
}

// A scoped action must reject every invalid target before calling its handler.
func TestMySQLScopedRowAndBatchActions(t *testing.T) {
	db, _ := integrationDatabases(t)
	p := fixturePage(db)
	mustExec(t, db, "INSERT INTO parents(id,name,tenant_id) VALUES(1,'visible',1),(2,'hidden',2),(3,'visible',1)")
	calls := 0
	handler := func(context.Context, *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
		calls++
		return &pageconfig.ActionResult{}, nil
	}
	row := pageconfig.NewGrid().RowAction("approve", "审核").Handle(handler)
	batch := pageconfig.NewGrid().BatchAction("approve", "审核").Handle(handler)
	ctx := context.Background()
	for _, tc := range []struct {
		action *pageconfig.Action
		req    pageconfig.ActionRequest
	}{
		{row, pageconfig.ActionRequest{ID: 2}},
		{row, pageconfig.ActionRequest{ID: 999}},
		{row, pageconfig.ActionRequest{}},
		{row, pageconfig.ActionRequest{ID: 1, IDs: []int{2}}},
		{batch, pageconfig.ActionRequest{IDs: []int{1, 2}}},
		{batch, pageconfig.ActionRequest{IDs: []int{1, 999}}},
		{batch, pageconfig.ActionRequest{IDs: []int{1, -1}}},
		{batch, pageconfig.ActionRequest{}},
		{batch, pageconfig.ActionRequest{ID: 2, IDs: []int{1}}},
	} {
		if _, err := ExecutePageAction(ctx, p, tc.action, tc.req); err == nil {
			t.Fatalf("invalid targets reached action: %+v", tc.req)
		}
	}
	if calls != 0 {
		t.Fatal("rejected targets reached handler")
	}
	if _, err := ExecutePageAction(ctx, p, row, pageconfig.ActionRequest{ID: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := ExecutePageAction(ctx, p, batch, pageconfig.ActionRequest{IDs: []int{1, 3, 1}}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("handler calls = %d, want 2", calls)
	}
}

// Custom query conditions, scope, count, paging, details and default export agree.
func TestMySQLQueryUsingReadPaths(t *testing.T) {
	db, _ := integrationDatabases(t)
	p := fixturePage(db)
	mustExec(t, db, "INSERT INTO parents(id,name,tenant_id) VALUES(1,'include',1),(2,'exclude',1),(3,'include',2),(4,'include',1)")
	p.query = pageconfig.NewQuery(integrationDAO{db, "parents"}).DefaultSort("id", "asc").
		Using(func(_ context.Context, m *gdb.Model) (*gdb.Model, error) {
			return m.Where("name", "include"), nil
		})
	ctx := context.Background()
	list, err := GetList(ctx, p, &ListInput{PageSize: 1, Page: 2})
	if err != nil || list.Total != 2 || len(list.List) != 1 || list.List[0]["name"] != "include" {
		t.Fatalf("filtered list = %#v, %v", list, err)
	}
	if _, err := GetDetail(ctx, p, &DetailInput{ID: 1}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{2, 3} {
		if _, err := GetDetail(ctx, p, &DetailInput{ID: id}); err == nil {
			t.Fatalf("excluded record %d returned", id)
		}
	}
	exported, err := ExportData(ctx, p, &ListInput{})
	if err != nil || len(exported.List) != 2 {
		t.Fatalf("filtered export = %#v, %v", exported, err)
	}
}

func TestMySQLQueryUsingComplexReadPaths(t *testing.T) {
	db, _ := integrationDatabases(t)
	p := fixturePage(db)
	ctx := context.Background()
	mustExec(t, db, "INSERT INTO parents(id,name,tenant_id,category_id) VALUES (1,'other',1,1),(2,'other',2,2),(3,'keep',1,NULL),(4,'keep',2,NULL),(5,'excluded',1,NULL)")
	mustExec(t, db, "INSERT INTO categories(id,name,tenant_id) VALUES (1,'target',1),(2,'target',2)")

	// 每个 OR 分支都有跨租户匹配项，记录 5 只满足 Scope。
	p.query = pageconfig.NewQuery(integrationDAO{db, "parents"}).Alias("p").
		Select("p.id", "COALESCE(c.name, p.name) AS name").DefaultSort("id", "asc").
		Using(func(_ context.Context, m *gdb.Model) (*gdb.Model, error) {
			return m.LeftJoin("categories AS c", "c.id = p.category_id AND c.tenant_id = p.tenant_id").
				Where(m.Builder().Where("p.name", "keep").WhereOr("c.name", "target")), nil
		})

	checkPage := func(t *testing.T, number int, id, name string) {
		t.Helper()
		got, err := GetList(ctx, p, &ListInput{Page: number, PageSize: 1})
		if err != nil || got == nil || got.Total != 2 || len(got.List) != 1 ||
			fmt.Sprint(got.List[0]["id"]) != id || fmt.Sprint(got.List[0]["name"]) != name {
			t.Fatalf("page %d: want total=2 id=%s name=%s, got %#v, %v", number, id, name, got, err)
		}
	}
	t.Run("join and grouped OR", func(t *testing.T) {
		// 验证别名经过列表投影，且无关联的主表记录仍然保留。
		checkPage(t, 1, "1", "target")
		checkPage(t, 2, "3", "keep")
	})

	checkStream := func(t *testing.T, ids []int, want [][]string) {
		t.Helper()
		p.export = pageconfig.NewExport().Stream(1)
		result, handled, err := ExportCustomData(ctx, p, &ListInput{IDs: ids, Columns: []string{"id", "name"}})
		if err != nil || !handled || result == nil {
			t.Fatalf("stream export = %#v, handled=%v, err=%v", result, handled, err)
		}
		defer result.Cleanup()
		content, err := os.ReadFile(result.Path)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(bytes.NewReader(content)).ReadAll()
		if err != nil || len(rows) != len(want)+1 || len(rows[0]) != 2 {
			t.Fatalf("stream rows = %#v, %v", rows, err)
		}
		for i, expected := range want {
			if rows[i+1][0] != expected[0] || rows[i+1][1] != expected[1] {
				t.Fatalf("row %d = %v, want %v", i+1, rows[i+1], expected)
			}
		}
	}
	t.Run("stream", func(t *testing.T) {
		checkStream(t, nil, [][]string{{"1", "target"}, {"3", "keep"}})
		// 选中行同时受主键、租户和自定义条件限制。
		checkStream(t, []int{2, 3, 4, 5}, [][]string{{"3", "keep"}})
	})

	t.Run("grouped pagination", func(t *testing.T) {
		// 三条可见明细分为两组，跨租户明细不能计入聚合值。
		mustExec(t, db, "INSERT INTO items(name,parent_id,tenant_id) VALUES ('a',1,1),('b',1,1),('c',3,1),('d',1,2),('e',2,2)")
		p.query = pageconfig.NewQuery(integrationDAO{db, "parents"}).Alias("p").DefaultSort("id", "asc").
			Using(func(_ context.Context, m *gdb.Model) (*gdb.Model, error) {
				return m.InnerJoin("items AS i", "i.parent_id = p.id AND i.tenant_id = p.tenant_id").
					Fields("p.id", "COUNT(i.id) AS name").Group("p.id"), nil
			})
		checkPage(t, 1, "1", "2")
		checkPage(t, 2, "3", "1")
	})
}

func TestMySQLDirtyUpdateWritesOnlyChangedColumnsAndChildren(t *testing.T) {
	db, _ := integrationDatabases(t)
	p := fixturePage(db)
	ctx := context.Background()
	mustExec(t, db, "INSERT INTO parents(id,name,category_id) VALUES(1,'current',7)")
	mustExec(t, db, "INSERT INTO profiles(id,name,parent_id) VALUES(1,'profile',1)")
	mustExec(t, db, "INSERT INTO items(id,name,parent_id) VALUES(1,'item',1),(2,'old',1)")
	mustExec(t, db, "CREATE TABLE update_audit (table_name VARCHAR(32))")
	for _, table := range []string{"parents", "profiles", "items"} {
		mustExec(t, db, "CREATE TRIGGER audit_"+table+" BEFORE UPDATE ON "+table+" FOR EACH ROW INSERT INTO update_audit(table_name) VALUES ('"+table+"')")
	}
	update := func(input UpdateInput) {
		t.Helper()
		if _, err := Update(ctx, p, &input, 1); err != nil {
			t.Fatal(err)
		}
	}
	assertWrites := func(table string, want int) {
		t.Helper()
		count, err := db.Model("update_audit").Where("table_name", table).Count()
		if err != nil || count != want {
			t.Fatalf("%s writes = %d, want %d, err = %v", table, count, want, err)
		}
	}
	// The omitted required name comes from the current locked row, not the client.
	update(UpdateInput{"category_id": 8})
	if got := dbNameValue(t, db, "parents", 1); got != "current" {
		t.Fatalf("untouched name overwritten: %s", got)
	}
	assertWrites("parents", 1)
	assertWrites("profiles", 0)
	assertWrites("items", 0)
	update(UpdateInput{"name": "current", "category_id": 8})
	assertWrites("parents", 1)
	update(UpdateInput{"items": []any{
		map[string]any{"id": 1, "name": "item"},
		map[string]any{"id": 2, "name": "changed"},
	}})
	assertWrites("parents", 1)
	assertWrites("items", 1)
	if got := dbNameValue(t, db, "items", 2); got != "changed" {
		t.Fatalf("changed child not saved: %s", got)
	}
	update(UpdateInput{"profile": map[string]any{"id": 1, "name": "profile"}})
	assertWrites("profiles", 0)
	update(UpdateInput{"profile": map[string]any{"id": 1, "name": "changed profile"}})
	assertWrites("profiles", 1)
	update(UpdateInput{"profile": nil, "items": []any{}})
	for _, table := range []string{"profiles", "items"} {
		count, err := db.Model(table).Where("parent_id", 1).Count()
		if err != nil || count != 0 {
			t.Fatalf("%s not explicitly cleared: %d, %v", table, count, err)
		}
	}
	assertWrites("parents", 1)

	p.hooks = pageconfig.NewHooks().Saving(func(_ context.Context, _ gdb.TX, data pageconfig.FormData) (*pageconfig.FormResult, error) {
		if data.Int("category_id") != 8 {
			t.Fatalf("hook did not receive current omitted value: %#v", data)
		}
		data.Set("category_id", 9)
		return nil, nil
	})
	update(UpdateInput{"name": "hooked"})
	value, err := db.Model("parents").WherePri(1).Value("category_id")
	if err != nil || value.Int() != 9 {
		t.Fatalf("hook field change lost: %v, %v", value, err)
	}
	assertWrites("parents", 2)
}

type dirtyTimestampPage struct{ *integrationPage }

func (p *dirtyTimestampPage) Form() *pageconfig.Form {
	configured := p.integrationPage.Form()
	configured.Hidden("updated_at").OptimisticLock()
	return configured
}

func TestMySQLDirtyRelationAdvancesTimestampLock(t *testing.T) {
	db, _ := integrationDatabases(t)
	ctx := context.Background()
	mustExec(t, db, "ALTER TABLE parents ADD COLUMN updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP")
	mustExec(t, db, "INSERT INTO parents(id,name) VALUES(1,'parent')")
	mustExec(t, db, "INSERT INTO items(id,name,parent_id) VALUES(1,'old',1)")
	p := &dirtyTimestampPage{fixturePage(db)}
	token := func() string {
		t.Helper()
		value, err := db.Model("parents").WherePri(1).Value("updated_at")
		if err != nil {
			t.Fatal(err)
		}
		return value.String()
	}
	save := func(name, lock string) error {
		input := UpdateInput{"updated_at": lock, "items": []any{map[string]any{"id": 1, "name": name}}}
		_, err := Update(ctx, p, &input, 1)
		return err
	}
	before := token()
	if err := save("old", before); err != nil || token() != before {
		t.Fatalf("unchanged child advanced token: %v", err)
	}
	if err := save("new", before); err != nil {
		t.Fatal(err)
	}
	after := token()
	if after <= before {
		t.Fatalf("token did not advance: %q -> %q", before, after)
	}
	if err := save("stale", before); err == nil {
		t.Fatal("stale relation edit succeeded")
	}
	if got := dbNameValue(t, db, "items", 1); got != "new" {
		t.Fatalf("stale edit overwrote child: %q", got)
	}
	if err := save("next", after); err != nil || token() <= after {
		t.Fatalf("second save did not advance token: %v", err)
	}
}
