package query

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

func CheckTrashMode(ctx context.Context, page pageconfig.Page, mode string) error {
	switch mode {
	case "", "normal":
		return nil
	case "deleted", "all":
		if !access.CanViewTrash(ctx, page) {
			return exception.Error("无权查看已删除数据", 403)
		}
		return nil
	default:
		return exception.Error("删除状态无效")
	}
}

const DeleteAlias = "adminx_deleted_at"

// DeleteField 与 GoFrame 的时间列和整数时间戳两种软删除约定保持一致。
type DeleteField struct {
	Name        string
	ActiveValue any
	boolean     bool
	db          gdb.DB
}

func ResolveDeleteField(ctx context.Context, db gdb.DB, model *gdb.Model, table string) (DeleteField, error) {
	cfg := db.GetConfig()
	if cfg.TimeMaintainDisabled || table == "" {
		return DeleteField{}, exception.Error("数据源未启用软删除")
	}
	fields, err := model.TableFields(table)
	if err != nil {
		return DeleteField{}, err
	}
	names := []string{"deleted_at", "delete_at"}
	if cfg.DeletedAt != "" {
		names = []string{cfg.DeletedAt}
	}
	normalize := func(name string) string { return strings.ToLower(strings.ReplaceAll(name, "_", "")) }
	for _, candidate := range names {
		name := candidate
		if fields[name] == nil {
			for key := range fields {
				if normalize(key) == normalize(candidate) {
					name = key
					break
				}
			}
		}
		field := fields[name]
		if field == nil {
			continue
		}
		kind, err := db.CheckLocalTypeForField(ctx, field.Type, nil)
		if err != nil {
			return DeleteField{}, err
		}
		switch kind {
		case gdb.LocalTypeTime, gdb.LocalTypeDate, gdb.LocalTypeDatetime:
			return DeleteField{Name: name, db: db}, nil
		case gdb.LocalTypeInt, gdb.LocalTypeUint, gdb.LocalTypeInt64, gdb.LocalTypeUint64, gdb.LocalTypeBool:
			return DeleteField{Name: name, db: db, ActiveValue: 0, boolean: kind == gdb.LocalTypeBool}, nil
		default:
			return DeleteField{}, exception.Error("不支持该软删除字段类型")
		}
	}
	return DeleteField{}, exception.Error("主表未找到软删除字段")
}

func (field DeleteField) SameDatabase(other DeleteField) bool {
	return field.db != nil && other.db != nil && field.db.GetCore() == other.db.GetCore()
}

func (field DeleteField) IsDeleted(value *gvar.Var) bool {
	if value == nil || value.IsNil() {
		return false
	}
	if field.boolean {
		return value.Bool()
	}
	return field.ActiveValue == nil || value.Int64() != 0
}

func (field DeleteField) DisplayTime(value *gvar.Var) string {
	if field.boolean {
		return ""
	}
	if field.ActiveValue == nil {
		return value.String()
	}
	return gtime.NewFromTimeStamp(value.Int64()).String()
}

func (field DeleteField) deleted(model *gdb.Model, column string) *gdb.Model {
	if field.ActiveValue == nil {
		return model.WhereNotNull(column)
	}
	return model.WhereNot(column, field.ActiveValue)
}

// joinedDeleteConditions 只取 GoFrame 在业务 WHERE 之后追加的软删除条件。
// 用副本的 WHERE 和 GROUP BY 标记边界，Builder 仅编译子查询，不执行 SQL。
// GoFrame 会把主表条件放在第一项。格式不符时拒绝放开过滤。
func joinedDeleteConditions(model *gdb.Model, field DeleteField, qualifier string) (string, error) {
	const marker = "1=1 /*adminx_soft_scope*/"
	probe := model.Clone().Where(marker).Group("1")
	sql, _ := model.Builder().WhereExists(probe).Build()
	pos := strings.LastIndex(sql, marker)
	invalid := exception.Error("无法确认关联查询的软删除条件")
	if pos < 0 {
		return "", invalid
	}
	tail, _, ok := strings.Cut(sql[pos+len(marker):], " GROUP BY ")
	if !ok {
		return "", invalid
	}
	conditions, ok := strings.CutPrefix(strings.TrimLeft(tail, ")"), " AND ")
	if !ok {
		return "", invalid
	}
	main, joins, _ := strings.Cut(conditions, " AND ")
	expected := model.QuoteWord(field.Name)
	if field.ActiveValue == nil {
		expected += " IS NULL"
	} else {
		expected += "=0"
	}
	if main != expected && main != model.QuoteWord(qualifier)+"."+expected {
		return "", invalid
	}
	return joins, nil
}

// NewListModel 始终在 DAO 提供的模型上执行，保留其 Hook 和连接。
func NewListModel(ctx context.Context, page pageconfig.Page, mode string) (*gdb.Model, DeleteField, error) {
	if err := CheckTrashMode(ctx, page, mode); err != nil {
		return nil, DeleteField{}, err
	}
	if mode == "" || mode == "normal" {
		model, err := NewModel(ctx, page)
		return model, DeleteField{}, err
	}
	q := pageconfig.ConfiguredQuery(page)
	resolved := pageconfig.ResolveQuerySource(page, q)
	db, err := source.TrashDatabase(page, resolved)
	if err != nil {
		return nil, DeleteField{}, err
	}
	base, err := source.Model(ctx, page, resolved.DAO, resolved.TableOverride, resolved.Group)
	if err != nil {
		return nil, DeleteField{}, err
	}
	table := resolved.TableName(page)
	field, err := ResolveDeleteField(ctx, db, base, table)
	if err != nil {
		return nil, DeleteField{}, err
	}
	model, err := applyReadScope(ctx, page, q, resolved, base)
	if err != nil {
		return nil, DeleteField{}, err
	}
	_, scoped := page.(pageconfig.ScopePage)
	if scoped || (q != nil && (len(q.JoinValues) > 0 || q.UsingValue != nil)) {
		qualifier := table
		if q != nil && q.AliasValue != "" {
			qualifier = q.AliasValue
		}
		joins, err := joinedDeleteConditions(model, field, qualifier)
		if err != nil {
			return nil, DeleteField{}, err
		}
		if joins != "" {
			model = model.Where(joins)
		}
	}
	model = model.Unscoped()
	if mode == "deleted" {
		model = field.deleted(model, pageconfig.QueryMainColumnName(page, field.Name))
	}
	return model, field, nil
}
