package pageconfig

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

type Actions struct {
	CreateEnabled      bool
	EditEnabled        bool
	DeleteEnabled      bool
	BatchDeleteEnabled bool
	ExportEnabled      bool
	SearchEnabled      bool
	DetailEnabled      bool
	PageActions        []*Action
	RowActions         []*Action
	BatchActions       []*Action
}

// NewActions 返回默认开启新增、编辑、删除、批量删除、搜索、详情和导出的操作配置。
// 需要关闭某项时，可在返回值上继续链式调用对应开关。
func NewActions() *Actions {
	return &Actions{
		CreateEnabled:      true,
		EditEnabled:        true,
		DeleteEnabled:      true,
		BatchDeleteEnabled: true,
		ExportEnabled:      true,
		SearchEnabled:      true,
		DetailEnabled:      true,
	}
}

func (a *Actions) Create(enabled ...bool) *Actions {
	a.CreateEnabled = actionEnabled(enabled)
	return a
}

func (a *Actions) Edit(enabled ...bool) *Actions {
	a.EditEnabled = actionEnabled(enabled)
	return a
}

func (a *Actions) Delete(enabled ...bool) *Actions {
	a.DeleteEnabled = actionEnabled(enabled)
	return a
}

func (a *Actions) BatchDelete(enabled ...bool) *Actions {
	a.BatchDeleteEnabled = actionEnabled(enabled)
	return a
}

func (a *Actions) Export(enabled ...bool) *Actions {
	a.ExportEnabled = actionEnabled(enabled)
	return a
}

func (a *Actions) Search(enabled ...bool) *Actions {
	a.SearchEnabled = actionEnabled(enabled)
	return a
}

func (a *Actions) Detail(enabled ...bool) *Actions {
	a.DetailEnabled = actionEnabled(enabled)
	return a
}

func actionEnabled(enabled []bool) bool {
	return len(enabled) == 0 || enabled[0]
}

func (a *Actions) Action(name, label string) *Action {
	return a.Page(name, label)
}

func (a *Actions) Page(name, label string) *Action {
	action := NewAction(name, label).Scope(ActionScopePage)
	a.PageActions = append(a.PageActions, action)
	return action
}

// ActionGroup registers actions in their original scope and order.
type ActionGroup struct {
	label    string
	register func(string, string) *Action
}

func (a *Actions) PageGroup(label string) *ActionGroup {
	return &ActionGroup{label, a.Page}
}

func (g *GlobalActions) Group(label string) *ActionGroup {
	return &ActionGroup{label, g.Action}
}

func (g *ActionGroup) Action(name, label string) *Action {
	return g.register(name, label).Group(g.label)
}

func (a *Action) Group(label string) *Action {
	a.GroupValue = label
	return a
}

func (a *Action) Favorite(enabled ...bool) *Action {
	a.FavoriteValue = actionEnabled(enabled)
	return a
}

func (a *Action) Pinned(enabled ...bool) *Action {
	a.PinnedValue = actionEnabled(enabled)
	return a
}

func (a *Actions) RowGroup(label string) *ActionGroup {
	return &ActionGroup{label, a.Row}
}

func (a *Actions) Row(name, label string) *Action {
	action := NewAction(name, label).Scope(ActionScopeRow)
	a.RowActions = append(a.RowActions, action)
	return action
}

func (a *Actions) Batch(name, label string) *Action {
	action := NewAction(name, label).Scope(ActionScopeBatch)
	a.BatchActions = append(a.BatchActions, action)
	return action
}

type Action struct {
	GroupValue       string
	FavoriteValue    bool
	PinnedValue      bool
	Name             string
	Label            string
	ScopeValue       string
	TypeValue        string
	IconValue        string
	AccessRule       *FieldAccess
	ConfirmText      string
	FormValue        *Form
	LinkValue        *ActionLink
	VisibleWhenValue []Condition
	HandlerValue     ActionHandler
}

func NewAction(name, label string) *Action {
	return &Action{Name: name, Label: label}
}

type ActionLink struct {
	Path           string
	Query          map[string]string
	Target         string
	Width          string
	Height         string
	Sandbox        string
	ReferrerPolicy string
}

func (a *Action) Scope(scope string) *Action {
	a.ScopeValue = scope
	return a
}

func (a *Action) Type(actionType string) *Action {
	a.TypeValue = actionType
	return a
}

func (a *Action) Icon(icon string) *Action {
	a.IconValue = icon
	return a
}

// Access 声明按钮的角色或权限规则，显式传入空规则时拒绝执行。
func (a *Action) Access(access FieldAccess) *Action {
	a.AccessRule = &access
	return a
}

func (a *Action) Confirm(text string) *Action {
	a.ConfirmText = text
	return a
}

func (a *Action) Form(form *Form) *Action {
	a.FormValue = form
	return a
}

func (a *Action) Link(path string) *Action {
	a.LinkValue = &ActionLink{Path: path}
	return a
}

func (a *Action) Iframe(path string) *Action {
	a.Link(path)
	a.LinkValue.Target = LinkTargetIframe
	return a
}

func (a *Action) Blank(path string) *Action {
	a.Link(path)
	a.LinkValue.Target = LinkTargetBlank
	return a
}

func (a *Action) Dialog(path string) *Action {
	a.Link(path)
	a.LinkValue.Target = LinkTargetDialog
	return a
}

func (a *Action) LinkTarget(target string) *Action {
	if a.LinkValue == nil {
		a.LinkValue = &ActionLink{}
	}
	a.LinkValue.Target = target
	return a
}

func (a *Action) LinkSize(width, height string) *Action {
	if a.LinkValue == nil {
		a.LinkValue = &ActionLink{}
	}
	a.LinkValue.Width = width
	a.LinkValue.Height = height
	return a
}

func (a *Action) LinkSandbox(sandbox string) *Action {
	if a.LinkValue == nil {
		a.LinkValue = &ActionLink{}
	}
	a.LinkValue.Sandbox = sandbox
	return a
}

func (a *Action) LinkReferrerPolicy(policy string) *Action {
	if a.LinkValue == nil {
		a.LinkValue = &ActionLink{}
	}
	a.LinkValue.ReferrerPolicy = policy
	return a
}

func (a *Action) Query(queryName, rowField string) *Action {
	requireFieldNames(rowField)
	if a.LinkValue == nil {
		a.LinkValue = &ActionLink{}
	}
	if a.LinkValue.Query == nil {
		a.LinkValue.Query = map[string]string{}
	}
	a.LinkValue.Query[queryName] = rowField
	return a
}

const (
	LinkTargetDialog = "dialog"
	LinkTargetIframe = "iframe"
	LinkTargetBlank  = "blank"
)

func (a *Action) VisibleWhen(field, operator string, value any) *Action {
	requireFieldNames(field)
	a.VisibleWhenValue = append(a.VisibleWhenValue, Condition{Field: field, Operator: operator, Value: value})
	return a
}

func (a *Action) Handle(handler ActionHandler) *Action {
	a.HandlerValue = handler
	return a
}

func (a *Action) Handler(handler ActionHandler) *Action {
	a.HandlerValue = handler
	return a
}

func (a *Action) HandlerFunc(handler ActionHandler) *Action {
	a.HandlerValue = handler
	return a
}

type ActionRequest struct {
	Resource string
	Action   string
	Scope    string
	ID       int
	IDs      []int
	Payload  map[string]any
	Filters  map[string]any
	Request  *ghttp.Request
}

type ActionResult struct {
	Message     string        `json:"message"`
	RefreshGrid bool          `json:"refreshGrid"`
	RefreshRow  bool          `json:"refreshRow"`
	CloseModal  bool          `json:"closeModal"`
	Redirect    string        `json:"redirect"`
	Dialog      *ActionDialog `json:"dialog,omitempty"`
}

type ActionDialog struct {
	Title          string             `json:"title"`
	Type           string             `json:"type,omitempty"`
	Summary        []ActionDialogItem `json:"summary,omitempty"`
	Table          *ActionDialogTable `json:"table,omitempty"`
	RefreshOnClose bool               `json:"refreshOnClose"`
}

type ActionDialogItem struct {
	Key   string `json:"key,omitempty"`
	Label string `json:"label"`
	Value any    `json:"value"`
}

type ActionDialogTable struct {
	Columns []ActionDialogColumn `json:"columns"`
	Rows    []map[string]any     `json:"rows"`
}

type ActionDialogColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type ActionHandler func(ctx context.Context, req *ActionRequest) (*ActionResult, error)

// AccessFor 返回按钮的显式规则，或使用资源前缀与按钮名称生成默认权限。
func (a *Action) AccessFor(prefix string) FieldAccess {
	if a.AccessRule != nil {
		return *a.AccessRule
	}
	if prefix == "" {
		return Permission(a.Name)
	}
	return Permission(prefix + ":" + a.Name)
}
