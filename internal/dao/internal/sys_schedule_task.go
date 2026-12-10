// ==========================================================================
// Code generated and maintained by GoFrame CLI tool style. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysScheduleTaskDao is the data access object for table sys_schedule_task.
type SysScheduleTaskDao struct {
	table   string
	group   string
	columns SysScheduleTaskColumns
}

// SysScheduleTaskColumns defines and stores column names for table sys_schedule_task.
type SysScheduleTaskColumns struct {
	Id                string
	Code              string
	Name              string
	GroupName         string
	Cron              string
	Enabled           string
	Mode              string
	Times             string
	NoOverlap         string
	SingleNode        string
	MaxRuntimeSeconds string
	RunWindowStart    string
	RunWindowEnd      string
	Envs              string
	Status            string
	LastRunAt         string
	NextRunAt         string
	LastStatus        string
	LastMessage       string
	Remark            string
	CreatedAt         string
	UpdatedAt         string
}

var sysScheduleTaskColumns = SysScheduleTaskColumns{
	Id:                "id",
	Code:              "code",
	Name:              "name",
	GroupName:         "group_name",
	Cron:              "cron",
	Enabled:           "enabled",
	Mode:              "mode",
	Times:             "times",
	NoOverlap:         "no_overlap",
	SingleNode:        "single_node",
	MaxRuntimeSeconds: "max_runtime_seconds",
	RunWindowStart:    "run_window_start",
	RunWindowEnd:      "run_window_end",
	Envs:              "envs",
	Status:            "status",
	LastRunAt:         "last_run_at",
	NextRunAt:         "next_run_at",
	LastStatus:        "last_status",
	LastMessage:       "last_message",
	Remark:            "remark",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewSysScheduleTaskDao creates and returns a new DAO object for table data access.
func NewSysScheduleTaskDao() *SysScheduleTaskDao {
	return &SysScheduleTaskDao{
		group:   "default",
		table:   "sys_schedule_task",
		columns: sysScheduleTaskColumns,
	}
}

func (dao *SysScheduleTaskDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *SysScheduleTaskDao) Table() string { return dao.table }

func (dao *SysScheduleTaskDao) Columns() SysScheduleTaskColumns { return dao.columns }

func (dao *SysScheduleTaskDao) Group() string { return dao.group }

func (dao *SysScheduleTaskDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

func (dao *SysScheduleTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
