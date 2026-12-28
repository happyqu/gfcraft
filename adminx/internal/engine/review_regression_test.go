package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/adminx/internal/engine/relation"
	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

type childLookupTx struct {
	gdb.TX
	model *gdb.Model
}

func (tx childLookupTx) Model(...any) *gdb.Model { return tx.model }

func TestNullParentKeyLoadsEmptyRelations(t *testing.T) {
	form := pageconfig.NewForm()
	form.HasOne("profile").Table("fixture").ForeignKey("status").ParentKey("code")
	form.HasMany("line_items").Table("fixture").ForeignKey("status").ParentKey("code")
	page := &runtimeTestPage{form: form}
	model := runtimeTestModel(t, func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		t.Fatalf("unexpected lookup for NULL parent key: %s", in.Sql)
		return nil, nil
	})
	row := map[string]any{}
	err := relation.LoadValuesTx(context.Background(), childLookupTx{model: model}, page, gdb.Record{"code": gvar.New(nil)}, row, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	items, ok := row["lineItems"].([]map[string]any)
	if profile, found := row["profile"]; !found || profile != nil || !ok || items == nil || len(items) != 0 {
		t.Fatalf("unexpected empty relations: %#v", row)
	}
	model = runtimeTestModel(t, func(_ context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
		if len(in.Args) != 1 || in.Args[0] != 0 {
			t.Fatalf("expected zero key, got %v", in.Args)
		}
		return gdb.Result{{"id": gvar.New(7)}}, nil
	})
	err = relation.LoadValuesTx(context.Background(), childLookupTx{model: model}, page, gdb.Record{"code": gvar.New(0)}, row, 1, nil)
	if err != nil || row["profile"] == nil || len(row["lineItems"].([]map[string]any)) != 1 {
		t.Fatalf("zero key relations: %#v, err=%v", row, err)
	}
}

func TestHasManyRejectsMissingExistingID(t *testing.T) {
	form := pageconfig.NewForm()
	items := form.HasMany("items").Table("fixture").ForeignKey("parent_id")
	items.Fields(func(f *fields.EmbeddedFields) {
		f.Text("name")
	})
	page := &runtimeTestPage{form: form}
	insert := errors.New("insert reached")
	model := runtimeTestModel(t, nil).Hook(gdb.HookHandler{
		Select: func(context.Context, *gdb.HookSelectInput) (gdb.Result, error) {
			return gdb.Result{}, nil
		},
		Insert: func(context.Context, *gdb.HookInsertInput) (sql.Result, error) {
			return nil, insert
		},
	})
	save := func(child map[string]any) error {
		input := map[string]any{"items": []any{child}}
		_, err := relation.SaveHasMany(context.Background(), childLookupTx{model: model}, page, 1, input)
		return err
	}
	err := save(map[string]any{"id": 7, "name": "stale"})
	if err == nil || err.Error() != "关联数据不存在或不属于当前记录" {
		t.Fatalf("missing child ID: %v", err)
	}
	for _, child := range []map[string]any{{"name": "new"}, {"id": 0, "name": "new"}} {
		if err := save(child); !errors.Is(err, insert) {
			t.Fatalf("new child: %v", err)
		}
	}
	items.ChildKey("name")
	if err := save(map[string]any{"id": 7, "name": "new"}); !errors.Is(err, insert) {
		t.Fatalf("custom key: %v", err)
	}
}

func TestFormResultExplicitFalseSurvivesJSONAndMerge(t *testing.T) {
	result := mergeFormResults(
		&pageconfig.FormResult{RefreshGrid: pageconfig.Bool(true), CloseModal: pageconfig.Bool(true)},
		&pageconfig.FormResult{Message: "saved"},
		&pageconfig.FormResult{RefreshGrid: pageconfig.Bool(false), CloseModal: pageconfig.Bool(false)},
	)
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["refreshGrid"] != false || decoded["closeModal"] != false {
		t.Fatalf("explicit false lost: %s", data)
	}
	if _, ok := decoded["refreshRow"]; ok {
		t.Fatalf("unspecified option should be omitted: %s", data)
	}
}

func TestUpdateHookDeleteRemovesAllAliases(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("display_name")
	form.Fields[0].Column = "nickname"
	form.Text("note")
	for _, key := range []string{"displayName", "display_name", "nickname"} {
		data := pageconfig.FormData{"displayName": "edited", "display_name": "edited", "nickname": "edited", "note": "keep"}
		baseline, err := snapshotUpdateData(data)
		if err != nil {
			t.Fatal(err)
		}
		data.Delete(key)
		writes, err := updateWriteData(form, baseline, data, map[string]any{"displayName": "edited", "note": "keep"})
		if err != nil || len(writes) != 1 || writes["note"] != "keep" || len(data) != 1 || data["note"] != "keep" {
			t.Fatalf("Delete(%q): writes=%v data=%v err=%v", key, writes, data, err)
		}
	}
}

func TestInlineWritesTrackAliasesAndNestedHookChanges(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("display_name")
	form.Text("other_name")
	form.Embeds("metadata")
	data := pageconfig.FormData{"displayName": "edited", "display_name": "edited", "otherName": "saved", "other_name": "saved", "metadata": map[string]any{"title": "saved"}}
	baseline, err := snapshotUpdateData(data)
	if err != nil {
		t.Fatal(err)
	}
	// A submitted hook can use SQL names and modify an additional column.
	data.Set("display_name", "submitted")
	data.Set("other_name", "changed")
	writes, err := updateWriteData(form, baseline, data, map[string]any{"displayName": "edited"})
	if err != nil || writes["displayName"] != "submitted" || writes["otherName"] != "changed" {
		t.Fatalf("submitted writes=%#v, err=%v", writes, err)
	}
	baseline, err = snapshotUpdateData(data)
	if err != nil {
		t.Fatal(err)
	}
	// A saving hook can modify that alias again or mutate a nested object in place.
	data.Set("display_name", "saving")
	data["metadata"].(map[string]any)["title"] = "nested change"
	writes, err = updateWriteData(form, baseline, data, writes)
	if err != nil || writes["displayName"] != "saving" || writes["otherName"] != "changed" || writes["metadata"].(map[string]any)["title"] != "nested change" {
		t.Fatalf("saving writes=%#v, err=%v", writes, err)
	}
}

func TestInlineHydratesFormWithoutTrustingDatabaseLockTokens(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("name", "Name").Required()
	form.Text("status", "Status").Required()
	form.Hidden("updated_at").OptimisticLock()
	p := &runtimeTestPage{form: form}
	record := gdb.Record{"name": gvar.New("saved"), "status": gvar.New("active"), "updated_at": gvar.New("new-token")}
	input, err := updateFormInput(context.Background(), nil, p, record, 1, map[string]any{"name": ""})
	if err != nil {
		t.Fatal(err)
	}
	if input["status"] != "active" {
		t.Fatalf("untouched fields lost: %#v", input)
	}
	if err := validateFormData(context.Background(), p, form, input, 1); err == nil {
		t.Fatal("empty required inline value accepted")
	}
	model := runtimeTestModel(t, func(context.Context, *gdb.HookSelectInput) (gdb.Result, error) {
		t.Fatal("lock validation must fail before SQL")
		return nil, nil
	})
	if _, err := applyOptimisticLocks(context.Background(), p, model, input); err == nil {
		t.Fatal("DB snapshot silently supplied missing client token")
	}
	input, err = updateFormInput(context.Background(), nil, p, record, 1, map[string]any{"name": "changed", "updatedAt": "old-token"})
	if err != nil || input["updatedAt"] != "old-token" {
		t.Fatalf("client token lost: %#v, %v", input, err)
	}
}

func TestInlineRejectsProtectedAndIgnoredColumns(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("name").Readonly()
	form.Hidden("id")
	form.Hidden("version").OptimisticLock()
	for _, name := range []string{"name", "id", "version", "undeclared"} {
		column := pageconfig.NewGrid().Column(name)
		if inlineFormField(form, column) != nil {
			t.Fatalf("protected column %s accepted", name)
		}
	}
}
