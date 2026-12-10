package controller

import (
	"context"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	adminRole "github.com/happyqu/gfcraft/internal/module/system/service/admin/role"
)

type RoleController struct{}

func NewRole() *RoleController {
	return &RoleController{}
}

// List 获取角色列表
func (c *RoleController) List(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	return adminRole.List(ctx, req)
}

// Create 创建角色
func (c *RoleController) Create(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error) {
	return adminRole.Create(ctx, req)
}

// Update 更新角色
func (c *RoleController) Update(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error) {
	return adminRole.Update(ctx, req)
}

// Delete 删除角色
func (c *RoleController) Delete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error) {
	return adminRole.Delete(ctx, req)
}

// Detail 获取角色详情
func (c *RoleController) Detail(ctx context.Context, req *v1.RoleDetailReq) (res *v1.RoleDetailRes, err error) {
	return adminRole.Detail(ctx, req)
}

// AssignPermissions 为角色分配权限
func (c *RoleController) AssignPermissions(ctx context.Context, req *v1.RoleAssignPermissionsReq) (res *v1.RoleAssignPermissionsRes, err error) {
	return adminRole.AssignPermissions(ctx, req)
}

// Permissions 获取角色权限
func (c *RoleController) Permissions(ctx context.Context, req *v1.RolePermissionsReq) (res *v1.RolePermissionsRes, err error) {
	return adminRole.Permissions(ctx, req)
}

// CustomPermissionOptions 获取可选择的特殊权限
func (c *RoleController) CustomPermissionOptions(ctx context.Context, req *v1.RoleCustomPermissionOptionsReq) (res *v1.RoleCustomPermissionOptionsRes, err error) {
	return adminRole.CustomPermissionOptions(ctx, req)
}

// ChangeStatus 仅修改角色状态。
func (c *RoleController) ChangeStatus(ctx context.Context, req *v1.RoleChangeStatusReq) (*v1.RoleChangeStatusRes, error) {
	return adminRole.ChangeStatus(ctx, req)
}
