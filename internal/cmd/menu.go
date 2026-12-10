package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/internal/module/system/service/admin/menusync"
)

func newMenuCommands() []*gcmd.Command {
	check := &gcmd.Command{
		Name:  "menu:check",
		Usage: "menu:check [OPTION]",
		Brief: "check menu config",
		Arguments: []gcmd.Argument{
			{
				Name:  "module",
				Short: "m",
				Brief: "only check one module",
			},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			module := parser.GetOpt("module", "").String()
			config, err := menusync.CheckWithOptions(ctx, menusync.Options{Module: module})
			if err != nil {
				return err
			}
			if module != "" {
				g.Log().Infof(ctx, "菜单配置校验通过，模块: %s", module)
				return nil
			}
			g.Log().Infof(ctx, "菜单配置校验通过，模块数量: %d", len(config.Modules))
			return nil
		},
	}

	sync := &gcmd.Command{
		Name:  "menu:sync",
		Usage: "menu:sync [OPTION]",
		Brief: "同步菜单配置（--dry-run 仅预览）",
		Arguments: []gcmd.Argument{
			{Name: "dry-run", Brief: "预览差异，不写入数据库", Orphan: true},
			{
				Name:  "module",
				Short: "m",
				Brief: "only sync one module",
			},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			module := parser.GetOpt("module", "").String()
			// 无值开关的内容为空字符串，必须按参数是否存在判断。
			dryRun := parser.GetOpt("dry-run") != nil
			result, err := menusync.SyncWithOptions(ctx, menusync.Options{Module: module, DryRun: dryRun})
			if err != nil {
				return err
			}
			for _, change := range result.Changes {
				fmt.Printf("%s\t%s\tmenu_id=%d\n", change.Action, change.Key, change.MenuID)
			}
			if dryRun {
				fmt.Printf("预览完成，未写入数据库：新增=%d 已存在=%d\n", result.Created, result.Unchanged)
				return nil
			}
			if module != "" {
				g.Log().Infof(ctx, "菜单同步完成，模块: %s，新增: %d，已存在: %d", module, result.Created, result.Unchanged)
				return nil
			}
			g.Log().Infof(ctx, "菜单同步完成，新增: %d，已存在: %d", result.Created, result.Unchanged)
			return nil
		},
	}
	return []*gcmd.Command{check, sync}
}
