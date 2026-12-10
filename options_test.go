package gfcraft

import (
	"slices"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/schedule/task"
)

func TestFunctionalModuleOptions(t *testing.T) {
	apiCalls, adminCalls, taskCalls, actionCalls := 0, 0, 0, 0
	module := NewModule("ops",
		WithAPI(func(*ghttp.RouterGroup) { apiCalls++ }),
		WithAdmin(func(*ghttp.RouterGroup) { adminCalls++ }),
		WithTasks(func() []task.Task { taskCalls++; return nil }),
		WithGlobalActions(func() []*adminx.Action {
			actionCalls++
			return []*adminx.Action{adminx.GlobalAction("refresh", "Refresh")}
		}),
		WithDisabled(true),
		nil,
	)
	if module.Key != "ops" || !module.Disabled || module.API == nil ||
		module.Admin == nil || module.Tasks == nil || module.GlobalActions == nil {
		t.Fatalf("module options not applied: %+v", module)
	}
	if apiCalls+adminCalls+taskCalls+actionCalls != 0 {
		t.Fatal("module construction executed a registration callback")
	}
	module.API(nil)
	module.Admin(nil)
	module.Tasks()
	actions := module.GlobalActions()
	if apiCalls != 1 || adminCalls != 1 || taskCalls != 1 || actionCalls != 1 ||
		len(actions) != 1 || actions[0].Name != "refresh" {
		t.Fatal("registration callbacks not preserved")
	}
	if NewModule("enabled").Disabled {
		t.Fatal("modules should be enabled by default")
	}
}

func TestRunOptionsComposition(t *testing.T) {
	if len(resolveOptions().Modules) != 0 {
		t.Fatal("default options registered modules")
	}

	group := []Module{NewModule("shop"), NewModule("reports")}
	option := WithModules(group...)
	group[0].Key = "modified"

	options := resolveOptions(
		Options{Modules: []Module{{Key: "legacy"}}},
		option,
		nil,
		WithModule("ops", WithDisabled(true)),
		WithModules(NewModule("members")),
	)
	var keys []string
	for _, module := range options.Modules {
		keys = append(keys, module.Key)
	}
	if !slices.Equal(keys, []string{"legacy", "shop", "reports", "ops", "members"}) {
		t.Fatalf("module order = %v", keys)
	}
	if !options.Modules[3].Disabled {
		t.Fatal("module option lost")
	}
}
