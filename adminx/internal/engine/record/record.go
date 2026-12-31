// Package record 负责 AdminX 数据库记录到页面响应字段的绑定、投影和展示解析。
//
// 本包不执行查询或写入；查询条件、数据范围和事务由调用方提供。
package record

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// NormalizeRecords 将数据库记录转换为列表响应行，并应用字段查看权限。
func NormalizeRecords(ctx context.Context, page pageconfig.Page, records []gdb.Record) ([]map[string]any, error) {
	conditionFields := pageconfig.RowActionConditionFields(page)
	rows, err := NormalizeBatch(ctx, page, records, pageFields(page, conditionFields))
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	permissions := access.PagePermissionFields(page)
	if grid := page.Grid(); grid != nil {
		restricted := access.GridPermissionFields(grid)
		for _, column := range grid.Columns {
			if access.GridColumnAllowed(ctx, restricted, column, false) {
				allowed[pageconfig.ClientFieldName(column.Name)] = true
			}
		}
	}
	if configured := page.Form(); configured != nil {
		for _, field := range configured.Fields {
			if field.OptimisticLockValue && access.CanView(ctx, field.Field) && access.QueryFieldVisible(ctx, permissions, field.Name) {
				allowed[pageconfig.ClientFieldName(field.Name)] = true
			}
		}
	}
	for _, field := range conditionFields {
		if !access.QueryFieldVisible(ctx, permissions, field.Name) {
			continue
		}
		name := pageconfig.ClientFieldName(field.Name)
		for _, row := range rows {
			if _, ok := row[name]; !ok {
				return nil, exception.Errorf("行操作显示条件字段 %s 未加载到列表行模型，请检查 Query.Select 或字段映射", field.Name)
			}
		}
		allowed[name] = true
	}
	for index, row := range rows {
		projected := map[string]any{}
		for key := range allowed {
			if value, ok := row[key]; ok {
				projected[key] = value
			}
		}
		// Preserve the primary key required by row actions, not a restricted ID alias.
		if _, exists := projected["id"]; !exists {
			if value, ok := records[index]["id"]; ok {
				projected["id"] = value.Val()
			}
		}
		rows[index] = projected
	}
	return rows, nil
}

// NormalizeBatch 按字段声明绑定记录，并执行 BelongsTo 和 Grid resolver。
func NormalizeBatch(ctx context.Context, page pageconfig.Page, records []gdb.Record, fields []pageconfig.Field) ([]map[string]any, error) {
	bindings := compileBindings(fields)
	list := make([]map[string]any, 0, len(records))
	for _, item := range records {
		list = append(list, normalizeBindings(bindings, item))
	}
	if err := LoadBelongsTo(ctx, page, records, list); err != nil {
		return nil, err
	}
	if err := applyGridResolvers(ctx, page, list); err != nil {
		return nil, err
	}
	return list, nil
}

// NormalizeRecord 使用页面声明的全部字段绑定单条记录。
func NormalizeRecord(page pageconfig.Page, item gdb.Record) map[string]any {
	return NormalizeFields(PageFields(page), item)
}

// NormalizeFields 使用指定字段绑定单条记录。
func NormalizeFields(fields []pageconfig.Field, item gdb.Record) map[string]any {
	return normalizeBindings(compileBindings(fields), item)
}

type binding struct {
	name       string
	column     string
	clientName string
}

func compileBindings(fields []pageconfig.Field) []binding {
	bindings := make([]binding, 0, len(fields))
	for _, field := range fields {
		bindings = append(bindings, binding{field.Name, pageconfig.FieldColumn(field), pageconfig.ClientFieldName(field.Name)})
	}
	return bindings
}

func normalizeBindings(fields []binding, item gdb.Record) map[string]any {
	row := map[string]any{}
	for _, field := range fields {
		if value, ok := item[field.column]; ok {
			row[field.clientName] = value.Val()
			continue
		}
		if value, ok := item[field.name]; ok {
			row[field.clientName] = value.Val()
		}
	}
	return row
}

func applyGridResolvers(ctx context.Context, page pageconfig.Page, list []map[string]any) error {
	grid := page.Grid()
	if grid == nil || len(list) == 0 {
		return nil
	}
	rows := make(pageconfig.Rows, 0, len(list))
	for _, item := range list {
		rows = append(rows, pageconfig.Row(item))
	}
	for _, resolver := range grid.Resolvers {
		if resolver.Handler == nil {
			continue
		}
		if err := resolver.Handler(ctx, rows); err != nil {
			return err
		}
	}
	for _, column := range grid.Columns {
		if column.Resolver == nil {
			continue
		}
		fieldName := pageconfig.ClientFieldName(column.Name)
		for _, row := range rows {
			value, err := column.Resolver(ctx, row)
			if err != nil {
				return err
			}
			row.Set(fieldName, value)
		}
	}
	return nil
}

// ValueMap 将 gdb.Record 转为普通值映射。
func ValueMap(item gdb.Record) map[string]any {
	values := map[string]any{}
	for key, value := range item {
		values[key] = value.Val()
	}
	return values
}

// ApplyDisplayFormValues 执行展示字段格式化器。
func ApplyDisplayFormValues(configured *pageconfig.Form, target map[string]any, sources ...map[string]any) {
	if configured == nil {
		return
	}
	for _, field := range configured.Fields {
		if field.Type != pageconfig.FormFieldDisplay || field.DisplayFormatter == nil {
			continue
		}
		name := pageconfig.ClientFieldName(field.Name)
		value, ok := firstDisplayFieldValue(field, target, sources...)
		if !ok {
			value = nil
		}
		target[name] = field.DisplayFormatter(value)
	}
}

func firstDisplayFieldValue(field *pageconfig.FormField, target map[string]any, sources ...map[string]any) (any, bool) {
	keys := []string{pageconfig.ClientFieldName(field.Name), field.Name, pageconfig.FieldColumn(field.Field)}
	for _, key := range keys {
		if value, ok := target[key]; ok {
			return value, true
		}
	}
	for _, sourceValues := range sources {
		for _, key := range keys {
			if value, ok := sourceValues[key]; ok {
				return value, true
			}
		}
	}
	return nil, false
}

// PageFields 汇总列表、表单和详情实际需要读取的字段。
func PageFields(page pageconfig.Page) []pageconfig.Field {
	return pageFields(page, pageconfig.RowActionConditionFields(page))
}

func pageFields(page pageconfig.Page, conditionFields []pageconfig.Field) []pageconfig.Field {
	seen := map[string]bool{}
	clients := map[string]bool{}
	fields := []pageconfig.Field{}
	add := func(field pageconfig.Field) {
		if pageconfig.IsDisplayOnlyField(field) || seen[field.Name] {
			return
		}
		seen[field.Name] = true
		clients[pageconfig.ClientFieldName(field.Name)] = true
		fields = append(fields, field)
	}
	if grid := page.Grid(); grid != nil {
		for _, column := range grid.Columns {
			add(pageconfig.GridColumnField(column))
		}
	}
	for _, field := range conditionFields {
		if clients[pageconfig.ClientFieldName(field.Name)] {
			continue
		}
		add(field)
	}
	if configured := page.Form(); configured != nil {
		for _, field := range pageconfig.FormDataFields(configured) {
			add(field.Field)
		}
	}
	if detail := page.Detail(); detail != nil {
		for _, field := range detail.Fields {
			add(field.Field)
		}
	}
	return fields
}

// ExportFields 在页面字段基础上追加导出列声明。
func ExportFields(page pageconfig.Page) []pageconfig.Field {
	fields := PageFields(page)
	if exportPage, ok := page.(pageconfig.ExportPage); ok {
		if export := exportPage.Export(); export != nil {
			for _, column := range export.Columns {
				fields = append(fields, column.Field)
			}
		}
	}
	return fields
}

// LoadBelongsTo 为整批记录按关联关系执行一次查询并补充展示字段。
func LoadBelongsTo(ctx context.Context, page pageconfig.Page, records []gdb.Record, rows []map[string]any) error {
	relationPage, ok := page.(pageconfig.RelationsPage)
	if !ok || len(records) == 0 {
		return nil
	}
	relations := relationPage.Relations()
	if relations == nil {
		return nil
	}
	for _, relation := range relations.Items {
		if relation == nil || relation.Type != "belongs_to" || relation.Name == "" || relation.DisplayFieldValue == "" {
			return exception.Error("BelongsTo 关联配置不完整")
		}
		dao, ok := relation.Dao.(source.DAOModel)
		tableDAO, hasTable := relation.Dao.(source.TableProvider)
		if !ok || !hasTable {
			return exception.Errorf("关联 %s 未配置有效DAO", relation.Name)
		}
		localKey, ownerKey := relation.LocalKeyValue, relation.OwnerKeyValue
		if localKey == "" {
			localKey = relation.Name + "_id"
		}
		if ownerKey == "" {
			ownerKey = "id"
		}
		values := make([]any, len(records))
		ids := make([]any, 0, len(records))
		seen := map[string]bool{}
		for index, item := range records {
			value, found := relationRecordValue(item, localKey)
			if !found {
				return exception.Errorf("关联 %s 的主表字段 %s 未加载", relation.Name, localKey)
			}
			values[index] = value
			key := gconv.String(value)
			if value != nil && key != "" && !seen[key] {
				seen[key] = true
				ids = append(ids, value)
			}
		}
		labels := map[string]any{}
		if len(ids) > 0 {
			model, err := source.ApplyScope(ctx, page, pageconfig.ModelScope{Table: tableDAO.Table(), Operation: pageconfig.ModelRead}, dao.Ctx(ctx))
			if err != nil {
				return err
			}
			related, err := model.Fields(ownerKey, relation.DisplayFieldValue).WhereIn(ownerKey, ids).All()
			if err != nil {
				return err
			}
			for _, item := range related {
				owner, hasOwner := item[ownerKey]
				label, hasLabel := item[relation.DisplayFieldValue]
				if !hasOwner || !hasLabel {
					return exception.Errorf("关联 %s 查询未返回配置字段", relation.Name)
				}
				labels[owner.String()] = label.Val()
			}
		}
		name := pageconfig.ClientFieldName(relation.Name)
		for index, row := range rows {
			label := labels[gconv.String(values[index])]
			row[name] = label
			row[name+"."+pageconfig.ClientFieldName(relation.DisplayFieldValue)] = label
			row[name+"."+pageconfig.ClientFieldName(ownerKey)] = values[index]
		}
	}
	return nil
}

func relationRecordValue(item gdb.Record, key string) (any, bool) {
	for name, value := range item {
		if name == key || pageconfig.ClientFieldName(name) == pageconfig.ClientFieldName(key) {
			return value.Val(), true
		}
	}
	return nil, false
}
