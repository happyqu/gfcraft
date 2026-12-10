// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLoginIpRule is the golang structure of table sys_login_ip_rule for DAO operations like Where/Data.
type SysLoginIpRule struct {
	g.Meta      `orm:"table:sys_login_ip_rule, do:true"`
	Id          interface{} //
	RuleType    interface{} //
	IpRule      interface{} //
	Description interface{} //
	Status      interface{} //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
}
