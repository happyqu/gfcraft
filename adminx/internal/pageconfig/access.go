package pageconfig

import "github.com/happyqu/gfcraft/adminx/internal/fields"

// FieldAccess 声明字段或操作需要的已有权限码或后台角色。
type FieldAccess = fields.FieldAccess

// FieldViewRule 保存一个来源字段的查看与修改规则。
type FieldViewRule struct {
	View  FieldAccess
	Write *FieldAccess
}

// Roles 允许任意一个指定的启用后台角色。
func Roles(roleCodes ...string) FieldAccess {
	return FieldAccess{Roles: roleCodes}
}

// Permission 使用后台权限码声明访问规则。
func Permission(code string) FieldAccess {
	return FieldAccess{Permission: code}
}
