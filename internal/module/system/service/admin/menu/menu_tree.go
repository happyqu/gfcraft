package menu

// 菜单树：列表与用户菜单的权限过滤及树形组装。

import (
	"context"
	"strconv"

	"github.com/gogf/gf/v2/frame/g"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
)

// List 获取菜单列表(树形结构)。
func List(ctx context.Context, req *v1.MenuListReq) (res *v1.MenuListRes, err error) {
	res = &v1.MenuListRes{}

	var menus []*entity.SysMenu
	cols := dao.SysMenu.Columns()
	err = dao.SysMenu.Ctx(ctx).OrderDesc(cols.OrderNum).OrderAsc(cols.Id).Scan(&menus)
	if err != nil {
		return nil, err
	}

	res.List = buildMenuTreeWithPermissions(menus, 0, ctx)
	return res, nil
}

// UserMenu 获取用户菜单(根据用户权限过滤)。
func UserMenu(ctx context.Context, req *v1.UserMenuReq, disabledModules []string) (res *v1.UserMenuRes, err error) {
	res = &v1.UserMenuRes{DisabledModules: disabledModules}

	session := g.RequestFromCtx(ctx).Session
	userIdStr := session.MustGet("userId").String()
	g.Log().Debug(ctx, "Session中的用户ID:", userIdStr)

	if userIdStr == "" {
		g.Log().Error(ctx, "用户未登录，session为空")
		return nil, exception.Error("用户未登录", 401)
	}

	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		g.Log().Error(ctx, "用户ID转换失败:", userIdStr, err)
		return nil, exception.Error("用户ID无效", 401)
	}

	g.Log().Debug(ctx, "解析后的用户ID:", userId)

	roleData, err := dao.SysUserRole.Ctx(ctx).
		LeftJoin("sys_role", "sys_role.id = sys_user_role.role_id").
		Where(dao.SysUserRole.Columns().UserId, userId).
		Where("sys_role.status", 1).
		WhereNull("sys_role.deleted_at").
		Fields("sys_role.id", "sys_role.name", "sys_role.code").
		All()
	if err != nil {
		g.Log().Error(ctx, "获取用户角色失败:", err)
		return nil, err
	}

	g.Log().Debug(ctx, "用户角色数据:", roleData)

	var roleIds []int
	for _, role := range roleData {
		roleId := role["id"].Int()
		roleName := role["name"].String()
		roleCode := role["code"].String()
		roleIds = append(roleIds, roleId)
		g.Log().Debug(ctx, "用户角色:", roleId, roleName, roleCode)
	}

	isAdmin, err := isSuperAdmin(ctx, userId)
	if err != nil {
		g.Log().Error(ctx, "检查超级管理员失败:", err)
		return nil, err
	}

	var menus []*entity.SysMenu
	cols := dao.SysMenu.Columns()
	query := dao.SysMenu.Ctx(ctx).Where(cols.Status, 1)
	if len(disabledModules) > 0 {
		// 同步表记录菜单的模块归属；不修改菜单本身或它的角色授权。
		ownedMenus := dao.SysMenu.DB().Model("sys_menu_sync").Ctx(ctx).Fields("menu_id").WhereIn("module_key", disabledModules)
		query = query.WhereNotIn(cols.Id, ownedMenus)
	}
	err = query.OrderDesc(cols.OrderNum).OrderAsc(cols.Id).Scan(&menus)
	if err != nil {
		return nil, err
	}

	if isAdmin {
		res.List = buildMenuTree(menus, 0)
		return res, nil
	}

	var menuIds []int
	if len(roleIds) > 0 {
		menuIdArray, err := dao.SysRoleMenu.Ctx(ctx).
			WhereIn(dao.SysRoleMenu.Columns().RoleId, roleIds).
			Array(dao.SysRoleMenu.Columns().MenuId)
		if err != nil {
			g.Log().Error(ctx, "获取用户菜单ID失败:", err)
			return nil, err
		}
		for _, menuId := range menuIdArray {
			menuIds = append(menuIds, menuId.Int())
		}
	} else {
		g.Log().Warning(ctx, "用户没有角色")
	}

	g.Log().Debug(ctx, "用户角色IDs:", roleIds)
	g.Log().Debug(ctx, "用户有权限的菜单IDs:", menuIds)

	filteredMenus := filterMenusByPermission(menus, menuIds)
	g.Log().Debug(ctx, "过滤后的菜单数量:", len(filteredMenus))

	for _, menu := range filteredMenus {
		g.Log().Debug(ctx, "过滤后的菜单:", menu.Id, menu.Name, menu.ParentId)
	}

	menuTree := buildMenuTree(filteredMenus, 0)
	g.Log().Debug(ctx, "构建的菜单树数量:", len(menuTree))
	res.List = menuTree
	return res, nil
}

func isSuperAdmin(ctx context.Context, userId int) (bool, error) {
	permissions, err := coreCasbin.PermissionsFor(ctx, coreCasbin.AdminSubject(userId))
	if err != nil {
		return false, err
	}
	return coreCasbin.HasAdminAll(permissions), nil
}

func filterMenusByPermission(menus []*entity.SysMenu, allowedMenuIds []int) []*entity.SysMenu {
	var filtered []*entity.SysMenu
	menuMap := make(map[int]*entity.SysMenu)
	for _, menu := range menus {
		menuMap[menu.Id] = menu
	}

	includedMenuIds := make(map[int]bool)

	for _, menuId := range allowedMenuIds {
		includedMenuIds[menuId] = true
		addParentMenus(menuMap, includedMenuIds, menuId)
	}

	for _, menu := range menus {
		if includedMenuIds[menu.Id] {
			filtered = append(filtered, menu)
		}
	}

	return filtered
}

func addParentMenus(menuMap map[int]*entity.SysMenu, includedMenuIds map[int]bool, menuId int) {
	menu, exists := menuMap[menuId]
	if !exists || menu.ParentId == 0 {
		return
	}

	if !includedMenuIds[menu.ParentId] {
		includedMenuIds[menu.ParentId] = true
		addParentMenus(menuMap, includedMenuIds, menu.ParentId)
	}
}

func buildMenuTree(menus []*entity.SysMenu, parentId int) []map[string]interface{} {
	tree := make([]map[string]interface{}, 0)

	for _, menu := range menus {
		if menu.ParentId == parentId {
			node := map[string]interface{}{
				"id":        menu.Id,
				"parentId":  menu.ParentId,
				"name":      menu.Name,
				"path":      menu.Path,
				"component": menu.Component,
				"perms":     menu.Perms,
				"icon":      menu.Icon,
				"type":      menu.Type,
				"orderNum":  menu.OrderNum,
				"status":    menu.Status,
				"createdAt": menu.CreatedAt,
				"updatedAt": menu.UpdatedAt,
				"children":  buildMenuTree(menus, menu.Id),
			}
			tree = append(tree, node)
		}
	}

	return tree
}

func uniqueInts(items []int) []int {
	seen := make(map[int]bool, len(items))
	result := make([]int, 0, len(items))
	for _, item := range items {
		if item <= 0 || seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}

func intSet(items []int) map[int]bool {
	result := make(map[int]bool, len(items))
	for _, item := range items {
		result[item] = true
	}
	return result
}

func stringSet(items []string) map[string]bool {
	result := make(map[string]bool, len(items))
	for _, item := range items {
		result[item] = true
	}
	return result
}

func menuPermissionCodes(menu *entity.SysMenu) []string {
	if menu == nil || menu.Perms == "" {
		return []string{}
	}
	admin := coreCasbin.AdminScope()

	return []string{
		admin.Permission(menu.Perms, "query"),
		admin.Permission(menu.Perms, "create"),
		admin.Permission(menu.Perms, "update"),
		admin.Permission(menu.Perms, "delete"),
		admin.Permission(menu.Perms, "export"),
	}
}

func filterMenuPermissions(menu *entity.SysMenu, permissions []string) []string {
	menuPermissionSet := stringSet(menuPermissionCodes(menu))
	result := make([]string, 0)
	for _, permission := range permissions {
		if menuPermissionSet[permission] {
			result = append(result, permission)
		}
	}
	return result
}

func rolePermissionRoleIds(items []*v1.MenuRolePermissionItem) []int {
	roleIds := make([]int, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		roleIds = append(roleIds, item.RoleId)
	}
	return roleIds
}

func normalizeMenuRolePermissionMap(menu *entity.SysMenu, items []*v1.MenuRolePermissionItem) (map[int][]string, error) {
	menuPermissionSet := stringSet(menuPermissionCodes(menu))
	result := make(map[int][]string, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		if item.RoleId <= 0 {
			return nil, exception.Error("存在无效角色")
		}

		seen := make(map[string]bool, len(item.Permissions))
		for _, permission := range item.Permissions {
			if permission == "" || seen[permission] {
				continue
			}
			if !menuPermissionSet[permission] {
				return nil, exception.Error("存在无效权限")
			}
			seen[permission] = true
			result[item.RoleId] = append(result[item.RoleId], permission)
		}
		if _, ok := result[item.RoleId]; !ok {
			result[item.RoleId] = []string{}
		}
	}
	return result, nil
}

func buildMenuTreeWithPermissions(menus []*entity.SysMenu, parentId int, ctx context.Context) []map[string]interface{} {
	tree := make([]map[string]interface{}, 0)

	for _, menu := range menus {
		if menu.ParentId == parentId {
			var roleCodes []string
			roleData, err := dao.SysRoleMenu.Ctx(ctx).
				LeftJoin(dao.SysRole.Table(), dao.SysRole.Columns().Id, dao.SysRoleMenu.Columns().RoleId).
				Where(dao.SysRoleMenu.Columns().MenuId, menu.Id).
				Array(dao.SysRole.Columns().Code)
			if err == nil {
				for _, role := range roleData {
					roleCodes = append(roleCodes, role.String())
				}
			}

			node := map[string]interface{}{
				"id":        menu.Id,
				"parentId":  menu.ParentId,
				"name":      menu.Name,
				"path":      menu.Path,
				"component": menu.Component,
				"perms":     menu.Perms,
				"icon":      menu.Icon,
				"type":      menu.Type,
				"orderNum":  menu.OrderNum,
				"status":    menu.Status,
				"createdAt": menu.CreatedAt,
				"updatedAt": menu.UpdatedAt,
				"roles":     roleCodes,
				"children":  buildMenuTreeWithPermissions(menus, menu.Id, ctx),
			}
			tree = append(tree, node)
		}
	}

	return tree
}
