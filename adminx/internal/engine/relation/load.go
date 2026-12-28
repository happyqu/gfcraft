// Package relation 负责 AdminX 的 HasOne/HasMany 读取与事务内保存。
//
// 本包只处理关联子表，主表读取、展示解析和事务编排由上层组合。
package relation

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// LoadValuesTx 读取详情表单中的一对一和一对多关联值。
func LoadValuesTx(ctx context.Context, tx gdb.TX, page pageconfig.Page, record gdb.Record, row map[string]any, parentID int, allowed map[string]bool) error {
	configured := page.Form()
	if configured == nil {
		return nil
	}
	for _, field := range configured.Fields {
		if allowed != nil && !allowed[pageconfig.ClientFieldName(field.Name)] {
			continue
		}
		if field.Type != pageconfig.FormFieldHasMany && field.Type != pageconfig.FormFieldHasOne {
			continue
		}
		childTable, _ := field.Props["table"].(string)
		foreignKey, _ := field.Props["foreignKey"].(string)
		if childTable == "" || foreignKey == "" {
			continue
		}

		parentKey, _ := field.Props["parentKey"].(string)
		var foreignValue any = parentID
		if parentKey != "" {
			value, ok := record[parentKey]
			if !ok {
				return exception.Errorf("关联字段 %s 的主表字段 %s 未加载", field.Label, parentKey)
			}
			// NULL 不表示关联到所有外键为空的子记录。
			if value == nil || value.IsNil() {
				name := pageconfig.ClientFieldName(field.Name)
				if field.Type == pageconfig.FormFieldHasOne {
					row[name] = nil
				} else {
					row[name] = []map[string]any{}
				}
				continue
			}
			foreignValue = value.Val()
		}

		model, err := source.RelationTableModel(ctx, tx, page, childTable, pageconfig.ModelRead)
		if err != nil {
			return err
		}
		columns := []any{"id"}
		for _, child := range form.SchemaFormFields(field.Props) {
			if !pageconfig.IsDisplayOnlyField(child.Field) && pageconfig.FieldColumn(child.Field) != "id" {
				columns = append(columns, pageconfig.FieldColumn(child.Field))
			}
		}
		model = model.Fields(columns...)
		childRecords, err := model.Where(foreignKey, foreignValue).All()
		if err != nil {
			return err
		}

		if field.Type == pageconfig.FormFieldHasOne {
			if len(childRecords) > 0 {
				row[pageconfig.ClientFieldName(field.Name)] = childRecords[0].Map()
			} else {
				row[pageconfig.ClientFieldName(field.Name)] = nil
			}
			continue
		}

		children := make([]map[string]any, 0, len(childRecords))
		for _, childRecord := range childRecords {
			child := map[string]any{}
			for key, value := range childRecord.Map() {
				child[key] = value
			}
			children = append(children, child)
		}
		row[pageconfig.ClientFieldName(field.Name)] = children
	}
	return nil
}
