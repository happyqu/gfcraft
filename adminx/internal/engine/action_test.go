package engine

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

type actionFormBoundaryPage struct {
	form      *pageconfig.Form
	submitted pageconfig.FormData
}

func (p *actionFormBoundaryPage) Key() string            { return "test:media" }
func (p *actionFormBoundaryPage) Title() string          { return "test" }
func (p *actionFormBoundaryPage) Permission() string     { return "test:form" }
func (p *actionFormBoundaryPage) Form() *pageconfig.Form { return p.form }
func (p *actionFormBoundaryPage) SubmitForm(ctx context.Context, data pageconfig.FormData) (*pageconfig.FormResult, error) {
	p.submitted = data
	return &pageconfig.FormResult{Message: "saved"}, nil
}

func TestActionFormsValidateBeforeHandlers(t *testing.T) {
	ctx := context.Background()
	form := pageconfig.NewForm()
	form.Text("reason").Required().Regex("^ok$", "bad reason")
	form.Text("fixed").Readonly()
	form.Text("locked").Disabled()
	var received map[string]any
	action := pageconfig.NewActions().Row("probe", "probe").Form(form).Handler(func(ctx context.Context, req *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
		received = req.Payload
		return &pageconfig.ActionResult{Message: "done"}, nil
	})
	for _, payload := range []map[string]any{{}, {"reason": "bad"}} {
		if _, err := ExecuteAction(ctx, action, pageconfig.ActionRequest{Resource: "probe", Payload: payload}); err == nil {
			t.Fatal("invalid form reached handler")
		}
	}
	if received != nil {
		t.Fatal("handler called for invalid form")
	}
	payload := map[string]any{"reason": "ok", "fixed": "forged", "locked": "forged"}
	if _, err := ExecuteAction(ctx, action, pageconfig.ActionRequest{Resource: "probe", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(received, map[string]any{"reason": "ok"}) {
		t.Fatalf("unclean payload=%#v", received)
	}
	if payload["fixed"] != "forged" {
		t.Fatal("caller payload mutated")
	}
	failure := errors.New("custom validation failed")
	form.Validator(func(ctx context.Context, data pageconfig.FormData) error { return failure })
	if _, err := ExecuteAction(ctx, action, pageconfig.ActionRequest{Resource: "probe", Payload: payload}); !errors.Is(err, failure) {
		t.Fatalf("validator error=%v", err)
	}
}

func TestPureFormAndActionsValidateNestedFields(t *testing.T) {
	ctx := context.Background()
	form := pageconfig.NewForm()
	form.Embeds("settings").Fields(func(f *fields.EmbeddedFields) {
		f.Text("name").Required()
	})
	form.Table("rows").Columns(func(c *fields.TableColumns) {
		c.Text("title")
	}).Min(1).Max(2)
	form.HasMany("children").Table("children").ForeignKey("parent_id").Fields(func(f *fields.EmbeddedFields) {
		f.Text("name").Required()
	})
	valid := map[string]any{"settings": map[string]any{"name": "yes"}, "rows": []any{map[string]any{"title": "row"}}, "children": []any{map[string]any{"id": 7, "name": "child"}}}
	for _, invalid := range []map[string]any{
		{"settings": map[string]any{}},
		{"settings": map[string]any{"other": "value"}},
		{"rows": []any{}},
		{"rows": []any{"invalid row"}},
		{"rows": []any{map[string]any{"title": "a"}, map[string]any{"title": "b"}, map[string]any{"title": "c"}}},
		{"children": []any{map[string]any{"id": 7}}},
	} {
		p := &actionFormBoundaryPage{form: form}
		if _, err := SubmitForm(ctx, p, invalid); err == nil || p.submitted != nil {
			t.Fatalf("invalid nested form reached submit: %#v", invalid)
		}
		called := false
		action := pageconfig.NewActions().Row("nested", "nested").Form(form).Handler(func(context.Context, *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
			called = true
			return nil, nil
		})
		if _, err := ExecuteAction(ctx, action, pageconfig.ActionRequest{Resource: "probe", Payload: invalid}); err == nil || called {
			t.Fatalf("invalid nested form reached action: %#v", invalid)
		}
	}
	p := &actionFormBoundaryPage{form: form}
	if _, err := SubmitForm(ctx, p, valid); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(map[string]any(p.submitted), valid) {
		t.Fatalf("valid payload changed: %#v", p.submitted)
	}
}

func TestBoundActionCannotSwitchScopeOrHandler(t *testing.T) {
	called := false
	action := pageconfig.NewAction("approve", "Approve").Scope(pageconfig.ActionScopeRow).Handle(func(ctx context.Context, req *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
		called = true
		if req.Action != "approve" || req.Scope != pageconfig.ActionScopeRow {
			t.Fatalf("untrusted action identity: %#v", req)
		}
		return &pageconfig.ActionResult{Message: "ok"}, nil
	})
	if _, err := ExecuteAction(context.Background(), action, pageconfig.ActionRequest{Resource: "test", Scope: pageconfig.ActionScopeBatch}); err == nil || called {
		t.Fatal("mismatched scope must not execute the bound handler")
	}
	if _, err := ExecuteAction(context.Background(), action, pageconfig.ActionRequest{Resource: "test", Action: "other"}); err != nil || !called {
		t.Fatal(err)
	}
}

func TestExecuteBoundGlobalAction(t *testing.T) {
	action := pageconfig.GlobalAction("clearCache", "清缓存").Handler(func(_ context.Context, req *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
		if req.Resource != pageconfig.GlobalActionPermissionPrefix {
			t.Fatalf("resource = %q, want %q", req.Resource, pageconfig.GlobalActionPermissionPrefix)
		}
		if req.Payload["scope"] != "all" {
			t.Fatalf("payload scope = %#v, want all", req.Payload["scope"])
		}
		return &pageconfig.ActionResult{Message: "OK"}, nil
	})
	result, err := ExecuteAction(context.Background(), action, pageconfig.ActionRequest{
		Resource: pageconfig.GlobalActionPermissionPrefix,
		Scope:    pageconfig.ActionScopeGlobal,
		Payload:  map[string]any{"scope": "all"},
	})
	if err != nil || result == nil || result.Message != "OK" {
		t.Fatalf("ExecuteAction() = %#v, %v", result, err)
	}
}

func TestActionRejectsCamelCaseBeforeHandler(t *testing.T) {
	for _, withForm := range []bool{false, true} {
		called := false
		action := pageconfig.NewAction("probe", "Probe").Handler(func(ctx context.Context, req *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
			called = true
			return &pageconfig.ActionResult{}, nil
		})
		if withForm {
			configured := pageconfig.NewForm()
			configured.Text("member_id")
			action.Form(configured)
		}
		if _, err := ExecuteAction(context.Background(), action, pageconfig.ActionRequest{Payload: map[string]any{"memberId": 1}}); err == nil || called {
			t.Fatalf("invalid field reached handler: withForm=%t", withForm)
		}
		if _, err := ExecuteAction(context.Background(), action, pageconfig.ActionRequest{Payload: map[string]any{"member_id": 1, "custom_note": "valid"}}); err != nil || !called {
			t.Fatalf("valid fields rejected: %v", err)
		}
	}
}
