package schema

import (
	"context"
	"slices"
	"strconv"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
)

// BuildSchema 将后台页面配置转换为前端 schema。
func BuildSchema(page pageconfig.Page) Schema {
	return buildSchema(nil, page)
}

func buildSchema(ctx context.Context, page pageconfig.Page) Schema {
	grid := page.Grid()
	filter := page.Filter()
	form := page.Form()
	detail := pageconfig.EffectiveDetail(page, grid, form)

	schema := Schema{
		Key:        page.Key(),
		Title:      page.Title(),
		Permission: adminPermission(page.Permission()),
		PageType:   "crud",
		Table:      page.Table(),
		Grid:       buildGridSchema(ctx, page, grid),
		Filter:     buildFilterSchema(filter),
		Form:       buildFormSchema(form),
		Detail:     buildDetailSchema(detail),
	}

	if actions := pageconfig.PageActions(page); actions != nil {
		schema.Actions = buildActionsSchema(actions)
	}
	var exportConfig *pageconfig.Export
	if exportPage, ok := page.(pageconfig.ExportPage); ok {
		exportConfig = exportPage.Export()
	}
	schema.Export = buildExportSchema(exportConfig, schema.Actions.Export)

	return schema
}

func buildActionsSchema(actions *pageconfig.Actions) ActionsSchema {
	if actions == nil {
		return ActionsSchema{}
	}
	return ActionsSchema{
		Create:      actions.CreateEnabled,
		Edit:        actions.EditEnabled,
		Delete:      actions.DeleteEnabled,
		BatchDelete: actions.BatchDeleteEnabled,
		Export:      actions.ExportEnabled,
		Search:      actions.SearchEnabled,
		Detail:      actions.DetailEnabled,
	}
}

func buildGridSchema(ctx context.Context, page pageconfig.Page, grid *pageconfig.Grid) GridSchema {
	if grid == nil {
		return GridSchema{}
	}
	defaultSortBy, defaultSortDir := pageconfig.DefaultSort(page)

	columns := make([]ColumnSchema, 0, len(grid.Columns))
	for _, column := range grid.Columns {
		columns = append(columns, ColumnSchema{
			FieldSchema: buildFieldSchema(column.Field),
			Sortable:    column.SortableValue,
			Editable:    column.EditableValue,
			Exportable:  column.ExportableValue,
			Hidden:      column.HiddenValue,
			OnDemand:    column.OnDemandValue,
			Width:       column.WidthValue,
			MinWidth:    column.MinWidthValue,
			AutoWidth:   column.AutoWidthValue,
			Fixed:       column.FixedValue,
			From:        column.FromColumn,
			Resolved:    column.Resolver != nil,
		})
	}

	return GridSchema{
		Columns:        columns,
		HeaderActions:  buildActionSchemas(ctx, page.Permission(), actionsByScope(page, pageconfig.ActionScopePage)),
		RowActions:     buildActionSchemas(ctx, page.Permission(), slices.Concat(grid.RowActions, actionsByScope(page, pageconfig.ActionScopeRow))),
		BatchActions:   buildActionSchemas(ctx, page.Permission(), slices.Concat(grid.BatchActions, actionsByScope(page, pageconfig.ActionScopeBatch))),
		Header:         buildGridSectionSchema(grid.HeaderValue),
		Footer:         buildGridSectionSchema(grid.FooterValue),
		QuickSearch:    clientFieldNames(grid.QuickSearch),
		DefaultSortBy:  pageconfig.ClientFieldName(defaultSortBy),
		DefaultSortDir: defaultSortDir,
		PageSize:       grid.PageSize,
		PageSizes:      grid.PageSizes,
		OperationFixed: grid.IsOperationFixed(),
	}
}

func buildGridSectionSchema(section *pageconfig.GridSection) *GridSectionSchema {
	if section == nil || section.Handler != nil {
		return nil
	}
	return &GridSectionSchema{
		Content: section.Content,
		Html:    section.Html,
	}
}

func actionsByScope(page pageconfig.Page, scope string) []*pageconfig.Action {
	actionPage, ok := page.(pageconfig.ActionPage)
	if !ok {
		return nil
	}
	actions := actionPage.Actions()
	if actions == nil {
		return nil
	}
	switch scope {
	case pageconfig.ActionScopePage:
		return actionsWithScope(actions.PageActions, pageconfig.ActionScopePage)
	case pageconfig.ActionScopeRow:
		return actionsWithScope(actions.RowActions, pageconfig.ActionScopeRow, "")
	case pageconfig.ActionScopeBatch:
		return actionsWithScope(actions.BatchActions, pageconfig.ActionScopeBatch, "")
	default:
		return nil
	}
}

func actionsWithScope(actions []*pageconfig.Action, scopes ...string) []*pageconfig.Action {
	result := make([]*pageconfig.Action, 0, len(actions))
	for _, action := range actions {
		for _, scope := range scopes {
			if action.ScopeValue == scope {
				result = append(result, action)
				break
			}
		}
	}
	return result
}

func buildFilterSchema(filter *pageconfig.Filter) FilterSchema {
	if filter == nil {
		return FilterSchema{}
	}

	fields := make([]FilterFieldSchema, 0, len(filter.Fields))
	for _, field := range filter.Fields {
		fieldSchema := buildFieldSchema(field.Field)
		fieldSchema.Default = field.Default
		fieldSchema.Placeholder = field.Placeholder
		fields = append(fields, FilterFieldSchema{
			FieldSchema: fieldSchema,
			Operator:    field.Operator,
			Custom:      field.ApplyFn != nil,
		})
	}
	scopes := make([]FilterScopeSchema, 0, len(filter.Scopes))
	for _, scope := range filter.Scopes {
		if scope != nil {
			scopes = append(scopes, FilterScopeSchema{Name: scope.Name, Label: scope.Label})
		}
	}
	columns := filter.ColumnCount
	if columns == 0 {
		columns = 3
	}
	return FilterSchema{Fields: fields, Scopes: scopes, Expanded: filter.Expanded, Columns: columns}
}

func buildFormSchema(form *pageconfig.Form) FormSchema {
	if form == nil {
		return FormSchema{}
	}

	fields := make([]FormFieldSchema, 0, len(form.Fields))
	for _, field := range form.Fields {
		fields = append(fields, FormFieldSchema{
			FieldSchema:    buildFormFieldSchema(field),
			UniqueName:     field.UniqueNameValue,
			UniqueValue:    field.UniqueValueValue,
			OptimisticLock: field.OptimisticLockValue,
			Removable:      field.RemovableValue,
		})
	}
	tips := make([]FormTipSchema, 0, len(form.Tips))
	for index, tip := range form.Tips {
		if tip == nil {
			continue
		}
		tipType := tip.TypeValue
		if tipType == "" {
			tipType = pageconfig.TipTypeInfo
		}
		tips = append(tips, FormTipSchema{
			ID:          "tip-" + strconv.Itoa(index),
			Position:    tip.PositionValue,
			Field:       pageconfig.ClientFieldName(tip.FieldValue),
			Type:        tipType,
			Title:       tip.TitleValue,
			Content:     tip.ContentValue,
			Closable:    tip.ClosableValue,
			ShowIcon:    tip.ShowIconValue,
			VisibleWhen: buildConditionsSchema(tip.VisibleWhenValue),
		})
	}

	return FormSchema{
		Fields:  fields,
		Tips:    tips,
		Layout:  buildFormLayoutSchema(form.LayoutValue),
		View:    buildExternalViewSchema(form.ViewValue),
		Ignored: form.IgnoredFields,
		Confirm: form.ConfirmText,
		Tools: FormToolsSchema{
			ListDisabled:   form.ToolsValue.ListDisabled,
			DeleteDisabled: form.ToolsValue.DeleteDisabled,
			ViewDisabled:   form.ToolsValue.ViewDisabled,
		},
		Footer: FormFooterSchema{
			ResetDisabled:  form.FooterValue.ResetDisabled,
			SubmitDisabled: form.FooterValue.SubmitDisabled,
		},
	}
}

func buildFormLayoutSchema(layout *pageconfig.FormLayout) *FormLayoutSchema {
	if layout == nil {
		return nil
	}
	layoutType := layout.Type
	if layoutType == "" {
		layoutType = pageconfig.FormLayoutDefault
	}
	groups := make([]FormGroupSchema, 0, len(layout.Groups))
	for _, group := range layout.Groups {
		groups = append(groups, FormGroupSchema{
			Key:         group.Key,
			Title:       group.Title,
			Description: group.Description,
			Fields:      clientFieldNames(group.Fields),
		})
	}
	columnGroups := make([]FormColumnSchema, 0, len(layout.ColumnGroups))
	for _, column := range layout.ColumnGroups {
		columnGroups = append(columnGroups, FormColumnSchema{
			Span:   column.Span,
			Fields: clientFieldNames(column.Fields),
		})
	}
	return &FormLayoutSchema{
		Type:         layoutType,
		Columns:      layout.ColumnsValue,
		Groups:       groups,
		ColumnGroups: columnGroups,
	}
}

func buildDetailSchema(detail *pageconfig.Detail) DetailSchema {
	if detail == nil {
		return DetailSchema{}
	}

	fields := make([]FieldSchema, 0, len(detail.Fields))
	for _, field := range detail.Fields {
		fields = append(fields, buildFieldSchema(field.Field))
	}
	return DetailSchema{
		Fields: fields,
		View:   buildExternalViewSchema(detail.ViewValue),
	}
}

func buildExportSchema(export *pageconfig.Export, enabled bool) ExportSchema {
	if export == nil {
		return ExportSchema{Enabled: enabled, SelectedRows: enabled}
	}

	columns := make([]FieldSchema, 0, len(export.Columns))
	for _, column := range export.Columns {
		columns = append(columns, buildFieldSchema(column.Field))
	}
	return ExportSchema{
		Enabled:      enabled,
		Filename:     export.FilenameValue,
		Columns:      columns,
		Custom:       export.Handler != nil || export.StreamEnabled,
		SelectedRows: enabled && exportSelectedRowsEnabled(export),
	}
}

func exportSelectedRowsEnabled(export *pageconfig.Export) bool {
	return export == nil || export.SelectedRowsValue == nil || *export.SelectedRowsValue
}

func buildActionSchemas(ctx context.Context, permissionPrefix string, actions []*pageconfig.Action) []ActionSchema {
	schemas := make([]ActionSchema, 0, len(actions))
	for _, action := range actions {
		if action == nil || (ctx != nil && !access.ActionAllowed(ctx, action, permissionPrefix)) {
			continue
		}
		schemas = append(schemas, ActionSchema{
			Name:        action.Name,
			Label:       action.Label,
			Scope:       action.ScopeValue,
			Type:        action.TypeValue,
			Icon:        action.IconValue,
			Group:       action.GroupValue,
			Favorite:    action.FavoriteValue,
			Pinned:      action.PinnedValue,
			Confirm:     action.ConfirmText,
			Form:        buildActionFormSchema(action.FormValue),
			Link:        buildActionLinkSchema(action.LinkValue),
			VisibleWhen: buildConditionsSchema(action.VisibleWhenValue),
		})
	}
	return schemas
}

func adminPermission(permission string) string {
	return coreCasbin.AdminScope().Perm(permission)
}

func buildActionLinkSchema(link *pageconfig.ActionLink) *LinkSchema {
	if link == nil {
		return nil
	}
	return &LinkSchema{
		Path:           link.Path,
		Query:          buildLinkQuerySchema(link.Query),
		Target:         link.Target,
		Width:          link.Width,
		Height:         link.Height,
		Sandbox:        link.Sandbox,
		ReferrerPolicy: link.ReferrerPolicy,
	}
}

func buildExternalViewSchema(view *pageconfig.ExternalView) *ExternalViewSchema {
	if view == nil {
		return nil
	}
	return &ExternalViewSchema{
		Path:           view.Path,
		Query:          buildLinkQuerySchema(view.Query),
		Target:         view.Target,
		Width:          view.Width,
		Height:         view.Height,
		Sandbox:        view.Sandbox,
		ReferrerPolicy: view.ReferrerPolicy,
	}
}

func buildActionFormSchema(form *pageconfig.Form) *FormSchema {
	if form == nil {
		return nil
	}
	schema := buildFormSchema(form)
	return &schema
}

func buildFieldSchema(field pageconfig.Field) FieldSchema {
	props := buildFieldProps(field)
	return FieldSchema{
		Field:     pageconfig.ClientFieldName(field.Name),
		Label:     field.Label,
		Column:    field.Column,
		Alias:     field.Alias,
		Type:      field.Type,
		ValueType: field.ValueType,
		Options:   field.Options,
		Help:      field.Help,
		Props:     props,
	}
}

func buildFormFieldSchema(field *pageconfig.FormField) FieldSchema {
	schema := buildFieldSchema(field.Field)
	schema.Rules = field.Rules
	schema.Default = field.Default
	schema.Placeholder = field.Placeholder
	schema.VisibleWhen = buildConditionsSchema(field.VisibleWhen)
	schema.DisabledWhen = buildConditionsSchema(field.DisabledWhen)
	schema.Readonly = field.Readonly
	schema.Disabled = field.Disabled
	schema.Required = field.Required
	return schema
}

func buildFieldProps(field pageconfig.Field) map[string]any {
	props := map[string]any{}
	for key, value := range field.Props {
		props[key] = value
	}
	if field.Type == pageconfig.FormFieldSwitch {
		if _, ok := props["activeValue"]; !ok {
			props["activeValue"] = 1
		}
		if _, ok := props["inactiveValue"]; !ok {
			props["inactiveValue"] = 0
		}
	}
	if dependency, ok := props["dependsOn"].(map[string]any); ok {
		next := map[string]any{}
		for key, value := range dependency {
			next[key] = value
		}
		if parentField, ok := next["field"].(string); ok {
			next["field"] = pageconfig.ClientFieldName(parentField)
		}
		props["dependsOn"] = next
	}
	if targetFields, ok := props["targetFields"].([]string); ok {
		props["targetFields"] = clientFieldNames(targetFields)
	}
	if rangeFields, ok := props["rangeFields"].([]string); ok {
		props["rangeFields"] = clientFieldNames(rangeFields)
	}
	if field.Type == pageconfig.FormFieldImage || field.Type == pageconfig.FormFieldImages {
		props["cropper"] = mergeCropperProps(props["cropper"])
	}
	return props
}

func clientFieldNames(fields []string) []string {
	if len(fields) == 0 {
		return fields
	}
	result := make([]string, 0, len(fields))
	for _, field := range fields {
		result = append(result, pageconfig.ClientFieldName(field))
	}
	return result
}

func buildConditionsSchema(conditions []pageconfig.Condition) []pageconfig.Condition {
	if len(conditions) == 0 {
		return conditions
	}
	result := make([]pageconfig.Condition, 0, len(conditions))
	for _, condition := range conditions {
		condition.Field = pageconfig.ClientFieldName(condition.Field)
		result = append(result, condition)
	}
	return result
}

func buildLinkQuerySchema(query map[string]string) map[string]string {
	if len(query) == 0 {
		return query
	}
	result := make(map[string]string, len(query))
	for queryName, rowField := range query {
		result[queryName] = pageconfig.ClientFieldName(rowField)
	}
	return result
}

func mergeCropperProps(fieldCropper any) map[string]any {
	ctx := context.Background()
	cropper := map[string]any{
		"enabled":      g.Cfg().MustGet(ctx, "adminx.upload.cropper.enabled", false).Bool(),
		"aspectRatio":  g.Cfg().MustGet(ctx, "adminx.upload.cropper.aspectRatio", 1).Float64(),
		"viewMode":     g.Cfg().MustGet(ctx, "adminx.upload.cropper.viewMode", 1).Int(),
		"outputWidth":  g.Cfg().MustGet(ctx, "adminx.upload.cropper.outputWidth", 0).Int(),
		"outputHeight": g.Cfg().MustGet(ctx, "adminx.upload.cropper.outputHeight", 0).Int(),
	}
	if overrides, ok := fieldCropper.(map[string]any); ok {
		for key, value := range overrides {
			cropper[key] = value
		}
	}
	return cropper
}

func buildRequestSchema(ctx context.Context, page pageconfig.Page) Schema {
	schema := buildSchema(ctx, page)
	if access.CanViewTrash(ctx, page) {
		schema.Grid.Trash = &TrashSchema{Enabled: true, Restore: access.CanRestore(ctx, page), ForceDelete: access.CanForceDelete(ctx, page)}
	}
	permissions := access.PagePermissionFields(page)
	if len(permissions) == 0 {
		return schema
	}
	schema.FieldPermissions = true
	grid, form := page.Grid(), page.Form()
	if grid != nil {
		columns := schema.Grid.Columns[:0]
		restricted := access.GridPermissionFields(grid)
		for i, column := range grid.Columns {
			if access.GridColumnAllowed(ctx, restricted, column, false) {
				item := schema.Grid.Columns[i]
				item.Editable = access.CanEditGridField(ctx, form, column) && access.GridColumnAllowed(ctx, restricted, column, true)
				item.Exportable = item.Exportable && access.QueryFieldVisible(ctx, permissions, column.Name)
				item.Sortable = item.Sortable && access.QueryFieldVisible(ctx, permissions, column.Name)
				columns = append(columns, item)
			}
		}
		schema.Grid.Columns = columns
		schema.Grid.QuickSearch = clientFieldNames(access.VisibleQuickSearch(ctx, page, grid))
		if !access.QueryFieldVisible(ctx, permissions, schema.Grid.DefaultSortBy) {
			schema.Grid.DefaultSortBy, schema.Grid.DefaultSortDir = "", ""
		}
	}
	if filter := page.Filter(); filter != nil {
		fields := schema.Filter.Fields[:0]
		for i, field := range filter.Fields {
			if access.CanView(ctx, field.Field) {
				fields = append(fields, schema.Filter.Fields[i])
			}
		}
		schema.Filter.Fields = fields
	}
	schema.Form = authorizedFormSchema(ctx, form, schema.Form)
	detail := pageconfig.EffectiveDetail(page, grid, form)
	fields := schema.Detail.Fields[:0]
	for i, field := range detail.Fields {
		if access.CanView(ctx, field.Field) {
			fields = append(fields, schema.Detail.Fields[i])
		}
	}
	schema.Detail.Fields = fields

	columns := schema.Export.Columns[:0]
	for _, column := range schema.Export.Columns {
		if access.QueryFieldVisible(ctx, permissions, column.Field) && access.QueryFieldVisible(ctx, permissions, column.Column) {
			columns = append(columns, column)
		}
	}
	schema.Export.Columns = columns
	if exportPage, ok := page.(pageconfig.ExportPage); ok {
		if export := exportPage.Export(); export != nil && export.Handler != nil && !access.CanRunCustomExport(ctx, page) {
			schema.Export.Enabled = false
			schema.Actions.Export = false
		}
	}
	return schema
}

// BuildRequestSchema 构建带字段权限裁剪的页面 schema。
func BuildRequestSchema(ctx context.Context, page pageconfig.Page) Schema {
	return buildRequestSchema(access.WithFieldAuthorization(ctx), page)
}

// BuildFormSchema 将表单声明转换为前端 schema。
func BuildFormSchema(form *pageconfig.Form) FormSchema {
	return buildFormSchema(form)
}

// BuildFilterSchema 将筛选声明转换为前端 schema。
func BuildFilterSchema(filter *pageconfig.Filter) FilterSchema {
	return buildFilterSchema(filter)
}

// BuildGridSchema 将列表声明转换为前端 schema。
func BuildGridSchema(ctx context.Context, page pageconfig.Page, grid *pageconfig.Grid) GridSchema {
	return buildGridSchema(ctx, page, grid)
}

// BuildDetailSchema 将详情声明转换为前端 schema。
func BuildDetailSchema(detail *pageconfig.Detail) DetailSchema {
	return buildDetailSchema(detail)
}

// BuildActionsSchema 将页面操作开关转换为前端 schema。
func BuildActionsSchema(actions *pageconfig.Actions) ActionsSchema {
	return buildActionsSchema(actions)
}

// AuthorizeFormSchema 按当前用户权限裁剪表单 schema。
func AuthorizeFormSchema(ctx context.Context, form *pageconfig.Form, schema FormSchema) FormSchema {
	return authorizedFormSchema(ctx, form, schema)
}

func authorizedFormSchema(ctx context.Context, form *pageconfig.Form, schema FormSchema) FormSchema {
	if form == nil || len(access.FormPermissionFields(form)) == 0 {
		return schema
	}
	fields := schema.Fields[:0]
	for i, field := range form.Fields {
		if !access.CanView(ctx, field.Field) {
			continue
		}
		item := schema.Fields[i]
		if !access.CanWrite(ctx, field.Field) {
			item.WriteDenied = true
			item.Readonly = true
			item.Disabled = true
			item.Required = false
			item.Rules = nil
			item.Default = nil
		}
		fields = append(fields, item)
	}
	schema.Fields = fields
	allowed := make(map[string]bool, len(fields))
	for _, field := range fields {
		allowed[field.Field] = true
	}
	tips := schema.Tips[:0]
	for _, tip := range schema.Tips {
		if tip.Position != "" && !allowed[tip.Field] {
			continue
		}
		tips = append(tips, tip)
	}
	schema.Tips = tips
	return schema
}
