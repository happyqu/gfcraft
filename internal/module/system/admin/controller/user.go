package controller

import (
	"context"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	adminUser "github.com/happyqu/gfcraft/internal/module/system/service/admin/user"
)

type UserController struct{}

func NewUser() *UserController {
	return &UserController{}
}

// List 获取用户列表
func (c *UserController) List(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	return adminUser.List(ctx, req)
}

// Create 创建用户
func (c *UserController) Create(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error) {
	return adminUser.Create(ctx, req)
}

// Update 更新用户
func (c *UserController) Update(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error) {
	return adminUser.Update(ctx, req)
}

// Delete 删除用户
func (c *UserController) Delete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error) {
	return adminUser.Delete(ctx, req)
}

// Detail 获取用户详情
func (c *UserController) Detail(ctx context.Context, req *v1.UserDetailReq) (res *v1.UserDetailRes, err error) {
	return adminUser.Detail(ctx, req)
}

// Permissions 获取用户权限
func (c *UserController) Permissions(ctx context.Context, req *v1.UserPermissionsReq) (res *v1.UserPermissionsRes, err error) {
	return adminUser.Permissions(ctx, req)
}

// CurrentPermissions 获取当前登录用户权限
func (c *UserController) CurrentPermissions(ctx context.Context, req *v1.UserCurrentPermissionsReq) (res *v1.UserCurrentPermissionsRes, err error) {
	return adminUser.CurrentPermissions(ctx, req)
}

// ChangePassword 修改用户密码
func (c *UserController) ChangePassword(ctx context.Context, req *v1.UserChangePasswordReq) (res *v1.UserChangePasswordRes, err error) {
	return adminUser.ChangePassword(ctx, req)
}

// CurrentChangePassword 修改当前用户密码
func (c *UserController) CurrentChangePassword(ctx context.Context, req *v1.UserCurrentChangePasswordReq) (res *v1.UserCurrentChangePasswordRes, err error) {
	return adminUser.CurrentChangePassword(ctx, req)
}

// ChangeStatus 仅修改用户状态。
func (c *UserController) ChangeStatus(ctx context.Context, req *v1.UserChangeStatusReq) (*v1.UserChangeStatusRes, error) {
	return adminUser.ChangeStatus(ctx, req)
}
