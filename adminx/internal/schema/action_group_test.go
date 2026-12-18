package schema

import (
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

func TestActionGroupSchema(t *testing.T) {
	page := pageconfig.NewActions()
	page.PageGroup("Product").Action("update", "Update").Favorite()
	page.Page("add", "Add").Group("Product").Pinned()
	items := BuildActionSchemas(nil, "", page.PageActions)
	if len(items) != 2 || items[0].Group != "Product" || !items[0].Favorite || !items[1].Pinned || items[1].Group != "Product" {
		t.Fatalf("unexpected page actions: %+v", items)
	}
	page.RowGroup("Stock").Action("adjust", "Adjust").Favorite()
	grid := &pageconfig.Grid{}
	grid.RowGroup("Stock").Action("check", "Check")
	items = BuildActionSchemas(nil, "", append(page.RowActions, grid.RowActions...))
	if len(items) != 2 || !items[0].Favorite {
		t.Fatalf("unexpected row actions: %+v", items)
	}
	for _, item := range items {
		if item.Scope != pageconfig.ActionScopeRow || item.Group != "Stock" {
			t.Fatalf("unexpected row group: %+v", item)
		}
	}
	global := pageconfig.NewGlobalActions()
	global.Group("Tools").Action("refresh", "Refresh").Favorite()
	sealed, err := global.Seal()
	if err != nil {
		t.Fatal(err)
	}
	items = BuildActionSchemas(nil, "", sealed)
	if len(items) != 1 || items[0].Group != "Tools" || items[0].Scope != pageconfig.ActionScopeGlobal || !items[0].Favorite {
		t.Fatalf("unexpected global actions: %+v", items)
	}
}
