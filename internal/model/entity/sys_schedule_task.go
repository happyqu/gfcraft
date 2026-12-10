// =================================================================================
// Code generated and maintained by GoFrame CLI tool style. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// SysScheduleTask is the golang structure for table sys_schedule_task.
type SysScheduleTask struct {
	Id                uint        `json:"id"                orm:"id"                  ` //
	Code              string      `json:"code"              orm:"code"                ` //
	Name              string      `json:"name"              orm:"name"                ` //
	GroupName         string      `json:"groupName"         orm:"group_name"          ` //
	Cron              string      `json:"cron"              orm:"cron"                ` //
	Enabled           int         `json:"enabled"           orm:"enabled"             ` //
	Mode              string      `json:"mode"              orm:"mode"                ` //
	Times             int         `json:"times"             orm:"times"               ` //
	NoOverlap         int         `json:"noOverlap"         orm:"no_overlap"          ` //
	SingleNode        int         `json:"singleNode"        orm:"single_node"         ` //
	MaxRuntimeSeconds int         `json:"maxRuntimeSeconds" orm:"max_runtime_seconds" ` //
	RunWindowStart    string      `json:"runWindowStart"    orm:"run_window_start"    ` //
	RunWindowEnd      string      `json:"runWindowEnd"      orm:"run_window_end"      ` //
	Envs              string      `json:"envs"              orm:"envs"                ` //
	Status            string      `json:"status"            orm:"status"              ` //
	LastRunAt         *gtime.Time `json:"lastRunAt"         orm:"last_run_at"         ` //
	NextRunAt         *gtime.Time `json:"nextRunAt"         orm:"next_run_at"         ` //
	LastStatus        string      `json:"lastStatus"        orm:"last_status"         ` //
	LastMessage       string      `json:"lastMessage"       orm:"last_message"        ` //
	Remark            string      `json:"remark"            orm:"remark"              ` //
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          ` //
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          ` //
}
