package app

import (
	"context"
	"slices"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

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
