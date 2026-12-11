package menu

// 菜单维护：创建、更新、删除与详情。

import (
	"context"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
	"github.com/happyqu/gfcraft/internal/model/entity"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
)

// Create 创建菜单。
func Create(ctx context.Context, req *v1.MenuCreateReq) (res *v1.MenuCreateRes, err error) {
	res = &v1.MenuCreateRes{}

	result, err := dao.SysMenu.Ctx(ctx).Data(do.SysMenu{
		ParentId:  req.ParentId,
		Name:      req.Name,
		Path:      req.Path,
		Component: req.Component,
		Perms:     coreCasbin.AdminScope().Perm(req.Perms),
		Icon:      req.Icon,
		Type:      req.Type,
		OrderNum:  req.OrderNum,
		Status:    req.Status,
	}).Insert()
	if err != nil {
		return nil, err
	}

	menuId, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	res.Id = int(menuId)

	return res, nil
}

// Update 更新菜单。
func Update(ctx context.Context, req *v1.MenuUpdateReq) (res *v1.MenuUpdateRes, err error) {
	res = &v1.MenuUpdateRes{}

	if req.Id == req.ParentId {
		return nil, exception.Error("父菜单不能是自己")
	}

	_, err = dao.SysMenu.Ctx(ctx).
		Where(dao.SysMenu.Columns().Id, req.Id).
		Data(do.SysMenu{
			ParentId:  req.ParentId,
			Name:      req.Name,
			Path:      req.Path,
			Component: req.Component,
			Perms:     coreCasbin.AdminScope().Perm(req.Perms),
			Icon:      req.Icon,
			Type:      req.Type,
			OrderNum:  req.OrderNum,
			Status:    req.Status,
		}).Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// Delete 删除菜单及其全部子菜单。
func Delete(ctx context.Context, req *v1.MenuDeleteReq) (res *v1.MenuDeleteRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.MenuDeleteRes, error) {
			return Delete(ctx, req)
		})
	}

	res = &v1.MenuDeleteRes{}

	cols := dao.SysMenu.Columns()
	var menu *entity.SysMenu
	if err := dao.SysMenu.Ctx(ctx).
		Where(cols.Id, req.Id).
		LockUpdate().
		Scan(&menu); err != nil {
		return nil, err
	}
	if menu == nil {
		return nil, exception.Error("菜单不存在")
	}

	menus, err := collectMenuSubtree(ctx, menu)
	if err != nil {
		return nil, err
	}
	ids := menuSubtreeIDs(menus)

	permissions, err := removableMenuPermissions(ctx, menus)
	if err != nil {
		return nil, err
	}

	if _, err = dao.SysRoleMenu.Ctx(ctx).
		WhereIn(dao.SysRoleMenu.Columns().MenuId, ids).
		Delete(); err != nil {
		return nil, err
	}

	if _, err = dao.SysMenu.DB().Model("sys_menu_sync").Ctx(ctx).
		WhereIn("menu_id", ids).
		Delete(); err != nil {
		return nil, err
	}

	if err = removeMenuPermissionPolicies(ctx, permissions); err != nil {
		return nil, err
	}

	if _, err = dao.SysMenu.Ctx(ctx).
		WhereIn(cols.Id, ids).
		Delete(); err != nil {
		return nil, err
	}

	return res, nil
}

// collectMenuSubtree 返回包含根菜单在内的全部子孙菜单，并逐层加锁。
func collectMenuSubtree(ctx context.Context, root *entity.SysMenu) ([]*entity.SysMenu, error) {
	cols := dao.SysMenu.Columns()
	menus := []*entity.SysMenu{root}
	frontier := []int{root.Id}
	for len(frontier) > 0 {
		var children []*entity.SysMenu
		if err := dao.SysMenu.Ctx(ctx).
			WhereIn(cols.ParentId, frontier).
			Fields(cols.Id, cols.ParentId, cols.Perms).
			LockUpdate().
			Scan(&children); err != nil {
			return nil, err
		}

		frontier = frontier[:0]
		for _, child := range children {
			menus = append(menus, child)
			frontier = append(frontier, child.Id)
		}
	}
	return menus, nil
}

func menuSubtreeIDs(menus []*entity.SysMenu) []int {
	ids := make([]int, 0, len(menus))
	for _, menu := range menus {
		ids = append(ids, menu.Id)
	}
	return ids
}

// removableMenuPermissions 返回删除后不再被其他菜单或自定义权限使用的权限码。
func removableMenuPermissions(ctx context.Context, deleted []*entity.SysMenu) ([]string, error) {
	candidates := make([]string, 0)
	candidateSet := make(map[string]bool)
	for _, menu := range deleted {
		for _, permission := range menuPermissionCodes(menu) {
			if candidateSet[permission] {
				continue
			}
			candidateSet[permission] = true
			candidates = append(candidates, permission)
		}
	}
	if len(candidates) == 0 {
		return candidates, nil
	}

	cols := dao.SysMenu.Columns()
	var remaining []*entity.SysMenu
	if err := dao.SysMenu.Ctx(ctx).
		Fields(cols.Perms).
		WhereNotIn(cols.Id, menuSubtreeIDs(deleted)).
		Scan(&remaining); err != nil {
		return nil, err
	}
	for _, menu := range remaining {
		for _, permission := range menuPermissionCodes(menu) {
			delete(candidateSet, permission)
		}
	}

	var customPermissions []*entity.SysPermission
	permissionCols := dao.SysPermission.Columns()
	if err := dao.SysPermission.Ctx(ctx).
		Fields(permissionCols.Code).
		WhereIn(permissionCols.Code, candidates).
		Scan(&customPermissions); err != nil {
		return nil, err
	}
	for _, permission := range customPermissions {
		delete(candidateSet, permission.Code)
	}

	result := make([]string, 0, len(candidates))
	for _, permission := range candidates {
		if candidateSet[permission] {
			result = append(result, permission)
		}
	}
	return result, nil
}

func removeMenuPermissionPolicies(ctx context.Context, permissions []string) error {
	if len(permissions) == 0 {
		return nil
	}

	removeSet := stringSet(permissions)
	var roles []*entity.SysRole
	if err := dao.SysRole.Ctx(ctx).
		OrderAsc(dao.SysRole.Columns().Id).
		Scan(&roles); err != nil {
		return err
	}
	for _, role := range roles {
		current, err := coreCasbin.Permissions(ctx, role.Code)
		if err != nil {
			return err
		}
		if coreCasbin.HasAdminAll(current) {
			continue
		}

		next := make([]string, 0, len(current))
		for _, permission := range current {
			if !removeSet[permission] {
				next = append(next, permission)
			}
		}
		if len(next) == len(current) {
			continue
		}
		if err = coreCasbin.SetPermissions(ctx, role.Code, next...); err != nil {
			return err
		}
	}
	return nil
}

// Detail 获取菜单详情。
func Detail(ctx context.Context, req *v1.MenuDetailReq) (res *v1.MenuDetailRes, err error) {
	res = &v1.MenuDetailRes{}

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

	res.Menu = menu
	return res, nil
}
