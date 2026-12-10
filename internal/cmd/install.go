package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/internal/install"
)

func newInstallCommand() *gcmd.Command {
	return &gcmd.Command{
		Name:  "install",
		Usage: "install [--env=local] [--app-name=name] [--force]",
		Brief: "把配置文件、权限模型和迁移目录落地到当前项目（不连数据库）",
		Arguments: []gcmd.Argument{
			{Name: "env", Brief: "生成哪个环境的配置，默认 local"},
			{Name: "app-name", Brief: "应用标识，默认取当前目录名"},
			{Name: "force", Brief: "覆盖已存在的文件"},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) error {
			root, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("resolve working dir: %w", err)
			}

			// gcmd 对裸开关 --force 返回空串，无法区分"未出现"与"出现但无值"，
			// 因此直接扫描原始参数判断该开关是否被显式给出。
			force := forceFlagPresent(os.Args[1:])

			result, err := install.Run(install.Options{
				Root:    root,
				Env:     parser.GetOpt("env", "").String(),
				AppName: parser.GetOpt("app-name", "").String(),
				Force:   force,
			})
			if err != nil {
				return err
			}

			for _, file := range result.Created {
				fmt.Printf("创建 %s\n", filepath.ToSlash(file))
			}
			for _, file := range result.Overwritten {
				fmt.Printf("覆盖 %s\n", filepath.ToSlash(file))
			}
			for _, file := range result.Skipped {
				fmt.Printf("跳过 %s（已存在，--force 可覆盖）\n", filepath.ToSlash(file))
			}

			fmt.Printf("\n应用标识：%s\n环境：%s\n", result.AppName, result.Env)
			fmt.Println("\n下一步：")
			fmt.Println("  1. 按需修改配置文件中的数据库连接：", filepath.ToSlash(result.ConfigPath))
			fmt.Println("  2. 创建数据库")
			fmt.Println("  3. 执行迁移并初始化：")
			fmt.Println("       app migrate:up")
			fmt.Println("       app seed:system")
			fmt.Println("       app admin:create --username=admin")
			fmt.Println("  4. 启动：")
			fmt.Println("       app")
			return nil
		},
	}
}

// forceFlagPresent 判断原始参数中是否出现 --force。
// 支持 --force、--force=true、-force 三种写法；--force=false 视为关闭。
func forceFlagPresent(args []string) bool {
	for _, arg := range args {
		name, value, hasValue := strings.Cut(arg, "=")
		if strings.TrimLeft(name, "-") != "force" || !strings.HasPrefix(name, "-") {
			continue
		}
		if hasValue && (strings.EqualFold(value, "false") || value == "0") {
			return false
		}
		return true
	}
	return false
}
