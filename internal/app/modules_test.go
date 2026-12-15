package app

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
)

func TestModuleRegistration(t *testing.T) {
	r := newRegistry()
	calls := 0
	register := func(*ghttp.RouterGroup) { calls++ }
	handler := func(context.Context) error { calls++; return nil }

	enabled := r.registerModule("example")
	enabled.API(register)
	enabled.Admin(register)
	builder := enabled.Task("example.run", "example", handler)
	builder.DailyAt("02:30").Timeout(2 * time.Minute)
	disabled := r.registerModule("disabled")
	disabled.API(register)
	disabled.Admin(register)
	disabled.Task("disabled.run", "disabled", handler)
	disabled.Disable()

	modules, actions, err := r.freeze()
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 0 || calls != 0 {
		t.Fatal("registration ran callbacks or added default global actions")
	}
	builder.EveryMinute()
	options := modules.routerOptions(context.Background())
	if !slices.Equal(options.DisabledModules, []string{"disabled"}) {
		t.Fatalf("disabled modules: %v", options.DisabledModules)
	}
	if len(options.API) != 1 || options.API[0].Key != "example" ||
		len(options.Admin) != 1 || options.Admin[0].Key != "example" {
		t.Fatalf("unexpected routes: %+v", options)
	}
	var enabledFound, disabledFound bool
	for _, definition := range modules.tasks() {
		switch definition.Code {
		case "example.run":
			enabledFound = !definition.ModuleDisabled && definition.Cron == "0 30 02 * * *" &&
				definition.MaxRuntime == 2*time.Minute
		case "disabled.run":
			disabledFound = definition.ModuleDisabled
		}
	}
	if !enabledFound || !disabledFound {
		t.Fatal("module task settings or disabled flags missing")
	}
}

func TestRegistryRejectsInvalidDefinitions(t *testing.T) {
	handler := func(context.Context) error { return nil }
	for _, tc := range []struct {
		name     string
		want     string
		register func(*registry)
	}{
		{"empty module", "invalid module key", func(r *registry) { r.registerModule("") }},
		{"invalid module", "invalid module key", func(r *registry) { r.registerModule("a/b") }},
		{"reserved module", "reserved", func(r *registry) { r.registerModule("system") }},
		{"reserved runtime log module", "reserved", func(r *registry) { r.registerModule("runtime-log") }},
		{"duplicate module", "duplicate module", func(r *registry) {
			r.registerModule("shop")
			r.registerModule("shop")
		}},
		{"duplicate task", "duplicate schedule task", func(r *registry) {
			r.registerModule("shop").Task("shop.run", "one", handler)
			r.registerModule("ops").Task("shop.run", "two", handler)
		}},
		{"empty task code", "invalid schedule task code", func(r *registry) {
			r.registerModule("shop").Task("", "empty", handler)
		}},
		{"duplicate action", "duplicate action route", func(r *registry) {
			r.globalActions().Action("sync", "one")
			r.globalActions().Action("sync", "two")
		}},
		{"invalid action", "invalid action route", func(r *registry) {
			r.globalActions().Action("sync/other", "invalid")
		}},
		{"invalid scope", "global scope", func(r *registry) {
			r.globalActions().Action("sync", "invalid").Scope(adminx.ActionScopeRow)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRegistry()
			tc.register(r)
			if _, _, err := r.freeze(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("freeze error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestGlobalActionsIndependentOfModules(t *testing.T) {
	r := newRegistry()
	r.registerModule("disabled").Disable()
	actions := r.globalActions()
	first := actions.Action("refresh", "Refresh").
		Access(adminx.Permission("ops:index:refresh")).
		Confirm("confirm").
		Handler(func(context.Context, *adminx.ActionRequest) (*adminx.ActionResult, error) {
			return &adminx.ActionResult{Message: "done"}, nil
		})
	r.globalActions().Action("sync", "Sync")
	modules, registered, err := r.freeze()
	if err != nil {
		t.Fatal(err)
	}
	first.Confirm("changed")
	if len(registered) != 2 || registered[0].Name != "refresh" ||
		registered[1].Name != "sync" || registered[0].ConfirmText != "confirm" ||
		registered[0].AccessFor("sys:globalAction").Permission != "ops:index:refresh" ||
		registered[0].ScopeValue != adminx.ActionScopeGlobal {
		t.Fatalf("unexpected global actions: %+v", registered)
	}
	previous := businessGlobalActions
	t.Cleanup(func() { businessGlobalActions = previous })
	businessGlobalActions = registered
	options := modules.routerOptions(context.Background())
	if len(options.GlobalActions) != 2 || !slices.Equal(options.DisabledModules, []string{"disabled"}) {
		t.Fatalf("unexpected routing options: %+v", options)
	}
	result, err := options.GlobalActions[0].HandlerValue(context.Background(), &adminx.ActionRequest{})
	if err != nil || result == nil || result.Message != "done" {
		t.Fatalf("action handler: %v, %v", result, err)
	}
}

func TestRegistryRejectsRegistrationAfterFreeze(t *testing.T) {
	r := newRegistry()
	module := r.registerModule("shop")
	actions := r.globalActions()
	if _, _, err := r.freeze(); err != nil {
		t.Fatal(err)
	}
	for _, call := range []func(){
		func() { r.registerModule("late") },
		func() { r.globalActions() },
		func() { module.Disable() },
		func() { module.Task("late.run", "late", func(context.Context) error { return nil }) },
		func() { actions.Action("late", "late") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("late registration accepted")
				}
			}()
			call()
		}()
	}
	if _, _, err := r.freeze(); err == nil {
		t.Fatal("registry allowed a second startup")
	}
}
