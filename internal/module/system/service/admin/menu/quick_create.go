package menu

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
	"github.com/happyqu/gfcraft/internal/model/entity"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
)

const (
	quickCreateMenuTypeMenu   = 1
	quickCreateMenuTypeButton = 2
)

// QuickCreate 快速创建菜单。
func QuickCreate(ctx context.Context, req *v1.MenuQuickCreateReq) (res *v1.MenuQuickCreateRes, err error) {
	res = &v1.MenuQuickCreateRes{
		Created: make([]*v1.MenuQuickCreateNode, 0),
		Skipped: make([]*v1.MenuQuickCreateNode, 0),
	}

	if strings.TrimSpace(req.Title) == "" {
		return nil, exception.Error("菜单标题不能为空")
	}
	if len(req.Sub) == 0 {
		return nil, exception.Error("至少需要一个子菜单")
	}

	err = dao.SysMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		rootId, err := ensureQuickCreateMenu(ctx, tx, quickCreateMenuInput{
			ParentId: 0,
			Name:     req.Title,
			Icon:     req.Icon,
			Type:     quickCreateMenuTypeMenu,
			OrderNum: req.OrderNum,
			Status:   quickCreateStatusValue(req.Status),
		}, res)
		if err != nil {
			return err
		}
		res.RootId = rootId

		for index, item := range req.Sub {
			if err := createQuickCreateSubMenu(ctx, tx, rootId, item, index+1, res); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

type quickCreateMenuInput struct {
	ParentId int
	Name     string
	Path     string
	Perms    string
	Icon     string
	Type     int
	OrderNum int
	Status   int
}

func createQuickCreateSubMenu(ctx context.Context, tx gdb.TX, parentId int, item *v1.MenuQuickCreateItem, orderNum int, res *v1.MenuQuickCreateRes) error {
	if item == nil {
		return exception.Error("子菜单配置不能为空")
	}
	name := strings.TrimSpace(item.Title)
	path := normalizeQuickCreatePath(item.Uri)
	permsPrefix := strings.TrimSpace(item.PermsPrefix)
	if name == "" {
		return exception.Error("子菜单标题不能为空")
	}
	if path == "" {
		return exception.Error(name + " 的 uri 不能为空")
	}
	if permsPrefix == "" {
		return exception.Error(name + " 的 permsPrefix 不能为空")
	}

	if item.OrderNum > 0 {
		orderNum = item.OrderNum
	}

	menuId, err := ensureQuickCreateMenu(ctx, tx, quickCreateMenuInput{
		ParentId: parentId,
		Name:     name,
		Path:     path,
		Perms:    coreCasbin.AdminScope().Perm(permsPrefix),
		Icon:     item.Icon,
		Type:     quickCreateMenuTypeMenu,
		OrderNum: orderNum,
		Status:   quickCreateStatusValue(item.Status),
	}, res)
	if err != nil {
		return err
	}

	for index, subItem := range item.Sub {
		if err := createQuickCreateSubMenu(ctx, tx, menuId, subItem, index+1, res); err != nil {
			return err
		}
	}

	return nil
}

func ensureQuickCreateMenu(ctx context.Context, tx gdb.TX, input quickCreateMenuInput, res *v1.MenuQuickCreateRes) (int, error) {
	if input.Status != 0 && input.Status != 1 {
		// 状态无效时按启用处理。
		input.Status = 1
	}

	var existing *entity.SysMenu
	model := dao.SysMenu.Ctx(ctx).TX(tx)
	if input.Type == quickCreateMenuTypeButton {
		model = model.
			Where(dao.SysMenu.Columns().ParentId, input.ParentId).
			Where(dao.SysMenu.Columns().Perms, input.Perms).
			Where(dao.SysMenu.Columns().Type, quickCreateMenuTypeButton)
	} else if input.Path != "" {
		model = model.
			Where(dao.SysMenu.Columns().Name, input.Name).
			Where(dao.SysMenu.Columns().Path, input.Path).
			WhereIn(dao.SysMenu.Columns().Type, []int{0, quickCreateMenuTypeMenu})
	} else {
		model = model.
			Where(dao.SysMenu.Columns().ParentId, input.ParentId).
			Where(dao.SysMenu.Columns().Name, input.Name).
			WhereIn(dao.SysMenu.Columns().Type, []int{0, quickCreateMenuTypeMenu})
	}

	if err := model.Scan(&existing); err != nil {
		return 0, err
	}
	if existing != nil {
		res.Skipped = append(res.Skipped, quickCreateNodeFromEntity(existing))
		return existing.Id, nil
	}

	result, err := dao.SysMenu.Ctx(ctx).TX(tx).Data(do.SysMenu{
		ParentId: input.ParentId,
		Name:     input.Name,
		Path:     input.Path,
		Perms:    input.Perms,
		Icon:     input.Icon,
		Type:     input.Type,
		OrderNum: input.OrderNum,
		Status:   input.Status,
	}).Insert()
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	node := &v1.MenuQuickCreateNode{
		Id:       int(id),
		ParentId: input.ParentId,
		Name:     input.Name,
		Path:     input.Path,
		Perms:    input.Perms,
		Icon:     input.Icon,
		Type:     input.Type,
		Status:   input.Status,
	}
	res.Created = append(res.Created, node)
	return int(id), nil
}

func quickCreateNodeFromEntity(menu *entity.SysMenu) *v1.MenuQuickCreateNode {
	return &v1.MenuQuickCreateNode{
		Id:       menu.Id,
		ParentId: menu.ParentId,
		Name:     menu.Name,
		Path:     menu.Path,
		Perms:    menu.Perms,
		Icon:     menu.Icon,
		Type:     menu.Type,
		Status:   menu.Status,
	}
}

func quickCreateStatusValue(status *int) int {
	if status == nil {
		return 1
	}
	if *status != 0 && *status != 1 {
		return 1
	}
	return *status
}

func normalizeQuickCreatePath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}
	return "/" + path
}
