package pageconfig

import "strings"

const (
	FilterSearchParam = "_search"
	FilterScopeParam  = "_scope"
)

// DefaultSort 返回页面声明的默认排序。
func DefaultSort(page Page) (string, string) {
	if query := ExplicitQuery(page); query != nil && query.DefaultSortBy != "" {
		return query.DefaultSortBy, NormalizeSortDir(query.DefaultSortDir)
	}
	if grid := page.Grid(); grid != nil && grid.DefaultSortBy != "" {
		return grid.DefaultSortBy, NormalizeSortDir(grid.DefaultSortDir)
	}
	if query := DefaultDaoQuery(page); query != nil && query.DefaultSortBy != "" {
		return query.DefaultSortBy, NormalizeSortDir(query.DefaultSortDir)
	}
	return "", ""
}

// SortableColumn 返回客户端排序字段对应的数据库列及是否允许排序。
func SortableColumn(page Page, fieldName string) (string, bool) {
	grid := page.Grid()
	if grid == nil {
		return "", false
	}
	for _, column := range grid.Columns {
		if clientFieldName(column.Name) == fieldName || FieldColumn(column.Field) == fieldName {
			return QueryMainColumn(page, column.Field), column.SortableValue || IsDefaultSortField(grid.DefaultSortBy, fieldName)
		}
	}
	if query := ConfiguredQuery(page); query != nil && IsDefaultSortField(query.DefaultSortBy, fieldName) {
		return QueryMainColumnName(page, query.DefaultSortBy), true
	}
	return "", false
}

// IsDefaultSortField 判断字段是否与默认排序字段一致。
func IsDefaultSortField(defaultSortBy, fieldName string) bool {
	if defaultSortBy == "" || fieldName == "" {
		return false
	}
	return defaultSortBy == fieldName || clientFieldName(defaultSortBy) == fieldName
}

// QueryMainColumn 返回字段在主查询中的列名。
func QueryMainColumn(page Page, field Field) string {
	return QueryMainColumnName(page, FieldColumn(field))
}

// QueryMainColumnName 按别名或 Join 情况补全主表列名。
func QueryMainColumnName(page Page, column string) string {
	if column == "" || strings.Contains(column, ".") {
		return column
	}
	configured := ConfiguredQuery(page)
	if configured == nil {
		return column
	}
	if configured.AliasValue != "" {
		return configured.AliasValue + "." + column
	}
	if len(configured.JoinValues) == 0 {
		return column
	}
	if table := ResolveQuerySource(page, configured).TableName(page); table != "" {
		return table + "." + column
	}
	return column
}

// ConfiguredQuery 返回显式 Query 或基于 DAO 的默认 Query。
func ConfiguredQuery(page Page) *Query {
	if query := ExplicitQuery(page); query != nil {
		return query
	}
	return DefaultDaoQuery(page)
}

// ExplicitQuery 返回页面显式声明的 Query。
func ExplicitQuery(page Page) *Query {
	queryPage, ok := page.(QueryPage)
	if !ok {
		return nil
	}
	return queryPage.Query()
}

// DefaultDaoQuery 为提供 DAO 的页面创建默认倒序查询。
func DefaultDaoQuery(page Page) *Query {
	daoPage, ok := page.(DaoPage)
	if !ok || daoPage.Dao() == nil {
		return nil
	}
	return NewQuery(daoPage.Dao()).DefaultSort("id", "desc")
}

// QuerySource 描述页面的有效读取数据源。
type QuerySource struct {
	DAO           any
	TableOverride string
	Group         string
}

// ResolveQuerySource 用显式读取配置覆盖页面默认 DAO。
func ResolveQuerySource(page Page, configured *Query) QuerySource {
	var source QuerySource
	if daoPage, ok := page.(DaoPage); ok {
		source.DAO = daoPage.Dao()
	}
	if configured != nil {
		if configured.DaoValue != nil {
			source.DAO = configured.DaoValue
		}
		source.TableOverride, source.Group = configured.TableValue, configured.GroupValue
	}
	return source
}

// TableName 为 SQL 列限定和读范围回调提供同一个主表名。
func (source QuerySource) TableName(page Page) string {
	if source.TableOverride != "" {
		return source.TableOverride
	}
	if dao, ok := source.DAO.(tableDao); ok {
		return dao.Table()
	}
	return page.Table()
}

// NormalizeSortDir 将常见排序方向规范化为 asc 或 desc。
func NormalizeSortDir(direction string) string {
	switch direction {
	case "asc", "ascending":
		return "asc"
	case "desc", "descending":
		return "desc"
	default:
		return ""
	}
}
