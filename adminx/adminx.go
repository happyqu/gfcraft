// Package adminx 是配置型后台页面的稳定公共入口。
//
// 本包只暴露页面开发直接使用的配置模型、回调结果和挂载入口；schema、
// 执行、HTTP 和字段 builder 实现均位于 internal 子包中。
package adminx

import (
	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

type (
	Page           = pageconfig.Page
	BasePage       = pageconfig.BasePage
	AdminFormPage  = pageconfig.AdminFormPage
	FormLoadPage   = pageconfig.FormLoadPage
	FormSubmitPage = pageconfig.FormSubmitPage

	Grid          = pageconfig.Grid
	GridColumn    = pageconfig.GridColumn
	Filter        = pageconfig.Filter
	Form          = pageconfig.Form
	FormTip       = pageconfig.FormTip
	Detail        = pageconfig.Detail
	Actions       = pageconfig.Actions
	Action        = pageconfig.Action
	ActionGroup   = pageconfig.ActionGroup
	GlobalActions = pageconfig.GlobalActions
	Export        = pageconfig.Export
	Query         = pageconfig.Query
	Relations     = pageconfig.Relations
	Hooks         = pageconfig.Hooks

	ActionRequest      = pageconfig.ActionRequest
	ActionResult       = pageconfig.ActionResult
	ActionDialog       = pageconfig.ActionDialog
	ActionDialogItem   = pageconfig.ActionDialogItem
	ActionDialogTable  = pageconfig.ActionDialogTable
	ActionDialogColumn = pageconfig.ActionDialogColumn
	ExportRequest      = pageconfig.ExportRequest
	ExportResult       = pageconfig.ExportResult
	ModelScope         = pageconfig.ModelScope
	FormData           = pageconfig.FormData
	FormResult         = pageconfig.FormResult
	ModelData          = pageconfig.ModelData
	Options            = pageconfig.Options
	Row                = pageconfig.Row
	Rows               = pageconfig.Rows
	FieldAccess        = pageconfig.FieldAccess
	EmbeddedField      = fields.EmbeddedField
	EmbeddedFields     = fields.EmbeddedFields
	TableColumn        = fields.TableColumn
	TableColumns       = fields.TableColumns
)

const (
	ActionScopePage   = pageconfig.ActionScopePage
	ActionScopeRow    = pageconfig.ActionScopeRow
	ActionScopeBatch  = pageconfig.ActionScopeBatch
	ActionScopeGlobal = pageconfig.ActionScopeGlobal
	ModelRead         = pageconfig.ModelRead
	ModelWrite        = pageconfig.ModelWrite
)
