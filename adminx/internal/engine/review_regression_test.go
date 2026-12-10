package engine

import (
	"context"
	"encoding/json"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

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

func TestInlineWritesTrackAliasesAndNestedHookChanges(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("display_name")
	form.Text("other_name")
	form.Embeds("metadata")
	data := pageconfig.FormData{"displayName": "edited", "display_name": "edited", "otherName": "saved", "other_name": "saved", "metadata": map[string]any{"title": "saved"}}
	baseline, err := snapshotInlineData(data)
	if err != nil {
		t.Fatal(err)
	}
	// A submitted hook can use SQL names and modify an additional column.
	data.Set("display_name", "submitted")
	data.Set("other_name", "changed")
	writes, err := inlineWriteData(form, baseline, data, map[string]any{"displayName": "edited"})
	if err != nil || writes["displayName"] != "submitted" || writes["otherName"] != "changed" {
		t.Fatalf("submitted writes=%#v, err=%v", writes, err)
	}
	baseline, err = snapshotInlineData(data)
	if err != nil {
		t.Fatal(err)
	}
	// A saving hook can modify that alias again or mutate a nested object in place.
	data.Set("display_name", "saving")
	data["metadata"].(map[string]any)["title"] = "nested change"
	writes, err = inlineWriteData(form, baseline, data, writes)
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
	input, err := inlineFormInput(context.Background(), nil, p, record, 1, map[string]any{"name": ""})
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
	input, err = inlineFormInput(context.Background(), nil, p, record, 1, map[string]any{"name": "changed", "updatedAt": "old-token"})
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
