package pageconfig

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
)

const (
	ActionScopePage  = "page"
	ActionScopeRow   = "row"
	ActionScopeBatch = "batch"
)

// Grid 描述表格列、行操作、批量操作和列表工具。
type Grid struct {
	ForceDeleteEnabled bool
	ForceDeleteRules   []FieldAccess
	TrashEnabled       bool
	TrashRules         []FieldAccess
	RestoreEnabled     bool
	RestoreRules       []FieldAccess
	Columns            []*GridColumn
	RowActions         []*Action
	BatchActions       []*Action
	Resolvers          []BatchResolver
	HeaderValue        *GridSection
	FooterValue        *GridSection
	QuickSearch        []string
	DefaultSortBy      string
	DefaultSortDir     string
	PageSize           int
	PageSizes          []int
	DeferredPageValue  bool
	operationFixed     bool // 操作栏是否冻结在右侧，默认 true（冻结）
}

// WithTrashed 开启逻辑删除查询。可选权限规则满足任意一个即可。
func (g *Grid) WithTrashed(rules ...FieldAccess) *Grid {
	g.TrashEnabled, g.TrashRules = true, rules
	return g
}

// WithRestore 要求可查看已删除数据。未指定规则时使用页面修改权限。
func (g *Grid) WithRestore(rules ...FieldAccess) *Grid {
	g.RestoreEnabled, g.RestoreRules = true, rules
	return g
}

// WithForceDelete 允许彻底删除已逻辑删除的记录。额外规则在删除权限基础上生效。
func (g *Grid) WithForceDelete(rules ...FieldAccess) *Grid {
	g.ForceDeleteEnabled, g.ForceDeleteRules = true, rules
	return g
}

func NewGrid() *Grid {
	return &Grid{
		PageSize:       20,
		PageSizes:      []int{10, 20, 50, 100},
		operationFixed: true,
	}
}

func (g *Grid) Column(name string, label ...string) *GridColumn {
	column := &GridColumn{Field: newField(name, label...), ExportableValue: true}
	if strings.EqualFold(name, "id") {
		column.AutoWidth().Sortable()
	}
	g.Columns = append(g.Columns, column)
	return column
}

func (g *Grid) RowGroup(label string) *ActionGroup {
	return &ActionGroup{label, g.RowAction}
}

func (g *Grid) RowAction(name, label string) *Action {
	action := NewAction(name, label).Scope(ActionScopeRow)
	g.RowActions = append(g.RowActions, action)
	return action
}

func (g *Grid) BatchAction(name, label string) *Action {
	action := NewAction(name, label).Scope(ActionScopeBatch)
	g.BatchActions = append(g.BatchActions, action)
	return action
}

func (g *Grid) Resolver(field string, handler BatchResolverFunc) *Grid {
	requireFieldNames(field)
	g.Resolvers = append(g.Resolvers, BatchResolver{Field: field, Handler: handler})
	return g
}

func (g *Grid) Search(fields ...string) *Grid {
	requireFieldNames(fields...)
	g.QuickSearch = append(g.QuickSearch, fields...)
	return g
}

func (g *Grid) DefaultSort(field, direction string) *Grid {
	if field != "" {
		requireFieldNames(field)
	}
	g.DefaultSortBy = field
	g.DefaultSortDir = direction
	return g
}

func (g *Grid) Paginate(pageSize int) *Grid {
	g.PageSize = pageSize
	return g
}

// DeferredPagination 为大表的 ID 排序启用两阶段分页；复杂查询自动回退。
func (g *Grid) DeferredPagination() *Grid {
	g.DeferredPageValue = true
	return g
}

func (g *Grid) PerPages(pageSizes ...int) *Grid {
	g.PageSizes = pageSizes
	return g
}

func (g *Grid) Header(content string) *Grid {
	g.HeaderValue = &GridSection{Content: content}
	return g
}

func (g *Grid) HeaderHtml(content string) *Grid {
	g.HeaderValue = &GridSection{Content: content, Html: true}
	return g
}

func (g *Grid) HeaderUsing(handler GridSectionHandlerFunc) *Grid {
	g.HeaderValue = &GridSection{Handler: handler}
	return g
}

func (g *Grid) HeaderHtmlUsing(handler GridSectionHandlerFunc) *Grid {
	g.HeaderValue = &GridSection{Html: true, Handler: handler}
	return g
}

func (g *Grid) Footer(content string) *Grid {
	g.FooterValue = &GridSection{Content: content}
	return g
}

func (g *Grid) FooterHtml(content string) *Grid {
	g.FooterValue = &GridSection{Content: content, Html: true}
	return g
}

func (g *Grid) FooterUsing(handler GridSectionHandlerFunc) *Grid {
	g.FooterValue = &GridSection{Handler: handler}
	return g
}

func (g *Grid) FooterHtmlUsing(handler GridSectionHandlerFunc) *Grid {
	g.FooterValue = &GridSection{Html: true, Handler: handler}
	return g
}

// OperationFixed 设置操作栏是否冻结在右侧，默认 true。
func (g *Grid) OperationFixed(fixed bool) *Grid {
	g.operationFixed = fixed
	return g
}

// IsOperationFixed 返回操作栏是否固定在右侧。
func (g *Grid) IsOperationFixed() bool {
	return g.operationFixed
}

// GridSection 描述列表表格上方或下方的自定义内容。
type GridSection struct {
	Content string
	Html    bool
	Handler GridSectionHandlerFunc
}

// GridSectionHandlerFunc 根据当前筛选后的查询构建 header/footer 内容。
type GridSectionHandlerFunc func(ctx context.Context, query *gdb.Model) (string, error)

type GridColumn struct {
	Field
	SortableValue   bool
	EditableValue   bool
	ExportableValue bool
	HiddenValue     bool
	OnDemandValue   bool
	WidthValue      int
	MinWidthValue   int
	AutoWidthValue  bool
	FixedValue      string
	FromColumn      string
	Resolver        RowResolverFunc
}

func (c *GridColumn) SortableColumn() *GridColumn {
	c.SortableValue = true
	return c
}

func (c *GridColumn) SortableField() *GridColumn {
	c.SortableValue = true
	return c
}

func (c *GridColumn) SortableBy() *GridColumn {
	c.SortableValue = true
	return c
}

func (c *GridColumn) SortableOn() *GridColumn {
	c.SortableValue = true
	return c
}

func (c *GridColumn) Sortable() *GridColumn {
	c.SortableValue = true
	return c
}

func (c *GridColumn) EditableColumn() *GridColumn {
	c.EditableValue = true
	return c
}

func (c *GridColumn) Editable(formType ...string) *GridColumn {
	c.EditableValue = true
	if len(formType) > 0 && formType[0] != "" {
		c.setType(formType[0])
	}
	return c
}

func (c *GridColumn) EditableAs(formType string) *GridColumn {
	c.EditableValue = true
	c.setType(formType)
	return c
}

func (c *GridColumn) EditableText() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnText)
	return c
}

func (c *GridColumn) EditablePassword() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnPassword)
	return c
}

func (c *GridColumn) EditableEmail() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnEmail)
	return c
}

func (c *GridColumn) EditableURL() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnURL)
	return c
}

func (c *GridColumn) EditableMobile() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnMobile)
	return c
}

func (c *GridColumn) EditableSelect(options Options) *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnSelect)
	c.setOptions(options)
	return c
}

func (c *GridColumn) EditableTextarea() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnTextarea)
	return c
}

func (c *GridColumn) EditableNumber() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnNumber)
	return c
}

func (c *GridColumn) EditableMoney() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnMoney)
	return c
}

func (c *GridColumn) EditablePercent() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnPercent)
	return c
}

func (c *GridColumn) EditableRadio(options Options) *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnRadio)
	c.setOptions(options)
	return c
}

func (c *GridColumn) EditableCheckbox(options Options) *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnCheckbox)
	c.setOptions(options)
	return c
}

func (c *GridColumn) EditableDate() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnDate)
	return c
}

func (c *GridColumn) EditableDatetime() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnDatetime)
	return c
}

func (c *GridColumn) EditableTime(format ...string) *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnTime)
	if len(format) > 0 {
		c.setProp("format", format[0])
	}
	return c
}

func (c *GridColumn) EditableSwitch() *GridColumn {
	c.EditableValue = true
	c.setType(GridColumnSwitch)
	return c
}

func (c *GridColumn) Width(width int) *GridColumn {
	c.WidthValue = width
	return c
}

func (c *GridColumn) MinWidth(width int) *GridColumn {
	c.MinWidthValue = width
	return c
}

func (c *GridColumn) AutoWidth() *GridColumn {
	c.AutoWidthValue = true
	return c
}

func (c *GridColumn) Fixed(position string) *GridColumn {
	c.FixedValue = position
	return c
}

// ViewAccess 配置列表列的查看权限。
func (c *GridColumn) ViewAccess(access FieldAccess) *GridColumn {
	c.Field.setViewAccess(access)
	return c
}

// EditAccess 配置已有行内编辑入口所需的额外权限。
func (c *GridColumn) EditAccess(access FieldAccess) *GridColumn {
	c.WriteAccessRule = &access
	return c
}

func (c *GridColumn) Hide() *GridColumn {
	c.HiddenValue = true
	return c
}

// OnDemand 默认隐藏单表大字段，列表按显示列读取。仅用于其他列和操作不依赖的字段。
func (c *GridColumn) OnDemand() *GridColumn {
	c.OnDemandValue = true
	return c.Hide()
}

func (c *GridColumn) From(column string) *GridColumn {
	c.FromColumn = column
	return c
}

func (c *GridColumn) Limit(limit int) *GridColumn {
	c.setLimit(limit)
	return c
}

func (c *GridColumn) Copyable() *GridColumn {
	c.setProp("copyable", true)
	return c
}

func (c *GridColumn) Link(href ...string) *GridColumn {
	c.setType(GridColumnLink)
	if len(href) > 0 && href[0] != "" {
		c.setProp("href", href[0])
	}
	return c
}

func (c *GridColumn) QRCode(args ...any) *GridColumn {
	c.setType(GridColumnQRCode)
	if len(args) > 0 {
		if size, ok := imageDimension(args[0]); ok {
			c.setProp("size", size)
		}
	}
	if len(args) > 1 {
		if previewSize, ok := imageDimension(args[1]); ok {
			c.setProp("previewSize", previewSize)
		}
	}
	return c
}

func (c *GridColumn) Label(args ...any) *GridColumn {
	c.setType(GridColumnLabel)
	if len(args) == 0 {
		c.setProp("type", TypeSuccess)
		return c
	}
	switch value := args[0].(type) {
	case string:
		if value != "" {
			c.setProp("type", value)
		}
	default:
		if types, ok := normalizeStringMap(value); ok {
			c.setProp("types", types)
		}
	}
	if _, ok := c.Props["type"]; !ok {
		if _, hasTypes := c.Props["types"]; !hasTypes {
			c.setProp("type", TypeSuccess)
		}
	}
	return c
}

func (c *GridColumn) Bool(args ...any) *GridColumn {
	c.setType(GridColumnBool)
	if len(args) == 0 {
		return c
	}
	if values, ok := normalizeBoolMap(args[0]); ok {
		c.setProp("boolValues", values)
	}
	return c
}

func (c *GridColumn) Image(args ...any) *GridColumn {
	c.setType(GridColumnImage)
	c.applyImageArgs(args...)
	delete(c.Props, "html")
	return c
}

func (c *GridColumn) Downloadable() *GridColumn {
	c.setType(GridColumnFile)
	c.setProp("downloadable", true)
	return c
}

func (c *GridColumn) Images(args ...any) *GridColumn {
	c.setType(GridColumnImages)
	c.applyImageArgs(args...)
	delete(c.Props, "html")
	return c
}

func (c *GridColumn) Radio(options Options) *GridColumn {
	c.setType(GridColumnRadio)
	c.setOptions(options)
	return c
}

func (c *GridColumn) Tag(options Options) *GridColumn {
	c.setType(GridColumnTag)
	c.setOptions(options)
	return c
}

func (c *GridColumn) Using(options any, defaultText ...string) *GridColumn {
	c.setOptions(normalizeGridOptions(options))
	if len(defaultText) > 0 {
		c.setProp("optionDefault", defaultText[0])
	}
	return c
}

func (c *GridColumn) Dot(types any, defaultType ...string) *GridColumn {
	c.setProp("dot", true)
	c.setProp("dotTypes", normalizeDotTypes(types))
	if len(defaultType) > 0 && defaultType[0] != "" {
		c.setProp("dotDefault", defaultType[0])
	}
	return c
}

func (c *GridColumn) ExportableColumn(enabled bool) *GridColumn {
	c.ExportableValue = enabled
	return c
}

func (c *GridColumn) ExportableField(enabled bool) *GridColumn {
	c.ExportableValue = enabled
	return c
}

func (c *GridColumn) Resolve(handler RowResolverFunc) *GridColumn {
	c.Resolver = handler
	return c
}

func (c *GridColumn) Display(handler func(value any, row Row) string) *GridColumn {
	c.setProp("html", true)
	c.Resolver = func(ctx context.Context, row Row) (any, error) {
		return handler(row[c.Name], row), nil
	}
	return c
}

func (c *GridColumn) DisplayValue(handler func(value any, row Row) any) *GridColumn {
	delete(c.Props, "html")
	c.Resolver = func(ctx context.Context, row Row) (any, error) {
		return handler(row[c.Name], row), nil
	}
	return c
}

func (c *GridColumn) applyImageArgs(args ...any) {
	if len(args) == 0 {
		return
	}
	index := 0
	if baseURL, ok := args[0].(string); ok {
		if baseURL != "" {
			c.setProp("baseURL", baseURL)
		}
		index = 1
	}
	if len(args) > index {
		if width, ok := imageDimension(args[index]); ok {
			c.setProp("width", width)
		}
	}
	if len(args) > index+1 {
		if height, ok := imageDimension(args[index+1]); ok {
			c.setProp("height", height)
		}
	}
}

func imageDimension(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, v > 0
	case int8:
		return int(v), v > 0
	case int16:
		return int(v), v > 0
	case int32:
		return int(v), v > 0
	case int64:
		return int(v), v > 0
	case uint:
		return int(v), v > 0
	case uint8:
		return int(v), v > 0
	case uint16:
		return int(v), v > 0
	case uint32:
		return int(v), v > 0
	case uint64:
		if v > uint64(^uint(0)>>1) {
			return 0, false
		}
		return int(v), v > 0
	default:
		return 0, false
	}
}

func normalizeGridOptions(options any) Options {
	switch value := options.(type) {
	case Options:
		return value
	case []Option:
		return Options(value)
	default:
		if values, ok := normalizeAnyStringMap(value); ok {
			return OptionMap(values)
		}
		return nil
	}
}

func normalizeDotTypes(types any) map[string]string {
	if values, ok := normalizeStringMap(types); ok {
		return values
	}
	return map[string]string{}
}

func normalizeStringMap(value any) (map[string]string, bool) {
	switch items := value.(type) {
	case map[any]string:
		next := make(map[string]string, len(items))
		for key, item := range items {
			next[toString(key)] = item
		}
		return next, true
	case map[int]string:
		next := make(map[string]string, len(items))
		for key, item := range items {
			next[toString(key)] = item
		}
		return next, true
	case map[string]string:
		next := make(map[string]string, len(items))
		for key, item := range items {
			next[key] = item
		}
		return next, true
	default:
		return nil, false
	}
}

func normalizeAnyStringMap(value any) (map[any]string, bool) {
	switch items := value.(type) {
	case map[any]string:
		return items, true
	case map[int]string:
		next := make(map[any]string, len(items))
		for key, item := range items {
			next[key] = item
		}
		return next, true
	case map[string]string:
		next := make(map[any]string, len(items))
		for key, item := range items {
			next[key] = item
		}
		return next, true
	default:
		return nil, false
	}
}

func normalizeBoolMap(value any) (map[string]bool, bool) {
	switch items := value.(type) {
	case map[any]bool:
		next := make(map[string]bool, len(items))
		for key, item := range items {
			next[toString(key)] = item
		}
		return next, true
	case map[int]bool:
		next := make(map[string]bool, len(items))
		for key, item := range items {
			next[toString(key)] = item
		}
		return next, true
	case map[string]bool:
		next := make(map[string]bool, len(items))
		for key, item := range items {
			next[key] = item
		}
		return next, true
	default:
		return nil, false
	}
}

type Row map[string]any

func (r Row) Set(key string, value any) {
	r[key] = value
}

func (r Row) String(key string) string {
	value, _ := r[key].(string)
	return value
}

func (r Row) Int(key string) int {
	return gconv.Int(r[key])
}

type Rows []Row

func (r Rows) Each(handler func(row Row)) {
	for _, row := range r {
		handler(row)
	}
}

func (r Rows) Ints(key string) []int {
	values := make([]int, 0, len(r))
	for _, row := range r {
		values = append(values, row.Int(key))
	}
	return values
}

type RowResolverFunc func(ctx context.Context, row Row) (any, error)

type BatchResolverFunc func(ctx context.Context, rows Rows) error

type BatchResolver struct {
	Field   string
	Handler BatchResolverFunc
}
