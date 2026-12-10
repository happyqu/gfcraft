package engine

import (
	"context"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
)

func TestFormAndActionHandlersReceiveUploadResource(t *testing.T) {
	form := pageconfig.NewForm()
	form.Validator(func(ctx context.Context, _ pageconfig.FormData) error {
		prefix, err := upload.ResourcePrefix(ctx)
		if err != nil || prefix != "upload/resources/test/media" {
			t.Fatalf("form resource not propagated: %q, %v", prefix, err)
		}
		return nil
	})
	p := &actionFormBoundaryPage{form: form}
	if _, err := SubmitForm(context.Background(), p, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	called := false
	action := pageconfig.NewActions().Row("probe", "probe").Form(form).Handler(func(ctx context.Context, _ *pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
		called = true
		prefix, err := upload.ResourcePrefix(ctx)
		if err != nil || prefix != "upload/resources/test/media" {
			t.Fatalf("action resource not propagated: %q, %v", prefix, err)
		}
		return nil, nil
	})
	if _, err := ExecuteAction(context.Background(), action, pageconfig.ActionRequest{Resource: "test:media"}); err != nil || !called {
		t.Fatalf("action: called=%v, error=%v", called, err)
	}
}
