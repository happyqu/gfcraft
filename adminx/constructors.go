package adminx

import (
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

func NewBasePage(key string) BasePage { return pageconfig.NewBasePage(key) }

func NewActions() *Actions { return pageconfig.NewActions() }

func GlobalAction(name, label string) *Action { return pageconfig.GlobalAction(name, label) }

func NewGlobalActions() *GlobalActions { return pageconfig.NewGlobalActions() }

func NewGrid() *Grid { return pageconfig.NewGrid() }

func NewFilter() *Filter { return pageconfig.NewFilter() }

func NewForm() *Form { return pageconfig.NewForm() }

func NewDetail() *Detail { return pageconfig.NewDetail() }

func NewDetailFromGridAndForm(grid *Grid, form *Form) *Detail {
	return pageconfig.NewDetailFromGridAndForm(grid, form)
}

func NewExport() *Export { return pageconfig.NewExport() }

func NewQuery(dao any) *Query { return pageconfig.NewQuery(dao) }

func NewRelations() *Relations { return pageconfig.NewRelations() }

func NewHooks() *Hooks { return pageconfig.NewHooks() }

func OptionItems(items ...any) Options { return pageconfig.OptionItems(items...) }

func Bool(value bool) *bool { return pageconfig.Bool(value) }

// Permission 使用和 Action 一样的后台权限码。
func Permission(code string) FieldAccess { return pageconfig.Permission(code) }

// Roles 允许任意一个指定的启用后台角色。
func Roles(roleCodes ...string) FieldAccess { return pageconfig.Roles(roleCodes...) }
