// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysScheduleRequestDao is the data access object for the table sys_schedule_request.
type SysScheduleRequestDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  SysScheduleRequestColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// SysScheduleRequestColumns defines and stores column names for the table sys_schedule_request.
type SysScheduleRequestColumns struct {
	Id          string //
	TaskCode    string //
	Status      string //
	Message     string //
	CreatedAt   string //
	StartedAt   string //
	FinishedAt  string //
	HeartbeatAt string //
}

// sysScheduleRequestColumns holds the columns for the table sys_schedule_request.
var sysScheduleRequestColumns = SysScheduleRequestColumns{
	Id:          "id",
	TaskCode:    "task_code",
	Status:      "status",
	Message:     "message",
	CreatedAt:   "created_at",
	StartedAt:   "started_at",
	FinishedAt:  "finished_at",
	HeartbeatAt: "heartbeat_at",
}

// NewSysScheduleRequestDao creates and returns a new DAO object for table data access.
func NewSysScheduleRequestDao(handlers ...gdb.ModelHandler) *SysScheduleRequestDao {
	return &SysScheduleRequestDao{
		group:    "default",
		table:    "sys_schedule_request",
		columns:  sysScheduleRequestColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysScheduleRequestDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysScheduleRequestDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysScheduleRequestDao) Columns() SysScheduleRequestColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysScheduleRequestDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysScheduleRequestDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *SysScheduleRequestDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
