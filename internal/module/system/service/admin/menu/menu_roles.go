package menu

// 菜单角色：角色关联查询、分配与权限比对。

import (
	"context"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/access"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
)

// Roles 获取菜单关联角色。
func Roles(ctx context.Context, req *v1.MenuRolesReq) (res *v1.MenuRolesRes, err error) {
	res = &v1.MenuRolesRes{
		List:            make([]*v1.MenuRoleItem, 0),
		SelectedRoleIds: make([]int, 0),
	}

	var menu *entity.SysMenu
	err = dao.SysMenu.Ctx(ctx).
		Where(dao.SysMenu.Columns().Id, req.Id).
		Scan(&menu)
	if err != nil {
		return nil, err
	}
	if menu == nil {
		return nil, exception.Error("菜单不存在")
	}

	roleIdArray, err := dao.SysRoleMenu.Ctx(ctx).
		Where(dao.SysRoleMenu.Columns().MenuId, req.Id).
		Array(dao.SysRoleMenu.Columns().RoleId)
	if err != nil {
		return nil, err
	}

	selectedRoleIds := make([]int, 0)
	selectedRoleIdMap := make(map[int]bool)
	roleIdArray.Scan(&selectedRoleIds)
	for _, roleId := range selectedRoleIds {
		selectedRoleIdMap[roleId] = true
	}

	var roles []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		OrderAsc(dao.SysRole.Columns().Id).
		Scan(&roles)
	if err != nil {
		return nil, err
	}

	for _, role := range roles {
		if role == nil {
			continue
		}
		permissions, err := coreCasbin.Permissions(ctx, role.Code)
		if err != nil {
			return nil, err
		}
		super := coreCasbin.HasAdminAll(permissions)
		menuPermissions := filterMenuPermissions(menu, permissions)
		if super {
			menuPermissions = menuPermissionCodes(menu)
		}
		res.List = append(res.List, &v1.MenuRoleItem{
			Id:          role.Id,
			Name:        role.Name,
			Code:        role.Code,
			Status:      role.Status,
			Selected:    selectedRoleIdMap[role.Id] || len(menuPermissions) > 0 || super,
			Super:       super,
			Permissions: menuPermissions,
		})
	}
	res.SelectedRoleIds = selectedRoleIds

	return res, nil
}

// AssignRoles 为菜单分配角色。
func AssignRoles(ctx context.Context, req *v1.MenuAssignRolesReq) (res *v1.MenuAssignRolesRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.MenuAssignRolesRes, error) { return AssignRoles(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:menu:update"); err != nil {
		return nil, err
	}
	var menu *entity.SysMenu
	if err := dao.SysMenu.Ctx(ctx).Where("id", req.Id).Scan(&menu); err != nil {
		return nil, err
	}
	if menu == nil {
		return nil, exception.Error("菜单不存在")
	}
	roleIDs := uniqueInts(req.RoleIds)
	if len(roleIDs) != len(req.RoleIds) {
		return nil, exception.Error("存在无效角色")
	}
	permissionMap, err := normalizeMenuRolePermissionMap(menu, req.RolePermissions)
	if err != nil {
		return nil, err
	}
	currentIDs, err := dao.SysRoleMenu.Ctx(ctx).Where("menu_id", req.Id).Array("role_id")
	if err != nil {
		return nil, err
	}
	var currentRoleIDs []int
	if err := currentIDs.Scan(&currentRoleIDs); err != nil {
		return nil, err
	}
	candidates := uniqueInts(append(append(append([]int{}, roleIDs...), currentRoleIDs...), rolePermissionRoleIds(req.RolePermissions)...))
	var roles []*entity.SysRole
	if len(candidates) > 0 {
		if err := dao.SysRole.Ctx(ctx).WhereIn("id", candidates).Scan(&roles); err != nil {
			return nil, err
		}
		if len(roles) != len(candidates) {
			return nil, exception.Error("存在无效角色")
		}
	}
	currentSet, selectedSet := intSet(currentRoleIDs), intSet(roleIDs)
	menuPermissions := stringSet(menuPermissionCodes(menu))
	for _, role := range roles {
		saved, err := coreCasbin.Permissions(ctx, role.Code)
		if err != nil {
			return nil, err
		}
		// 超级角色自动拥有菜单，无需写入单独的菜单授权。
		if coreCasbin.HasAdminAll(saved) {
			continue
		}
		before := filterMenuPermissions(menu, saved)
		after := []string{}
		if selectedSet[role.Id] {
			var supplied bool
			after, supplied = permissionMap[role.Id]
			if !supplied {
				after = before
			}
		}
		// 前端提交整张角色表，仅校验和写入真正发生变化的角色。
		if currentSet[role.Id] == selectedSet[role.Id] && samePermissions(before, after) {
			continue
		}
		if !currentSet[role.Id] && selectedSet[role.Id] && role.Status != 1 {
			return nil, exception.Error("不能新增已禁用角色的菜单关联")
		}
		if err := access.CheckRole(ctx, role.Code); err != nil {
			return nil, err
		}
		if err := access.CheckPermissions(ctx, after); err != nil {
			return nil, err
		}
		next := make([]string, 0, len(saved)+len(after))
		for _, permission := range saved {
			if !menuPermissions[permission] {
				next = append(next, permission)
			}
		}
		next = append(next, after...)
		if !samePermissions(saved, next) {
			if err := coreCasbin.SetPermissions(ctx, role.Code, next...); err != nil {
				return nil, err
			}
		}
		if currentSet[role.Id] && !selectedSet[role.Id] {
			if _, err := dao.SysRoleMenu.Ctx(ctx).Where("menu_id", req.Id).Where("role_id", role.Id).Delete(); err != nil {
				return nil, err
			}
		} else if !currentSet[role.Id] && selectedSet[role.Id] {
			if _, err := dao.SysRoleMenu.Ctx(ctx).Data(do.SysRoleMenu{MenuId: req.Id, RoleId: role.Id}).Insert(); err != nil {
				return nil, err
			}
		}
	}
	return &v1.MenuAssignRolesRes{}, nil
}

func samePermissions(left, right []string) bool {
	leftSet, rightSet := stringSet(left), stringSet(right)
	if len(leftSet) != len(rightSet) {
		return false
	}
	for permission := range leftSet {
		if !rightSet[permission] {
			return false
		}
	}
	return true
}

// ExportMenus 获取导出菜单数据。
func ExportMenus(ctx context.Context) ([]*entity.SysMenu, error) {
	var menus []*entity.SysMenu
	err := dao.SysMenu.Ctx(ctx).Order(dao.SysMenu.Columns().OrderNum + " DESC").Scan(&menus)
	if err != nil {
		return nil, err
	}
	return menus, nil
}
