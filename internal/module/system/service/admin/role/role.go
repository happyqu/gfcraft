package role

import (
	"context"
	"regexp"
	"strconv"

	"github.com/gogf/gf/v2/database/gdb"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/access"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
)

// List 获取角色列表。
func List(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	res = &v1.RoleListRes{}

	model := dao.SysRole.Ctx(ctx)

	var status *int
	if req.Status != nil && *req.Status != "" {
		val, err := strconv.Atoi(*req.Status)
		if err != nil {
			return nil, exception.Error("status 必须是整数")
		}
		status = &val
	}

	if req.Name != "" {
		model = model.WhereLike(dao.SysRole.Columns().Name, "%"+req.Name+"%")
	}
	if req.Code != "" {
		model = model.WhereLike(dao.SysRole.Columns().Code, "%"+req.Code+"%")
	}
	if status != nil {
		model = model.Where(dao.SysRole.Columns().Status, status)
	}

	res.Total, err = model.Count()
	if err != nil {
		return nil, err
	}

	var roles []*entity.SysRole
	err = model.Page(req.Page, req.PageSize).
		Order(dao.SysRole.Columns().Id + " DESC").
		Scan(&roles)
	if err != nil {
		return nil, err
	}

	res.List = roles
	return res, nil
}

// Create 创建角色。
func Create(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.RoleCreateRes, error) { return Create(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:role:create"); err != nil {
		return nil, err
	}
	res = &v1.RoleCreateRes{}
	code, err := validateRoleCode(req.Code)
	if err != nil {
		return nil, err
	}
	req.Code = code
	if err = checkRoleCode(ctx, code, 0); err != nil {
		return nil, err
	}

	err = coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := dao.SysRole.Ctx(ctx).TX(tx).Data(do.SysRole{
			Name:   req.Name,
			Code:   req.Code,
			Status: req.Status,
		}).Insert()
		if err != nil {
			return err
		}

		roleId, err := result.LastInsertId()
		if err != nil {
			return err
		}
		res.Id = int(roleId)

		if len(req.MenuIds) > 0 {
			for _, menuId := range req.MenuIds {
				_, err = dao.SysRoleMenu.Ctx(ctx).TX(tx).Data(do.SysRoleMenu{
					RoleId: res.Id,
					MenuId: menuId,
				}).Insert()
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	return res, err
}

// Copy 在同一个权限事务中复制角色的后台权限和菜单关联。
func Copy(ctx context.Context, sourceID int, req *v1.RoleCreateReq) error {
	if req.Status != 0 && req.Status != 1 {
		return exception.Error("status 必须为 0 或 1")
	}
	return coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := access.CheckOperation(ctx, "admin:sys:role:create", "admin:sys:role:update"); err != nil {
			return err
		}
		var source *entity.SysRole
		if err := dao.SysRole.Ctx(ctx).TX(tx).Where(dao.SysRole.Columns().Id, sourceID).Scan(&source); err != nil {
			return err
		}
		if source == nil {
			return exception.Error("原角色不存在")
		}
		// 复制和直接授权使用同一权限边界，不能借复制绕过原角色的管理限制。
		if err := access.CheckRole(ctx, source.Code); err != nil {
			return err
		}
		permissions, err := coreCasbin.Permissions(ctx, source.Code)
		if err != nil {
			return err
		}
		permissions, err = access.NormalizePermissions(permissions)
		if err != nil {
			return err
		}

		cols := dao.SysRoleMenu.Columns()
		menuIDs, err := dao.SysRoleMenu.Ctx(ctx).TX(tx).Where(cols.RoleId, sourceID).Distinct().Array(cols.MenuId)
		if err != nil {
			return err
		}
		input := *req
		input.MenuIds = nil
		if err = menuIDs.Scan(&input.MenuIds); err != nil {
			return err
		}
		if _, err = Create(ctx, &input); err != nil {
			return err
		}
		return coreCasbin.AdminScope().SetPermissions(ctx, input.Code, permissions...)
	})
}

// Update 更新角色。
func Update(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.RoleUpdateRes, error) { return Update(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:role:update"); err != nil {
		return nil, err
	}
	res = &v1.RoleUpdateRes{}
	code, err := validateRoleCode(req.Code)
	if err != nil {
		return nil, err
	}
	req.Code = code
	var role *entity.SysRole
	if err = dao.SysRole.Ctx(ctx).Where("id", req.Id).Scan(&role); err != nil {
		return nil, err
	}
	if role == nil {
		return nil, exception.Error("角色不存在")
	}
	if err = access.CheckRole(ctx, role.Code); err != nil {
		return nil, err
	}
	if role.Code == "admin:administrator" && (code != "admin:administrator" || req.Status != 1) {
		return nil, exception.Error("不能更改或禁用内置超级管理员角色")
	}
	if err = checkRoleCode(ctx, code, req.Id); err != nil {
		return nil, err
	}
	err = coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.SysRole.Ctx(ctx).Where("id", req.Id).Data(do.SysRole{Name: req.Name, Code: code, Status: req.Status}).Update(); err != nil {
			return err
		}
		oldKey := "role:" + role.Code
		newKey := "role:" + code
		if oldKey != newKey {
			// 同时迁移角色策略和主体关联，保留原有菜单授权。
			for _, field := range []string{"v0", "v1"} {
				if _, err := dao.CasbinRule.Ctx(ctx).Where(field, oldKey).Data(field, newKey).Update(); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return res, err
}

// Delete 删除角色。
func Delete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.RoleDeleteRes, error) { return Delete(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:role:delete"); err != nil {
		return nil, err
	}
	res = &v1.RoleDeleteRes{}

	var role *entity.SysRole
	err = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, req.Id).Scan(&role)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, exception.Error("角色不存在")
	}

	if role.Code == "admin:administrator" {
		return nil, exception.Error("不能删除内置超级管理员角色")
	}
	if err = access.CheckRole(ctx, role.Code); err != nil {
		return nil, err
	}

	count, err := dao.SysUserRole.Ctx(ctx).
		Where(dao.SysUserRole.Columns().RoleId, req.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.Error("该角色下存在用户,无法删除")
	}

	err = coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysRole.Ctx(ctx).
			Where(dao.SysRole.Columns().Id, req.Id).
			Delete()
		if err != nil {
			return err
		}

		err = coreCasbin.DeleteRole(ctx, role.Code)
		if err != nil {
			return err
		}

		_, err = dao.SysRoleMenu.Ctx(ctx).
			Where(dao.SysRoleMenu.Columns().RoleId, req.Id).
			Delete()
		if err != nil {
			return err
		}

		return nil
	})

	return res, err
}

// Detail 获取角色详情。
func Detail(ctx context.Context, req *v1.RoleDetailReq) (res *v1.RoleDetailRes, err error) {
	res = &v1.RoleDetailRes{}

	var role *entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Id, req.Id).
		Scan(&role)
	if err != nil {
		return nil, err
	}

	if role == nil {
		return nil, exception.Error("角色不存在")
	}

	var menuIds []int
	menuArray, err := dao.SysRoleMenu.Ctx(ctx).
		Where(dao.SysRoleMenu.Columns().RoleId, req.Id).
		Array(dao.SysRoleMenu.Columns().MenuId)
	if err != nil {
		return nil, err
	}
	menuArray.Scan(&menuIds)

	res.Role = role
	res.MenuIds = menuIds

	return res, nil
}

// AssignPermissions 为角色分配权限。
func AssignPermissions(ctx context.Context, req *v1.RoleAssignPermissionsReq) (res *v1.RoleAssignPermissionsRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.RoleAssignPermissionsRes, error) { return AssignPermissions(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:role:update"); err != nil {
		return nil, err
	}
	res = &v1.RoleAssignPermissionsRes{}
	admin := coreCasbin.AdminScope()

	var role *entity.SysRole
	err = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, req.Id).Scan(&role)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, exception.Error("角色不存在")
	}

	if err = access.CheckRole(ctx, role.Code); err != nil {
		return nil, err
	}
	permissions, err := access.NormalizePermissions(req.Permissions)
	if err != nil {
		return nil, err
	}
	if err = access.CheckPermissions(ctx, permissions); err != nil {
		return nil, err
	}
	if role.Code == "admin:administrator" && !coreCasbin.HasAdminAll(permissions) {
		return nil, exception.Error("内置超级管理员角色必须保留后台超级权限")
	}
	req.Permissions = permissions

	err = coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = admin.SetPermissions(ctx, role.Code, req.Permissions...)
		if err != nil {
			return err
		}

		_, err = dao.SysRoleMenu.Ctx(ctx).
			Where(dao.SysRoleMenu.Columns().RoleId, req.Id).
			Delete()
		if err != nil {
			return err
		}

		if coreCasbin.HasAdminAll(req.Permissions) {
			return nil
		}

		if len(req.MenuIds) > 0 {
			for _, menuId := range req.MenuIds {
				_, err = dao.SysRoleMenu.Ctx(ctx).Data(do.SysRoleMenu{
					RoleId: req.Id,
					MenuId: menuId,
				}).Insert()
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	return res, err
}

// Permissions 获取角色权限。
func Permissions(ctx context.Context, req *v1.RolePermissionsReq) (res *v1.RolePermissionsRes, err error) {
	res = &v1.RolePermissionsRes{}

	var role *entity.SysRole
	err = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, req.Id).Scan(&role)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, exception.Error("角色不存在")
	}

	permissions, err := coreCasbin.Permissions(ctx, role.Code)
	if err != nil {
		return nil, err
	}

	res.Permissions = permissions

	var menuIds []int
	menuArray, err := dao.SysRoleMenu.Ctx(ctx).
		Where(dao.SysRoleMenu.Columns().RoleId, req.Id).
		Array(dao.SysRoleMenu.Columns().MenuId)
	if err != nil {
		return nil, err
	}
	menuArray.Scan(&menuIds)
	res.MenuIds = menuIds

	return res, nil
}

// CustomPermissionOptions 获取可选择的特殊权限。
func CustomPermissionOptions(ctx context.Context, req *v1.RoleCustomPermissionOptionsReq) (res *v1.RoleCustomPermissionOptionsRes, err error) {
	res = &v1.RoleCustomPermissionOptionsRes{}

	var permissions []*entity.SysPermission
	err = dao.SysPermission.Ctx(ctx).
		OrderAsc(dao.SysPermission.Columns().Code).
		Scan(&permissions)
	if err != nil {
		return nil, err
	}

	res.List = permissions
	return res, nil
}

var roleCodePattern = regexp.MustCompile(`^admin:[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func validateRoleCode(code string) (string, error) {
	if len(code) > 50 || !roleCodePattern.MatchString(code) {
		return "", exception.Error("角色编码必须使用 admin: 前缀，名称只能包含字母、数字、下划线和短横线")
	}
	return code, nil
}

func checkRoleCode(ctx context.Context, code string, exceptID int) error {
	model := dao.SysRole.Ctx(ctx).Unscoped().Where("code", code)
	if exceptID > 0 {
		model = model.WhereNot("id", exceptID)
	}
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return exception.Error("角色编码已存在")
	}
	return nil
}

// ChangeStatus 仅修改角色状态，保留资料和全部授权。
func ChangeStatus(ctx context.Context, req *v1.RoleChangeStatusReq) (*v1.RoleChangeStatusRes, error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.RoleChangeStatusRes, error) { return ChangeStatus(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:role:update"); err != nil {
		return nil, err
	}
	if req.Status == nil || (*req.Status != 0 && *req.Status != 1) {
		return nil, exception.Error("status 必须为 0 或 1")
	}
	var role *entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Where("id", req.Id).Scan(&role); err != nil {
		return nil, err
	}
	if role == nil {
		return nil, exception.Error("角色不存在")
	}
	if err := access.CheckRole(ctx, role.Code); err != nil {
		return nil, err
	}
	if role.Code == "admin:administrator" && *req.Status == 0 {
		return nil, exception.Error("不能禁用内置超级管理员角色")
	}
	if _, err := dao.SysRole.Ctx(ctx).Where("id", req.Id).Data("status", *req.Status).Update(); err != nil {
		return nil, err
	}
	return &v1.RoleChangeStatusRes{}, nil
}
