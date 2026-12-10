// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// SysLoginIpRule is the golang structure for table sys_login_ip_rule.
type SysLoginIpRule struct {
	Id          uint        `json:"id"          orm:"id"          ` //
	RuleType    string      `json:"ruleType"    orm:"rule_type"   ` //
	IpRule      string      `json:"ipRule"      orm:"ip_rule"     ` //
	Description string      `json:"description" orm:"description" ` //
	Status      int         `json:"status"      orm:"status"      ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  ` //
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  ` //
}
