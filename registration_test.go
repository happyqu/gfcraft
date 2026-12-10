package gfcraft_test

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft"
	"github.com/happyqu/gfcraft/adminx"
)

// Compile the public registration contract from an external package.
// Examples have no Output directive: they are not executed against global state.
func ExampleRegisterModule() {
	module := gfcraft.RegisterModule("example")
	module.API(func(group *ghttp.RouterGroup) {})
	module.Admin(func(group *ghttp.RouterGroup) {})
	module.Task("example.run", "Example", func(context.Context) error {
		return nil
	}).EveryFiveMinutes()
}

func ExampleGlobalActions() {
	actions := gfcraft.GlobalActions()
	actions.Action("sync", "Sync").
		Icon("Refresh").
		Access(adminx.Permission("ops:sync")).
		Handler(func(context.Context, *adminx.ActionRequest) (*adminx.ActionResult, error) {
			return &adminx.ActionResult{Message: "done"}, nil
		})
}
