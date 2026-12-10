package app

import (
	"context"
	"slices"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/schedule/task"
)

func TestModuleRegistration(t *testing.T) {
	previous := businessModules
	t.Cleanup(func() { businessModules = previous })
	register := func(*ghttp.RouterGroup) {}
	handler := func(context.Context) error { return nil }
	modules := []Module{
		{Key: "example", API: register, Admin: register, Tasks: func() []task.Task {
			return task.BuildAll(task.New("example.run", "example", handler))
		}},
		{Key: "disabled", Disabled: true, API: register, Admin: register, Tasks: func() []task.Task {
			return task.BuildAll(task.New("disabled.run", "disabled", handler))
		}},
	}
	if err := ConfigureModules(modules); err != nil {
		t.Fatal(err)
	}
	modules[0].Key = "changed"
	options := businessModules.routerOptions(context.Background())
	if !slices.Equal(options.DisabledModules, []string{"disabled"}) {
		t.Fatalf("disabled modules: %v", options.DisabledModules)
	}
	if len(options.API) != 1 || options.API[0].Key != "example" || len(options.Admin) != 1 || options.Admin[0].Key != "example" {
		t.Fatalf("unexpected routes: %+v", options)
	}
	var enabled, disabled bool
	for _, definition := range KnownTasks() {
		switch definition.Code {
		case "example.run":
			enabled = !definition.ModuleDisabled
		case "disabled.run":
			disabled = definition.ModuleDisabled
		}
	}
	if !enabled || !disabled {
		t.Fatal("module tasks or disabled flags missing")
	}
}

func TestInvalidModules(t *testing.T) {
	previous := businessModules
	t.Cleanup(func() { businessModules = previous })
	for _, modules := range [][]Module{
		{{Key: ""}},
		{{Key: "a/b"}},
		{{Key: "system"}},
		{{Key: "adminx"}},
		{{Key: "same"}, {Key: "same"}},
	} {
		if err := ConfigureModules(modules); err == nil {
			t.Fatalf("accepted invalid modules: %+v", modules)
		}
	}
}

func TestModuleGlobalActions(t *testing.T) {
	ctx := context.Background()
	if got := (moduleCatalog{}).routerOptions(ctx).GlobalActions; len(got) != 0 {
		t.Fatalf("framework registered default global actions: %v", got)
	}

	calls := 0
	first := adminx.GlobalAction("ops-refresh", "刷新索引").
		Access(adminx.Permission("ops:index:refresh")).
		Confirm("确认刷新？").
		Handler(func(context.Context, *adminx.ActionRequest) (*adminx.ActionResult, error) {
			return &adminx.ActionResult{Message: "done"}, nil
		})
	second := adminx.GlobalAction("reports-sync", "同步报表").
		Access(adminx.Permission("reports:sync"))
	modules := moduleCatalog{
		{Key: "ops", GlobalActions: func() []*adminx.Action {
			calls++
			return []*adminx.Action{first}
		}},
		{Key: "disabled", Disabled: true, GlobalActions: func() []*adminx.Action {
			t.Fatal("disabled module's global actions were built")
			return nil
		}},
		{Key: "reports", GlobalActions: func() []*adminx.Action {
			calls++
			return []*adminx.Action{second}
		}},
		{Key: "empty"},
	}
	options := modules.routerOptions(ctx)
	if calls != 2 || !slices.Equal(options.GlobalActions, []*adminx.Action{first, second}) {
		t.Fatalf("unexpected global actions: %v, builders called %d times", options.GlobalActions, calls)
	}
	if !slices.Equal(options.DisabledModules, []string{"disabled"}) {
		t.Fatalf("disabled modules: %v", options.DisabledModules)
	}
	action := options.GlobalActions[0]
	if action.ScopeValue != adminx.ActionScopeGlobal ||
		action.AccessFor("sys:globalAction").Permission != "ops:index:refresh" ||
		action.ConfirmText != "确认刷新？" {
		t.Fatal("action configuration was not preserved")
	}
	result, err := action.HandlerValue(ctx, &adminx.ActionRequest{})
	if err != nil || result == nil || result.Message != "done" {
		t.Fatalf("business action handler result: %v, %v", result, err)
	}
}
