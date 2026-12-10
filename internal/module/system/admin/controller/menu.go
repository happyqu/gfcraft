package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/model/entity"
	adminMenu "github.com/happyqu/gfcraft/internal/module/system/service/admin/menu"
	"github.com/happyqu/gfcraft/utils/csvexport"
	"github.com/happyqu/gfcraft/utils/exception"
)

type MenuController struct{ disabledModules []string }

func NewMenu(disabledModules []string) *MenuController {
	return &MenuController{disabledModules: disabledModules}
}

// List 获取菜单列表(树形结构)
func (c *MenuController) List(ctx context.Context, req *v1.MenuListReq) (res *v1.MenuListRes, err error) {
	return adminMenu.List(ctx, req)
}

// UserMenu 获取用户菜单(根据用户权限过滤)
func (c *MenuController) UserMenu(ctx context.Context, req *v1.UserMenuReq) (res *v1.UserMenuRes, err error) {
	return adminMenu.UserMenu(ctx, req, c.disabledModules)
}

// Create 创建菜单
func (c *MenuController) Create(ctx context.Context, req *v1.MenuCreateReq) (res *v1.MenuCreateRes, err error) {
	return adminMenu.Create(ctx, req)
}

// Update 更新菜单
func (c *MenuController) Update(ctx context.Context, req *v1.MenuUpdateReq) (res *v1.MenuUpdateRes, err error) {
	return adminMenu.Update(ctx, req)
}

// Reorder 调整同级菜单排序。
func (c *MenuController) Reorder(ctx context.Context, req *v1.MenuReorderReq) (*v1.MenuReorderRes, error) {
	return adminMenu.Reorder(ctx, req)
}

// QuickCreate 快速创建菜单
func (c *MenuController) QuickCreate(ctx context.Context, req *v1.MenuQuickCreateReq) (res *v1.MenuQuickCreateRes, err error) {
	return adminMenu.QuickCreate(ctx, req)
}

// Delete 删除菜单
func (c *MenuController) Delete(ctx context.Context, req *v1.MenuDeleteReq) (res *v1.MenuDeleteRes, err error) {
	return adminMenu.Delete(ctx, req)
}

// Detail 获取菜单详情
func (c *MenuController) Detail(ctx context.Context, req *v1.MenuDetailReq) (res *v1.MenuDetailRes, err error) {
	return adminMenu.Detail(ctx, req)
}

// Roles 获取菜单关联角色
func (c *MenuController) Roles(ctx context.Context, req *v1.MenuRolesReq) (res *v1.MenuRolesRes, err error) {
	return adminMenu.Roles(ctx, req)
}

// AssignRoles 为菜单分配角色
func (c *MenuController) AssignRoles(ctx context.Context, req *v1.MenuAssignRolesReq) (res *v1.MenuAssignRolesRes, err error) {
	return adminMenu.AssignRoles(ctx, req)
}

// Export 导出菜单数据
func (c *MenuController) Export(ctx context.Context, req *v1.MenuExportReq) (res *v1.MenuExportRes, err error) {
	res = &v1.MenuExportRes{}

	menus, err := adminMenu.ExportMenus(ctx)
	if err != nil {
		return nil, err
	}
	if req.Id > 0 {
		menus, err = filterExportMenusById(menus, req.Id)
		if err != nil {
			return nil, err
		}
	}

	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return nil, exception.Error("无法获取请求对象")
	}

	switch req.Format {
	case "json":
		r.Response.Header().Set("Content-Type", "application/json")
		r.Response.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=menus_%s.json", time.Now().Format("20060102150405")))

		exportMenus := buildQuickCreateExportMenus(menus)
		data, err := json.MarshalIndent(quickCreateExportPayload(exportMenus), "", "  ")
		if err != nil {
			return nil, err
		}
		r.Response.WriteExit(data)

	case "csv":
		err := csvexport.Write(ctx, fmt.Sprintf("menus_%s.csv", time.Now().Format("20060102150405")), menuCsvColumns(), menus)
		if err != nil {
			return nil, err
		}

	default:
		return nil, exception.Error("不支持的导出格式")
	}

	return res, nil
}

func menuCsvColumns() []csvexport.Column[*entity.SysMenu] {
	return []csvexport.Column[*entity.SysMenu]{
		{Header: "ID", Value: func(menu *entity.SysMenu) string { return fmt.Sprintf("%d", menu.Id) }},
		{Header: "父菜单ID", Value: func(menu *entity.SysMenu) string { return fmt.Sprintf("%d", menu.ParentId) }},
		{Header: "名称", Value: func(menu *entity.SysMenu) string { return menu.Name }},
		{Header: "路径", Value: func(menu *entity.SysMenu) string { return menu.Path }},
		{Header: "组件", Value: func(menu *entity.SysMenu) string { return menu.Component }},
		{Header: "权限标识", Value: func(menu *entity.SysMenu) string { return menu.Perms }},
		{Header: "图标", Value: func(menu *entity.SysMenu) string { return menu.Icon }},
		{Header: "类型", Value: func(menu *entity.SysMenu) string { return fmt.Sprintf("%d", menu.Type) }},
		{Header: "排序", Value: func(menu *entity.SysMenu) string { return fmt.Sprintf("%d", menu.OrderNum) }},
		{Header: "状态", Value: func(menu *entity.SysMenu) string { return fmt.Sprintf("%d", menu.Status) }},
		{Header: "创建时间", Value: func(menu *entity.SysMenu) string { return menu.CreatedAt.String() }},
		{Header: "更新时间", Value: func(menu *entity.SysMenu) string { return menu.UpdatedAt.String() }},
	}
}

type quickCreateExportMenu struct {
	Title    string                   `json:"title"`
	Icon     string                   `json:"icon"`
	OrderNum int                      `json:"orderNum"`
	Status   int                      `json:"status"`
	Sub      []*quickCreateExportItem `json:"sub"`
}

type quickCreateExportItem struct {
	Title       string                   `json:"title"`
	Uri         string                   `json:"uri"`
	PermsPrefix string                   `json:"permsPrefix"`
	Icon        string                   `json:"icon"`
	OrderNum    int                      `json:"orderNum"`
	Status      int                      `json:"status"`
	Sub         []*quickCreateExportItem `json:"sub,omitempty"`
}

func buildQuickCreateExportMenus(menus []*entity.SysMenu) []*quickCreateExportMenu {
	childrenMap := make(map[int][]*entity.SysMenu)
	buttonsMap := make(map[int][]*entity.SysMenu)
	for _, menu := range menus {
		if menu == nil {
			continue
		}
		if isQuickCreateButtonMenu(menu) {
			buttonsMap[menu.ParentId] = append(buttonsMap[menu.ParentId], menu)
			continue
		}

		childrenMap[menu.ParentId] = append(childrenMap[menu.ParentId], menu)
	}

	roots := make([]*quickCreateExportMenu, 0)
	for _, root := range childrenMap[0] {
		rootMenu := &quickCreateExportMenu{
			Title:    root.Name,
			Icon:     root.Icon,
			OrderNum: root.OrderNum,
			Status:   root.Status,
			Sub:      make([]*quickCreateExportItem, 0),
		}

		rootMenu.Sub = buildQuickCreateExportItems(root.Id, childrenMap, buttonsMap)

		roots = append(roots, rootMenu)
	}

	return roots
}

func buildQuickCreateExportItems(parentId int, childrenMap map[int][]*entity.SysMenu, buttonsMap map[int][]*entity.SysMenu) []*quickCreateExportItem {
	items := make([]*quickCreateExportItem, 0)
	for _, child := range childrenMap[parentId] {
		item := &quickCreateExportItem{
			Title:       child.Name,
			Uri:         strings.TrimPrefix(child.Path, "/"),
			PermsPrefix: quickCreatePermsPrefix(child, buttonsMap[child.Id]),
			Icon:        child.Icon,
			OrderNum:    child.OrderNum,
			Status:      child.Status,
			Sub:         buildQuickCreateExportItems(child.Id, childrenMap, buttonsMap),
		}
		items = append(items, item)
	}
	return items
}

func filterExportMenusById(menus []*entity.SysMenu, id int) ([]*entity.SysMenu, error) {
	menuMap := make(map[int]*entity.SysMenu, len(menus))
	childrenMap := make(map[int][]*entity.SysMenu)
	for _, menu := range menus {
		if menu == nil {
			continue
		}
		menuMap[menu.Id] = menu
		childrenMap[menu.ParentId] = append(childrenMap[menu.ParentId], menu)
	}

	if _, ok := menuMap[id]; !ok {
		return nil, exception.Error("菜单不存在")
	}

	includedIds := make(map[int]bool)
	addExportAncestors(menuMap, includedIds, id)
	addExportDescendants(childrenMap, includedIds, id)

	filtered := make([]*entity.SysMenu, 0, len(includedIds))
	for _, menu := range menus {
		if menu != nil && includedIds[menu.Id] {
			filtered = append(filtered, menu)
		}
	}

	return filtered, nil
}

func addExportAncestors(menuMap map[int]*entity.SysMenu, includedIds map[int]bool, id int) {
	menu, ok := menuMap[id]
	if !ok || menu == nil {
		return
	}
	includedIds[menu.Id] = true
	if menu.ParentId > 0 {
		addExportAncestors(menuMap, includedIds, menu.ParentId)
	}
}

func addExportDescendants(childrenMap map[int][]*entity.SysMenu, includedIds map[int]bool, id int) {
	for _, child := range childrenMap[id] {
		if child == nil {
			continue
		}
		includedIds[child.Id] = true
		addExportDescendants(childrenMap, includedIds, child.Id)
	}
}

func isQuickCreateButtonMenu(menu *entity.SysMenu) bool {
	if menu == nil {
		return false
	}
	if menu.Type == 2 {
		return true
	}
	return menu.Path == "" && hasQuickCreatePermsAction(menu.Perms)
}

func quickCreateExportPayload(menus []*quickCreateExportMenu) interface{} {
	if len(menus) == 1 {
		return menus[0]
	}
	return menus
}

func quickCreatePermsPrefix(menu *entity.SysMenu, buttons []*entity.SysMenu) string {
	if menu != nil {
		if perms := normalizeQuickCreatePerms(menu.Perms); perms != "" {
			return perms
		}
	}

	for _, button := range buttons {
		if button == nil {
			continue
		}
		if perms := normalizeQuickCreatePerms(button.Perms); perms != "" {
			return perms
		}
	}

	return ""
}

func normalizeQuickCreatePerms(perms string) string {
	perms = strings.TrimSpace(perms)
	if perms == "" {
		return ""
	}

	for _, action := range quickCreatePermsActions() {
		if strings.HasSuffix(perms, action) {
			return strings.TrimSuffix(perms, action)
		}
	}

	return perms
}

func hasQuickCreatePermsAction(perms string) bool {
	perms = strings.TrimSpace(perms)
	for _, action := range quickCreatePermsActions() {
		if strings.HasSuffix(perms, action) {
			return true
		}
	}
	return false
}

func quickCreatePermsActions() []string {
	return []string{":query", ":create", ":update", ":delete", ":export"}
}
