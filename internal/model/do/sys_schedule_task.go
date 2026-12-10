// =================================================================================
// Code generated and maintained by GoFrame CLI tool style. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysScheduleTask is the golang structure of table sys_schedule_task for DAO operations like Where/Data.
type SysScheduleTask struct {
	g.Meta            `orm:"table:sys_schedule_task, do:true"`
	Id                interface{} //
	Code              interface{} //
	Name              interface{} //
	GroupName         interface{} //
	Cron              interface{} //
	Enabled           interface{} //
	Mode              interface{} //
	Times             interface{} //
	NoOverlap         interface{} //
	SingleNode        interface{} //
	MaxRuntimeSeconds interface{} //
	RunWindowStart    interface{} //
	RunWindowEnd      interface{} //
	Envs              interface{} //
	Status            interface{} //
	LastRunAt         *gtime.Time //
	NextRunAt         *gtime.Time //
	LastStatus        interface{} //
	LastMessage       interface{} //
	Remark            interface{} //
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}
