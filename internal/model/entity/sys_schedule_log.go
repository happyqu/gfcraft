// =================================================================================
// Code generated and maintained by GoFrame CLI tool style. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// SysScheduleLog is the golang structure for table sys_schedule_log.
type SysScheduleLog struct {
	Id          uint        `json:"id"          orm:"id"           ` //
	TaskCode    string      `json:"taskCode"    orm:"task_code"    ` //
	TaskName    string      `json:"taskName"    orm:"task_name"    ` //
	Status      string      `json:"status"      orm:"status"       ` //
	TriggerType string      `json:"triggerType" orm:"trigger_type" ` //
	StartedAt   *gtime.Time `json:"startedAt"   orm:"started_at"   ` //
	FinishedAt  *gtime.Time `json:"finishedAt"  orm:"finished_at"  ` //
	DurationMs  int         `json:"durationMs"  orm:"duration_ms"  ` //
	Message     string      `json:"message"     orm:"message"      ` //
	Error       string      `json:"error"       orm:"error"        ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
}
