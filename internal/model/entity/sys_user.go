// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure for table sys_user.
type SysUser struct {
	Id                int         `json:"id"        orm:"id"         ` //
	Username          string      `json:"username"  orm:"username"   ` // Username
	Password          string      `json:"password"  orm:"password"   ` // Password
	Nickname          string      `json:"nickname"  orm:"nickname"   ` // Nickname
	Avatar            string      `json:"avatar"    orm:"avatar"     ` // Avatar URL
	Email             string      `json:"email"     orm:"email"      ` // Email
	Phone             string      `json:"phone"     orm:"phone"      ` // Phone number
	LoginFailures     int         `json:"-" orm:"login_failures"`
	PasswordChangedAt *gtime.Time `json:"-" orm:"password_changed_at"`
	IsFrozen          int         `json:"isFrozen" orm:"is_frozen"`
	Status            int         `json:"status"    orm:"status"     ` // Status: 1:Enabled, 0:Disabled
	CreatedAt         *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt         *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
	DeletedAt         *gtime.Time `json:"deletedAt" orm:"deleted_at" ` // 删除时间
}
