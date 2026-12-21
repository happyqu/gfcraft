package pageconfig

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
)

type Query struct {
	DaoValue       any
	TableValue     string
	GroupValue     string
	AliasValue     string
	SelectValues   []string
	JoinValues     []Join
	UsingValue     func(context.Context, *gdb.Model) (*gdb.Model, error)
	DefaultSortBy  string
	DefaultSortDir string
}

func NewQuery(dao any) *Query {
	return &Query{DaoValue: dao}
}

func (q *Query) Table(table string) *Query {
	q.TableValue = table
	return q
}

// Group overrides the read source group without changing the write DAO.
func (q *Query) Group(group string) *Query {
	q.GroupValue = group
	return q
}

func (q *Query) Alias(alias string) *Query {
	q.AliasValue = alias
	return q
}

func (q *Query) Select(fields ...string) *Query {
	q.SelectValues = append(q.SelectValues, fields...)
	return q
}

func (q *Query) LeftJoin(table, on string) *Query {
	q.JoinValues = append(q.JoinValues, Join{Type: "left", Table: table, On: on})
	return q
}

// Using customizes the read model after declarative joins and before Scope.
// Return the model without executing it; framework filters, sorting and paging follow.
func (q *Query) Using(handler func(context.Context, *gdb.Model) (*gdb.Model, error)) *Query {
	q.UsingValue = handler
	return q
}

func (q *Query) DefaultSort(field, direction string) *Query {
	q.DefaultSortBy = field
	q.DefaultSortDir = direction
	return q
}

type Join struct {
	Type  string
	Table string
	On    string
}
