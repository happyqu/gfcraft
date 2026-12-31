package engine

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

func TestListOnDemandColumns(t *testing.T) {
	var queries []string
	model := runtimeTestModel(t, func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		queries = append(queries, strings.Split(strings.ToLower(in.Sql), " from ")[0])
		return gdb.Result{{"id": gvar.New(1)}}, nil
	})
	grid := pageconfig.NewGrid().DeferredPagination()
	grid.Column("id")
	grid.Column("name").Hide()
	grid.Column("status_code").From("status").OnDemand()
	page := &gridRegressionPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test").WithDao(runtimeTestDAO{model})},
		grid:     grid,
	}
	for _, tc := range []struct {
		columns    []string
		page       int
		wantStatus bool
	}{
		{nil, 1, true},
		{[]string{""}, 1, true},
		{[]string{"id", "status_code"}, 1, true},
		{[]string{"id", "other"}, 1, false},
		{[]string{"id", "statusCode"}, 1, false},
		{[]string{"id"}, 501, false},
	} {
		queries = nil
		_, err := readListPage(model, page, &ListInput{Columns: tc.columns, SortBy: "id", SortDir: "desc"}, tc.page, 20, 12000)
		if err != nil {
			t.Fatal(err)
		}
		if tc.page == 501 && (len(queries) != 2 || strings.Contains(queries[0], "name") || strings.Contains(queries[0], "*")) {
			t.Fatalf("延迟分页应只查主键: %v", queries)
		}
		fields := queries[len(queries)-1]
		if !strings.Contains(fields, "*") && !strings.Contains(fields, "name") {
			t.Fatalf("普通隐藏列应正常读取: %s", fields)
		}
		if (strings.Contains(fields, "*") || strings.Contains(fields, "status")) != tc.wantStatus || strings.Contains(fields, "other") {
			t.Fatalf("columns=%v queries=%v", tc.columns, queries)
		}
	}
}

func TestPageOutsideTotal(t *testing.T) {
	for _, tc := range []struct {
		page, size, total int
		want              bool
	}{
		{1, 20, 0, true},
		{1, 20, 1, false},
		{2, 20, 21, false},
		{2, 20, 20, true},
		{3, 20, 40, true},
		{math.MaxInt, 500, 1000, true},
	} {
		if got := pageOutsideTotal(tc.page, tc.size, tc.total); got != tc.want {
			t.Fatalf("page=%d size=%d total=%d got=%v want=%v", tc.page, tc.size, tc.total, got, tc.want)
		}
	}
}
