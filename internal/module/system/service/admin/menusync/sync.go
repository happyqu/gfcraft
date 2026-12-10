package menusync

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"github.com/gogf/gf/v2/frame/g"

	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/database/deploylock"
	"github.com/happyqu/gfcraft/internal/database/migration"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
)

const (
	menuTypeCustom         = 0
	menuTypeAdminx         = 2
	menuTypeExternalBlank  = 3
	menuTypeExternalIframe = 4
)

type Change struct {
	Key    string
	Action string // create 新建、update 更新、removed 仅报告移除
	MenuID int
}

type Result struct {
	Created, Unchanged int
	Changes            []Change
}

// 展示字段由配置维护，数据库保留菜单 ID 和角色关联。
type menuInput struct {
	ParentId                           int
	Name, Path, Component, Perms, Icon string
	Type, OrderNum, Status             int
}

type menuRow struct {
	ID int
	menuInput
	Deleted bool
}
type binding struct {
	Module string
	MenuID int
}
type operation struct {
	Key, Module string
	ID          int
	Input       menuInput
	Action      string
}

func Check(ctx context.Context) (*Config, error) { return Load(ctx) }
func CheckWithOptions(ctx context.Context, options Options) (*Config, error) {
	return LoadWithOptions(ctx, options)
}
func Sync(ctx context.Context) (*Result, error) { return SyncWithOptions(ctx, Options{}) }

func SyncWithOptions(ctx context.Context, options Options) (*Result, error) {
	config, err := LoadWithOptions(ctx, options)
	if err != nil {
		return nil, err
	}
	db, err := g.DB().Master()
	if err != nil {
		return nil, err
	}
	return SyncConfig(ctx, db, config, options)
}

// SyncConfig 同步指定配置，也供隔离集成测试使用；DryRun 不执行任何写入。
func SyncConfig(ctx context.Context, db *sql.DB, config *Config, options Options) (*Result, error) {
	if err := Validate(ctx, config); err != nil {
		return nil, err
	}
	var result *Result
	err := deploylock.WithLock(ctx, db, func(conn *sql.Conn) error {
		if err := migration.RequireReady(ctx, conn); err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: options.DryRun})
		if err != nil {
			return err
		}
		defer tx.Rollback()
		menus, bindings, err := readSnapshot(ctx, tx)
		if err != nil {
			return err
		}
		ops, planned, err := plan(config, menus, bindings, options)
		if err != nil {
			return err
		}
		result = planned
		if options.DryRun {
			return nil
		}
		now, err := appconfig.DatabaseTime(ctx)
		if err != nil {
			return err
		}
		ids := map[int]int{}
		for _, op := range ops {
			input := op.Input
			if input.ParentId < 0 {
				input.ParentId = ids[input.ParentId]
			}
			id := op.ID
			if op.Action == "create" {
				res, err := tx.ExecContext(ctx, `INSERT INTO sys_menu(parent_id,name,path,component,perms,icon,type,order_num,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, input.ParentId, input.Name, input.Path, input.Component, input.Perms, input.Icon, input.Type, input.OrderNum, input.Status, now, now)
				if err != nil {
					return err
				}
				newID, err := res.LastInsertId()
				if err != nil {
					return err
				}
				id = int(newID)
				ids[op.ID] = id
			}
			if op.Action == "create" {
				if _, err = tx.ExecContext(ctx, "INSERT INTO sys_menu_sync(config_key,module_key,menu_id) VALUES(?,?,?)", op.Key, op.Module, id); err != nil {
					return err
				}
			}
		}
		return tx.Commit()
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func readSnapshot(ctx context.Context, tx *sql.Tx) ([]menuRow, map[string]binding, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,COALESCE(parent_id,0),name,COALESCE(path,''),COALESCE(component,''),COALESCE(perms,''),COALESCE(icon,''),COALESCE(type,0),COALESCE(order_num,0),COALESCE(status,0),deleted_at IS NOT NULL FROM sys_menu`)
	if err != nil {
		return nil, nil, err
	}
	var menus []menuRow
	for rows.Next() {
		var m menuRow
		if err = rows.Scan(&m.ID, &m.ParentId, &m.Name, &m.Path, &m.Component, &m.Perms, &m.Icon, &m.Type, &m.OrderNum, &m.Status, &m.Deleted); err != nil {
			rows.Close()
			return nil, nil, err
		}
		menus = append(menus, m)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, nil, err
	}
	rows, err = tx.QueryContext(ctx, "SELECT config_key,module_key,menu_id FROM sys_menu_sync")
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	bindings := map[string]binding{}
	for rows.Next() {
		var key string
		var b binding
		if err = rows.Scan(&key, &b.Module, &b.MenuID); err != nil {
			return nil, nil, err
		}
		bindings[key] = b
	}
	return menus, bindings, rows.Err()
}

func plan(config *Config, menus []menuRow, bindings map[string]binding, options Options) ([]operation, *Result, error) {
	result := &Result{}
	byID := map[int]menuRow{}
	seen := map[string]bool{}
	for _, m := range menus {
		byID[m.ID] = m
	}
	var ops []operation
	nextID := -1
	ensure := func(key, module string, input menuInput) (int, error) {
		seen[key] = true
		var existing menuRow
		found := false
		if b, ok := bindings[key]; ok {
			existing, found = byID[b.MenuID]
			if !found || existing.Deleted {
				return 0, fmt.Errorf("menu %s refers to missing/deleted row %d; restore it explicitly", key, b.MenuID)
			}
		} else {
			// 仅检查当前已绑定菜单的身份冲突，不按路径或权限接管未绑定记录。
			for owner, b := range bindings {
				m, ok := byID[b.MenuID]
				if !ok || m.Deleted {
					continue
				}
				if (input.Path != "" && m.Path == input.Path) || (input.Perms != "" && m.Perms == input.Perms) {
					return 0, fmt.Errorf("menu %s conflicts with existing identity %s (id=%d); keep stable keys", key, owner, m.ID)
				}
			}
		}

		op := operation{Key: key, Module: module, Input: input}
		if !found {
			op.ID = nextID
			nextID--
			op.Action = "create"
			result.Created++
		} else {
			// 已存在的菜单可能已被后台维护，同步只登记身份，不覆盖任何字段。
			op.Input = existing.menuInput
			op.ID = existing.ID
			op.Action = "unchanged"
			result.Unchanged++
		}
		if op.Action != "unchanged" {
			result.Changes = append(result.Changes, Change{key, op.Action, op.ID})
		}
		ops = append(ops, op)
		return op.ID, nil
	}
	var page func(*PageConfig, string, int, int) error
	page = func(p *PageConfig, module string, parent, status int) error {
		if !enabledValue(p.Enabled) {
			status = 0
		}
		id, err := ensure(module+"/"+p.Key, module, menuInput{ParentId: parent, Name: p.Title, Path: p.Path, Component: p.Component, Perms: coreCasbin.AdminScope().Perm(p.Perms), Icon: p.Icon, Type: menuTypeValue(p.Type), OrderNum: p.Order, Status: status})
		if err != nil {
			return err
		}
		for _, child := range p.Children {
			if err = page(child, module, id, status); err != nil {
				return err
			}
		}
		return nil
	}
	for _, m := range config.Modules {
		status := statusValue(enabledValue(m.Enabled))
		id, err := ensure(m.Key, m.Key, menuInput{Name: m.Title, Icon: m.Icon, Type: menuTypeCustom, OrderNum: m.Order, Status: status})
		if err != nil {
			return nil, nil, err
		}
		for _, p := range m.Pages {
			if err = page(p, m.Key, id, status); err != nil {
				return nil, nil, err
			}
		}
	}
	// 配置中移除的菜单只报告差异，不自动删除或停用数据库记录。
	var removed []string
	for key, b := range bindings {
		if !seen[key] && (options.Module == "" || options.Module == b.Module) {
			removed = append(removed, key)
		}
	}
	sort.Strings(removed)
	for _, key := range removed {
		result.Changes = append(result.Changes, Change{key, "removed", bindings[key].MenuID})
	}
	return ops, result, nil
}

func statusValue(enabled bool) int {
	if enabled {
		return 1
	}
	return 0
}
func menuTypeValue(t string) int {
	switch t {
	case "adminx", "adminx-form":
		return menuTypeAdminx
	case "external-blank", "external_blank":
		return menuTypeExternalBlank
	case "external-iframe", "external_iframe":
		return menuTypeExternalIframe
	default:
		return menuTypeCustom
	}
}
