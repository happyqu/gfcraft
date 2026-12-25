// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure of table sys_user for DAO operations like Where/Data.
type SysUser struct {
	g.Meta            `orm:"table:sys_user, do:true"`
	Id                interface{} //
	Username          interface{} // Username
	Password          interface{} // Password
	Nickname          interface{} // Nickname
	Avatar            interface{} // Avatar URL
	Email             interface{} // Email
	Phone             interface{} // Phone number
	LoginFailures     interface{}
	PasswordChangedAt *gtime.Time
	IsFrozen          interface{}
	Status            interface{} // Status: 1:Enabled, 0:Disabled
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
	DeletedAt         *gtime.Time // 删除时间
}
