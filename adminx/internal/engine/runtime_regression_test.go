package engine

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type runtimeTestPage struct {
	testPage
	form    *pageconfig.Form
	actions *pageconfig.Actions
}

func (p *runtimeTestPage) Form() *pageconfig.Form       { return p.form }
func (p *runtimeTestPage) Actions() *pageconfig.Actions { return p.actions }

func TestProtectedFormInput(t *testing.T) {
	form := pageconfig.NewForm()
	form.Hidden("id")
	form.Text("task_code").Disabled().Required()
	form.Text("name").Readonly().Required()
	form.Text("cron").Required()
	p := &runtimeTestPage{form: form}
	input := map[string]any{"id": 999, "taskCode": "forged", "task_code": "forged", "name": "forged", "cron": "valid"}
	data := clientFormData(form, input)
	if !reflect.DeepEqual(data, pageconfig.FormData{"cron": "valid"}) {
		t.Fatalf("client data = %#v", data)
	}
	if input["id"] != 999 {
		t.Fatal("client input was mutated")
	}
	allowed, err := allowedFormData(context.Background(), p, input)
	if err != nil || !reflect.DeepEqual(map[string]any(allowed), map[string]any{"cron": "valid"}) {
		t.Fatalf("allowed data = %#v, error = %v", allowed, err)
	}
	if err := validateFormData(context.Background(), p, form, map[string]any(data), 1); err != nil {
		t.Fatalf("protected required fields should not require client values: %v", err)
	}
}

func TestReadonlyOptimisticLockTokenIsRetainedForPredicate(t *testing.T) {
	form := pageconfig.NewForm()
	form.Hidden("updated_at").OptimisticLock()
	form.Fields[0].Readonly = true
	data := clientFormData(form, map[string]any{"updatedAt": "2026-10-14 10:00:00"})
	if data["updatedAt"] != "2026-10-14 10:00:00" {
		t.Fatal("readonly optimistic lock token must remain available for the WHERE predicate")
	}
	allowed, err := allowedFormData(context.Background(), &runtimeTestPage{form: form}, map[string]any(data))
	if err != nil || len(allowed) != 0 {
		t.Fatalf("lock token must never become a writable value: %#v, %v", allowed, err)
	}
}

func relationTestForm() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.HasOne("profile", "资料").Table("child").ForeignKey("parent_id").Fields(func(f *fields.EmbeddedFields) {
		f.Text("name", "姓名").Required()
	})
	form.HasMany("items", "明细").Table("child").ForeignKey("parent_id").Fields(func(f *fields.EmbeddedFields) {
		f.Text("name", "名称").Required()
		f.Table("specs", "规格").Columns(func(c *fields.TableColumns) {
			c.Text("value", "值").Required()
		})
	})
	return form
}

func TestRelationMissingInputDoesNotTouchDatabase(t *testing.T) {
	p := &runtimeTestPage{form: relationTestForm()}
	ctx := context.Background()
	// This page has no DAO. An attempted database operation would fail/panic.
	if _, err := saveHasOne(ctx, nil, p, 1, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := saveHasMany(ctx, nil, p, 1, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := saveHasOne(ctx, nil, p, 1, map[string]any{"profile": "invalid"}); err == nil {
		t.Fatal("malformed HasOne must not be treated as deletion")
	}
	if _, err := saveHasMany(ctx, nil, p, 1, map[string]any{"items": []any{"invalid"}}); err == nil {
		t.Fatal("malformed HasMany items must not be ignored")
	}
	p.form.Fields[0].Disabled = true
	if _, err := saveHasOne(ctx, nil, p, 1, map[string]any{"profile": nil}); err != nil {
		t.Fatal("a disabled relation must not be cleared by client input")
	}
	p.form.Fields[1].Props["parentKey"] = "id"
	value, err := relationForeignKey(ctx, nil, p, 123, p.form.Fields[1])
	if err != nil || value != 123 {
		t.Fatalf("relation ownership = %v, error = %v", value, err)
	}
}

func TestNestedRelationWhitelistAndValidation(t *testing.T) {
	field := relationTestForm().Fields[1]
	input := map[string]any{"id": 7, "name": "SKU", "sale_num": 999, "parent_id": 99, "specs": []any{map[string]any{"value": "red", "unexpected": "forged"}}}
	clean, err := cleanNestedObject(context.Background(), field, input)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"name": "SKU", "specs": []any{map[string]any{"value": "red"}}}
	if !reflect.DeepEqual(clean, want) {
		t.Fatalf("clean = %#v, want %#v", clean, want)
	}
	for _, input := range []map[string]any{
		{"name": ""},
		{"name": "SKU", "specs": []any{map[string]any{}}},
		{"name": "SKU", "specs": "invalid"},
	} {
		if _, err := cleanNestedObject(context.Background(), field, input); err == nil {
			t.Fatalf("expected nested validation error for %#v", input)
		}
	}
}

func TestDisabledCapabilitiesFailBeforeDatabaseAccess(t *testing.T) {
	p := &runtimeTestPage{actions: pageconfig.NewActions().Create(false).Edit(false).Delete(false).BatchDelete(false).Export(false).Detail(false)}
	ctx := context.Background()
	CreateInput := CreateInput{}
	UpdateInput := UpdateInput{}
	checks := []func() error{
		func() error { _, err := Create(ctx, p, &CreateInput); return err },
		func() error { _, err := Update(ctx, p, &UpdateInput, 1); return err },
		func() error { _, err := InlineUpdate(ctx, p, &InlineUpdateInput{}); return err },
		func() error { _, err := DeleteRecord(ctx, p, &DeleteInput{}); return err },
		func() error { _, err := BatchDeleteRecord(ctx, p, &BatchDeleteInput{}); return err },
		func() error { _, err := GetDetail(ctx, p, &DetailInput{}); return err },
		func() error { _, err := ExportData(ctx, p, &ListInput{}); return err },
		func() error { _, _, err := ExportCustomData(ctx, p, &ListInput{}); return err },
	}
	for _, check := range checks {
		if err := check(); err == nil || err.Error() != "页面未启用该操作" {
			t.Fatalf("capability error = %v", err)
		}
	}
	p.actions.Edit(true)
	if err := requirePageCapability(p, "detail"); err != nil {
		t.Fatal("editing must allow detail loading")
	}
}

// The real ORM builds SQL; hooks supply results. This driver forbids connections
// and supplies metadata, so regression tests never access a live database.
type runtimeTestDriver struct{ *mysql.Driver }

func (d *runtimeTestDriver) New(core *gdb.Core, node *gdb.ConfigNode) (gdb.DB, error) {
	return &runtimeTestDriver{Driver: &mysql.Driver{Core: core}}, nil
}
func (d *runtimeTestDriver) Open(node *gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(forbiddenConnector{}), nil
}

type forbiddenConnector struct{}

func (forbiddenConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("regression tests must not connect to a database")
}
func (forbiddenConnector) Driver() driver.Driver { return forbiddenSQLDriver{} }

type forbiddenSQLDriver struct{}

func (forbiddenSQLDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("regression tests must not connect to a database")
}
func (d *runtimeTestDriver) TableFields(ctx context.Context, table string, schema ...string) (map[string]*gdb.TableField, error) {
	return map[string]*gdb.TableField{
		"id":     {Name: "id", Type: "int", Key: "PRI"},
		"name":   {Name: "name", Type: "varchar", Index: 1},
		"status": {Name: "status", Type: "int", Index: 2},
	}, nil
}

var runtimeDriverOnce sync.Once

func runtimeTestModel(t *testing.T, hook gdb.HookFuncSelect) *gdb.Model {
	t.Helper()
	runtimeDriverOnce.Do(func() {
		if err := gdb.Register("adminx_regression", &runtimeTestDriver{Driver: &mysql.Driver{}}); err != nil {
			panic(err)
		}
	})
	db, err := gdb.New(gdb.ConfigNode{Type: "adminx_regression", Name: "adminx_regression"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	return db.Model("fixture").Safe().Hook(gdb.HookHandler{Select: hook})
}

func TestFiltersExecuteOnActualModel(t *testing.T) {
	ctx := context.Background()
	var sqlText string
	var args []any
	model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		sqlText, args = in.Sql, in.Args
		return gdb.Result{}, nil
	})
	filter := pageconfig.NewFilter()
	filter.Select("status").In()
	filter.Custom("keyword").Apply(func(ctx context.Context, m *gdb.Model, value any) (*gdb.Model, error) {
		return m.WhereLike("name", "%"+value.(string)+"%"), nil
	})
	filtered, err := applyFilters(ctx, model, &testPage{}, filter, &ListInput{Filters: map[string]any{"status": []any{1, 2}, "keyword": "needle", "unlisted": "ignored"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := filtered.All(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sqlText, "IN") || !strings.Contains(sqlText, "LIKE") || len(args) != 3 || args[2] != "%needle%" {
		t.Fatalf("filtered SQL = %s, args = %#v", sqlText, args)
	}
	failure := errors.New("invalid filter")
	filter.Custom("fail").Apply(func(context.Context, *gdb.Model, any) (*gdb.Model, error) { return nil, failure })
	_, err = applyFilters(ctx, model, &testPage{}, filter, &ListInput{Filters: map[string]any{"fail": true}})
	if !errors.Is(err, failure) {
		t.Fatalf("filter error = %v", err)
	}
}

type runtimeTestDAO struct{ model *gdb.Model }

func (d runtimeTestDAO) Ctx(ctx context.Context) *gdb.Model { return d.model.Clone().Ctx(ctx) }

type detailProjectionPage struct {
	testPage
	form   *pageconfig.Form
	detail *pageconfig.Detail
}

func (p *detailProjectionPage) Form() *pageconfig.Form     { return p.form }
func (p *detailProjectionPage) Detail() *pageconfig.Detail { return p.detail }

func TestDetailReturnsOnlyDeclaredFields(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("name", "名称")
	form.Text("secret", "内部字段")
	detail := pageconfig.NewDetail()
	detail.Field("id", "ID")
	detail.Field("name", "名称")
	model := runtimeTestModel(t, func(context.Context, *gdb.HookSelectInput) (gdb.Result, error) {
		return gdb.Result{{
			"id":     gvar.New(1),
			"name":   gvar.New("visible"),
			"secret": gvar.New("hidden"),
		}}, nil
	})
	page := &detailProjectionPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:projection").WithDao(runtimeTestDAO{model})},
		form:     form,
		detail:   detail,
	}
	result, err := GetDetail(context.Background(), page, &DetailInput{ID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.Record["name"] != "visible" {
		t.Fatalf("detail name = %#v", result.Record["name"])
	}
	if _, exists := result.Record["secret"]; exists {
		t.Fatalf("undeclared detail field returned: %#v", result.Record)
	}
}

func TestRelationForeignKeyReadsSavedParent(t *testing.T) {
	model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		if !strings.Contains(in.Sql, "WHERE") || len(in.Args) != 1 || in.Args[0] != 123 {
			t.Fatalf("parent lookup = %s, args = %#v", in.Sql, in.Args)
		}
		return gdb.Result{gdb.Record{"name": gvar.New("saved-parent-key")}}, nil
	})
	p := &testPage{BasePage: pageconfig.NewBasePage("test").WithDao(runtimeTestDAO{model})}
	form := pageconfig.NewForm()
	form.HasOne("profile").Table("child").ForeignKey("parent_name").ParentKey("name")
	value, err := relationForeignKey(context.Background(), nil, p, 123, form.Fields[0])
	if err != nil || value != "saved-parent-key" {
		t.Fatalf("parent key = %v, error = %v", value, err)
	}
}

func TestExportRejectsOversizedResult(t *testing.T) {
	var sqlText string
	model := runtimeTestModel(t, func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		sqlText = in.Sql
		return make(gdb.Result, defaultMaxExportRows+1), nil
	})
	p := &testPage{BasePage: pageconfig.NewBasePage("test").WithDao(runtimeTestDAO{model})}
	if _, err := ExportData(context.Background(), p, &ListInput{}); err == nil || !strings.Contains(err.Error(), "超过") {
		t.Fatalf("export error = %v", err)
	}
	if !strings.Contains(sqlText, "10001") {
		t.Fatalf("export query must be bounded: %s", sqlText)
	}
}

func TestLimitsCannotBeBypassedByClient(t *testing.T) {
	if got := boundedLimit(1000000, 20, 500); got != 500 {
		t.Fatalf("page size = %d", got)
	}
	if got := optionLimit(context.Background(), pageconfig.Field{}, map[string]any{"limit": 1000000}); got > defaultMaxOptionLimit {
		t.Fatalf("option limit = %d", got)
	}
	if got := optionLimit(context.Background(), pageconfig.Field{}, nil); got <= 0 {
		t.Fatal("static options must have a bound")
	}
}
