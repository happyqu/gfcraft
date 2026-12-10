package engine

import (
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/v2/errors/gerror"
)

// requirePageCapability is used at execution boundaries, so direct calls and
// HTTP routes obey the same page configuration in addition to RBAC.
func requirePageCapability(page pageconfig.Page, operation string) error {
	actions := pageconfig.PageActions(page)
	if actions == nil {
		actions = pageconfig.NewActions()
	}
	var enabled bool
	switch operation {
	case "Create":
		enabled = actions.CreateEnabled
	case "Update":
		enabled = actions.EditEnabled
	case "delete":
		enabled = actions.DeleteEnabled
	case "batchDelete":
		enabled = actions.BatchDeleteEnabled
	case "detail":
		// Editing needs the same record endpoint even when viewing is disabled.
		enabled = actions.DetailEnabled || actions.EditEnabled
	case "export":
		enabled = actions.ExportEnabled
	}
	if !enabled {
		return gerror.New("页面未启用该操作")
	}
	return nil
}
