package relation

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// SaveHasMany 保存一对多关联子表数据。
func SaveHasMany(ctx context.Context, tx gdb.TX, page pageconfig.Page, parentID int, formData map[string]any) error {
	configured := page.Form()
	if configured == nil {
		return nil
	}
	for _, field := range configured.Fields {
		if field.Type != pageconfig.FormFieldHasMany {
			continue
		}
		childTable, _ := field.Props["table"].(string)
		foreignKey, _ := field.Props["foreignKey"].(string)
		if childTable == "" || foreignKey == "" {
			continue
		}

		raw, submitted := form.RelationInput(configured, field, formData)
		if !submitted {
			continue
		}
		if raw == nil {
			raw = []any{}
		}
		children, err := form.NestedObjectList(field, raw)
		if err != nil {
			return err
		}
		childKeys := relationChildKeys(field.Props["childKey"])
		if err := validateSubmittedChildKeys(children, childKeys); err != nil {
			return err
		}
		cleaned, err := form.CleanNestedValue(ctx, field, raw)
		if err != nil {
			return err
		}
		foreignValue, err := relationForeignKey(ctx, tx, page, parentID, field)
		if err != nil {
			return err
		}
		childModel, err := source.RelationTableModel(ctx, tx, page, childTable, pageconfig.ModelWrite)
		if err != nil {
			return err
		}

		existing, err := childModel.Clone().Where(foreignKey, foreignValue).LockUpdate().All()
		if err != nil {
			return err
		}
		existingByKey := map[string]gdb.Record{}
		existingIDs := map[int]bool{}
		for _, row := range existing {
			existingIDs[row["id"].Int()] = true
			key := childKeyValue(row, childKeys)
			if _, exists := existingByKey[key]; exists {
				return exception.Error("关联数据存在重复标识，请先修正子表数据")
			}
			existingByKey[key] = row
		}

		keepIDs := map[int]bool{}
		for index, child := range children {
			clean := cleaned.([]any)[index].(map[string]any)
			clean[foreignKey] = foreignValue

			key := mapKeyValue(child, childKeys)
			if existingRow, exists := existingByKey[key]; exists {
				id := existingRow["id"].Int()
				changes := form.ChangedColumns(clean, existingRow)
				if len(changes) > 0 {
					if _, err := childModel.Clone().WherePri(id).Data(changes).Update(); err != nil {
						return err
					}
				}
				keepIDs[id] = true
			} else {
				result, err := childModel.Clone().Data(clean).Insert()
				if err != nil {
					return err
				}
				if newID, err := result.LastInsertId(); err == nil {
					keepIDs[int(newID)] = true
				}
			}
		}

		for id := range existingIDs {
			if !keepIDs[id] {
				if _, err := childModel.Clone().WherePri(id).Delete(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func relationChildKeys(raw any) []string {
	switch value := raw.(type) {
	case []string:
		if len(value) > 0 {
			return value
		}
	case []interface{}:
		keys := make([]string, 0, len(value))
		for _, item := range value {
			if key, ok := item.(string); ok && key != "" {
				keys = append(keys, key)
			}
		}
		if len(keys) > 0 {
			return keys
		}
	}
	return []string{"id"}
}

func childKeyValue(row gdb.Record, keys []string) string {
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, row[key].String())
	}
	return encodeChildKey(parts)
}

func mapKeyValue(value map[string]any, keys []string) string {
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, gconv.String(value[key]))
	}
	return encodeChildKey(parts)
}

// encodeChildKey 使用长度前缀避免值本身包含分隔符时产生歧义。
func encodeChildKey(parts []string) string {
	var key strings.Builder
	for _, part := range parts {
		key.WriteString(strconv.Itoa(len(part)))
		key.WriteByte(':')
		key.WriteString(part)
	}
	return key.String()
}

func validateSubmittedChildKeys(children []map[string]any, keys []string) error {
	seen := map[string]bool{}
	for _, child := range children {
		if len(keys) == 1 && keys[0] == "id" && gconv.Int(child["id"]) <= 0 {
			continue
		}
		key := mapKeyValue(child, keys)
		if seen[key] {
			return exception.Error("关联数据不能包含重复标识")
		}
		seen[key] = true
	}
	return nil
}

func getInt(value map[string]any, key string) int {
	return gconv.Int(value[key])
}

// SaveHasOne 按主键判断一对一关联子表的新增、更新或删除。
func SaveHasOne(ctx context.Context, tx gdb.TX, page pageconfig.Page, parentID int, formData map[string]any) error {
	configured := page.Form()
	if configured == nil {
		return nil
	}
	for _, field := range configured.Fields {
		if field.Type != pageconfig.FormFieldHasOne {
			continue
		}
		childTable, _ := field.Props["table"].(string)
		foreignKey, _ := field.Props["foreignKey"].(string)
		if childTable == "" || foreignKey == "" {
			continue
		}

		raw, submitted := form.RelationInput(configured, field, formData)
		if !submitted {
			continue
		}
		childData, ok := raw.(map[string]any)
		if raw != nil && !ok {
			return exception.Errorf("%s必须是对象", field.Label)
		}
		foreignValue, err := relationForeignKey(ctx, tx, page, parentID, field)
		if err != nil {
			return err
		}
		childModel, err := source.RelationTableModel(ctx, tx, page, childTable, pageconfig.ModelWrite)
		if err != nil {
			return err
		}
		if len(childData) == 0 {
			if _, err := childModel.Clone().Where(foreignKey, foreignValue).Delete(); err != nil {
				return err
			}
			continue
		}

		clean, err := form.CleanNestedObject(ctx, field, childData)
		if err != nil {
			return err
		}
		clean[foreignKey] = foreignValue

		id := getInt(childData, "id")
		if id > 0 {
			child := childModel.Clone().WherePri(id).Where(foreignKey, foreignValue)
			existing, err := child.Clone().LockUpdate().One()
			if err != nil {
				return err
			}
			if len(existing) == 0 {
				return exception.Error("关联数据不存在或不属于当前记录")
			}
			changes := form.ChangedColumns(clean, existing)
			if len(changes) > 0 {
				if _, err := child.Data(changes).Update(); err != nil {
					return err
				}
			}
		} else {
			if _, err := childModel.Clone().Data(clean).Insert(); err != nil {
				return err
			}
		}
	}
	return nil
}

func relationForeignKey(ctx context.Context, tx gdb.TX, page pageconfig.Page, parentID int, field *pageconfig.FormField) (any, error) {
	parentKey, _ := field.Props["parentKey"].(string)
	if parentKey == "" || parentKey == "id" {
		return parentID, nil
	}
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return nil, err
	}
	if tx != nil {
		model = model.TX(tx)
	}
	value, err := model.WherePri(parentID).Value(parentKey)
	if err != nil {
		return nil, err
	}
	if value == nil || value.IsNil() {
		return nil, exception.Error("主表关联值不存在")
	}
	return value.Val(), nil
}

// ForeignKey 从已保存的主表记录推导关联子表外键值。
func ForeignKey(ctx context.Context, tx gdb.TX, page pageconfig.Page, parentID int, field *pageconfig.FormField) (any, error) {
	return relationForeignKey(ctx, tx, page, parentID, field)
}
