// ==========================================================================
// Code generated and maintained by GoFrame CLI tool style. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysScheduleLogDao is the data access object for table sys_schedule_log.
type SysScheduleLogDao struct {
	table   string
	group   string
	columns SysScheduleLogColumns
}

// SysScheduleLogColumns defines and stores column names for table sys_schedule_log.
type SysScheduleLogColumns struct {
	Id          string
	TaskCode    string
	TaskName    string
	Status      string
	TriggerType string
	StartedAt   string
	FinishedAt  string
	DurationMs  string
	Message     string
	Error       string
	CreatedAt   string
}

var sysScheduleLogColumns = SysScheduleLogColumns{
	Id:          "id",
	TaskCode:    "task_code",
	TaskName:    "task_name",
	Status:      "status",
	TriggerType: "trigger_type",
	StartedAt:   "started_at",
	FinishedAt:  "finished_at",
	DurationMs:  "duration_ms",
	Message:     "message",
	Error:       "error",
	CreatedAt:   "created_at",
}

// NewSysScheduleLogDao creates and returns a new DAO object for table data access.
func NewSysScheduleLogDao() *SysScheduleLogDao {
	return &SysScheduleLogDao{
		group:   "default",
		table:   "sys_schedule_log",
		columns: sysScheduleLogColumns,
	}
}

func (dao *SysScheduleLogDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *SysScheduleLogDao) Table() string { return dao.table }

func (dao *SysScheduleLogDao) Columns() SysScheduleLogColumns { return dao.columns }

func (dao *SysScheduleLogDao) Group() string { return dao.group }

func (dao *SysScheduleLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

func (dao *SysScheduleLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
