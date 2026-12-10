package menu

// 菜单维护：创建、更新、删除与详情。

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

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
	res = &v1.MenuDeleteRes{}

	cols := dao.SysMenu.Columns()
	err = dao.SysMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var menu *entity.SysMenu
		if err := dao.SysMenu.Ctx(ctx).TX(tx).
			Where(cols.Id, req.Id).
			LockUpdate().
			Scan(&menu); err != nil {
			return err
		}
		if menu == nil {
			return exception.Error("菜单不存在")
		}

		ids, err := collectMenuSubtreeIDs(ctx, tx, req.Id)
		if err != nil {
			return err
		}

		// 子树中任一菜单仍被角色使用时整体拒绝，避免删除后留下失效授权。
		roleCount, err := dao.SysRoleMenu.Ctx(ctx).TX(tx).
			WhereIn(dao.SysRoleMenu.Columns().MenuId, ids).
			Count()
		if err != nil {
			return err
		}
		if roleCount > 0 {
			return exception.Error("菜单或其子菜单已分配给角色,无法删除")
		}

		_, err = dao.SysMenu.Ctx(ctx).TX(tx).
			WhereIn(cols.Id, ids).
			Delete()
		return err
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

// collectMenuSubtreeIDs 返回包含根菜单在内的全部子孙菜单 ID，并逐层加锁。
func collectMenuSubtreeIDs(ctx context.Context, tx gdb.TX, rootId int) ([]int, error) {
	cols := dao.SysMenu.Columns()
	ids := []int{rootId}
	frontier := []int{rootId}
	for len(frontier) > 0 {
		var children []*entity.SysMenu
		if err := dao.SysMenu.Ctx(ctx).TX(tx).
			WhereIn(cols.ParentId, frontier).
			Fields(cols.Id, cols.ParentId).
			LockUpdate().
			Scan(&children); err != nil {
			return nil, err
		}

		frontier = frontier[:0]
		for _, child := range children {
			ids = append(ids, child.Id)
			frontier = append(frontier, child.Id)
		}
	}
	return ids, nil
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
