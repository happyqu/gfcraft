package schema

import "github.com/happyqu/gfcraft/adminx/internal/pageconfig"

// Schema 是前端通用资源页面消费的完整页面元数据。
type Schema struct {
	Key              string        `json:"key"`
	Title            string        `json:"title"`
	Permission       string        `json:"permission"`
	PageType         string        `json:"pageType,omitempty"`
	FieldPermissions bool          `json:"fieldPermissions,omitempty"`
	Table            string        `json:"table"`
	Actions          ActionsSchema `json:"actions"`
	Grid             GridSchema    `json:"grid"`
	Filter           FilterSchema  `json:"filter"`
	Form             FormSchema    `json:"form"`
	Detail           DetailSchema  `json:"detail"`
	Export           ExportSchema  `json:"export"`
}

type ActionsSchema struct {
	Create      bool `json:"create"`
	Edit        bool `json:"edit"`
	Delete      bool `json:"delete"`
	BatchDelete bool `json:"batchDelete"`
	Export      bool `json:"export"`
	Search      bool `json:"search"`
	Detail      bool `json:"detail"`
}

type TrashSchema struct {
	ForceDelete bool `json:"forceDelete,omitempty"`
	Enabled     bool `json:"enabled"`
	Restore     bool `json:"restore,omitempty"`
}

type GridSchema struct {
	Trash          *TrashSchema       `json:"trash,omitempty"`
	Columns        []ColumnSchema     `json:"columns"`
	HeaderActions  []ActionSchema     `json:"headerActions"`
	RowActions     []ActionSchema     `json:"rowActions"`
	BatchActions   []ActionSchema     `json:"batchActions"`
	Header         *GridSectionSchema `json:"header,omitempty"`
	Footer         *GridSectionSchema `json:"footer,omitempty"`
	QuickSearch    []string           `json:"quickSearch"`
	DefaultSortBy  string             `json:"defaultSortBy,omitempty"`
	DefaultSortDir string             `json:"defaultSortDir,omitempty"`
	PageSize       int                `json:"pageSize"`
	PageSizes      []int              `json:"pageSizes"`
	OperationFixed bool               `json:"operationFixed"`
}

type FilterSchema struct {
	Fields   []FilterFieldSchema `json:"fields"`
	Scopes   []FilterScopeSchema `json:"scopes"`
	Expanded bool                `json:"expanded"`
	Columns  int                 `json:"columns"`
}

type FilterScopeSchema struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

type FormSchema struct {
	Fields  []FormFieldSchema   `json:"fields"`
	Tips    []FormTipSchema     `json:"tips,omitempty"`
	Layout  *FormLayoutSchema   `json:"layout,omitempty"`
	View    *ExternalViewSchema `json:"view,omitempty"`
	Ignored []string            `json:"ignored,omitempty"`
	Confirm string              `json:"confirm,omitempty"`
	Tools   FormToolsSchema     `json:"tools"`
	Footer  FormFooterSchema    `json:"footer"`
}

type FormTipSchema struct {
	ID          string                 `json:"id"`
	Position    string                 `json:"position,omitempty"`
	Field       string                 `json:"field,omitempty"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title,omitempty"`
	Content     string                 `json:"content"`
	Closable    bool                   `json:"closable,omitempty"`
	ShowIcon    bool                   `json:"showIcon,omitempty"`
	VisibleWhen []pageconfig.Condition `json:"visibleWhen,omitempty"`
}

type DetailSchema struct {
	Fields []FieldSchema       `json:"fields"`
	View   *ExternalViewSchema `json:"view,omitempty"`
}

type ExportSchema struct {
	Enabled      bool          `json:"enabled"`
	Filename     string        `json:"filename,omitempty"`
	Columns      []FieldSchema `json:"columns"`
	Custom       bool          `json:"custom"`
	SelectedRows bool          `json:"selectedRows"`
}

type GridSectionSchema struct {
	Content string `json:"content"`
	Html    bool   `json:"html"`
}

type ColumnSchema struct {
	FieldSchema
	Sortable   bool   `json:"sortable"`
	Editable   bool   `json:"editable"`
	Exportable bool   `json:"exportable"`
	Hidden     bool   `json:"hidden,omitempty"`
	OnDemand   bool   `json:"onDemand,omitempty"`
	Width      int    `json:"width,omitempty"`
	MinWidth   int    `json:"minWidth,omitempty"`
	AutoWidth  bool   `json:"autoWidth,omitempty"`
	Fixed      string `json:"fixed,omitempty"`
	From       string `json:"from,omitempty"`
	Resolved   bool   `json:"resolved"`
}

type FilterFieldSchema struct {
	FieldSchema
	Operator string `json:"operator"`
	Custom   bool   `json:"custom"`
}

type FormFieldSchema struct {
	FieldSchema
	UniqueName     bool `json:"uniqueName"`
	UniqueValue    bool `json:"uniqueValue"`
	OptimisticLock bool `json:"optimisticLock"`
	Removable      bool `json:"removable"`
	WriteDenied    bool `json:"writeDenied,omitempty"`
}

type FormLayoutSchema struct {
	Type         string             `json:"type"`
	Columns      int                `json:"columns,omitempty"`
	Groups       []FormGroupSchema  `json:"groups,omitempty"`
	ColumnGroups []FormColumnSchema `json:"columnGroups,omitempty"`
}

type FormGroupSchema struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Fields      []string `json:"fields"`
}

type FormColumnSchema struct {
	Span   int      `json:"span"`
	Fields []string `json:"fields"`
}

type FieldSchema struct {
	Field        string                 `json:"field"`
	Label        string                 `json:"label"`
	Column       string                 `json:"column,omitempty"`
	Alias        string                 `json:"alias,omitempty"`
	Type         string                 `json:"type"`
	ValueType    string                 `json:"valueType,omitempty"`
	Component    string                 `json:"component,omitempty"`
	Options      pageconfig.Options     `json:"options,omitempty"`
	Rules        []pageconfig.Rule      `json:"rules,omitempty"`
	Default      any                    `json:"default"`
	Placeholder  string                 `json:"placeholder,omitempty"`
	Help         string                 `json:"help,omitempty"`
	Props        map[string]any         `json:"props,omitempty"`
	VisibleWhen  []pageconfig.Condition `json:"visibleWhen,omitempty"`
	DisabledWhen []pageconfig.Condition `json:"disabledWhen,omitempty"`
	Readonly     bool                   `json:"readonly"`
	Disabled     bool                   `json:"disabled"`
	Required     bool                   `json:"required"`
}

type ActionSchema struct {
	Group       string                 `json:"group,omitempty"`
	Favorite    bool                   `json:"favorite,omitempty"`
	Pinned      bool                   `json:"pinned,omitempty"`
	Name        string                 `json:"name"`
	Label       string                 `json:"label"`
	Scope       string                 `json:"scope"`
	Type        string                 `json:"type,omitempty"`
	Icon        string                 `json:"icon,omitempty"`
	Confirm     string                 `json:"confirm,omitempty"`
	Form        *FormSchema            `json:"form,omitempty"`
	Link        *LinkSchema            `json:"link,omitempty"`
	VisibleWhen []pageconfig.Condition `json:"visibleWhen,omitempty"`
}

type LinkSchema struct {
	Path           string            `json:"path"`
	Query          map[string]string `json:"query,omitempty"`
	Target         string            `json:"target,omitempty"`
	Width          string            `json:"width,omitempty"`
	Height         string            `json:"height,omitempty"`
	Sandbox        string            `json:"sandbox,omitempty"`
	ReferrerPolicy string            `json:"referrerPolicy,omitempty"`
}

type ExternalViewSchema struct {
	Path           string            `json:"path"`
	Query          map[string]string `json:"query,omitempty"`
	Target         string            `json:"target,omitempty"`
	Width          string            `json:"width,omitempty"`
	Height         string            `json:"height,omitempty"`
	Sandbox        string            `json:"sandbox,omitempty"`
	ReferrerPolicy string            `json:"referrerPolicy,omitempty"`
}

type FormToolsSchema struct {
	ListDisabled   bool `json:"listDisabled"`
	DeleteDisabled bool `json:"deleteDisabled"`
	ViewDisabled   bool `json:"viewDisabled"`
}

type FormFooterSchema struct {
	ResetDisabled  bool `json:"resetDisabled"`
	SubmitDisabled bool `json:"submitDisabled"`
}
