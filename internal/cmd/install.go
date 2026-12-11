package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/internal/install"
)

type installEnvironmentKey struct{}

// RunProjectInstaller initializes a Go module before it has an application entry point.
func RunProjectInstaller(ctx context.Context, args []string, env string) error {
	root := gcmd.Command{Name: "gfcraft", Brief: "初始化 GFCraft 业务项目"}
	if err := root.AddCommand(newInstallCommand(true)); err != nil {
		return err
	}
	ctx = context.WithValue(ctx, installEnvironmentKey{}, env)
	_, err := root.RunWithSpecificArgs(ctx, args)
	return err
}

func newInstallCommand(bootstrap bool) *gcmd.Command {
	brief := "生成 Makefile、项目配置、权限模型和 GoFrame CLI 文件"
	if bootstrap {
		brief = "生成项目入口、Makefile、配置和 GoFrame CLI 文件"
	}
	return &gcmd.Command{
		Name:  "install",
		Usage: "install [--env=local] [--app-name=name] [--force] [--reset-hack] [--yes]",
		Brief: brief,
		Arguments: []gcmd.Argument{
			{Name: "env", Brief: "生成哪个环境的配置，默认 local"},
			{Name: "app-name", Brief: "应用标识，默认取当前目录名"},
			{Name: "force", Brief: "覆盖当前环境的应用配置和权限模型"},
			{Name: "reset-hack", Brief: "覆盖已有的 GoFrame CLI 配置和 Makefile 片段"},
			{Name: "yes", Brief: "跳过覆盖确认（用于自动化脚本）"},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) error {
			root, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("resolve working dir: %w", err)
			}

			// gcmd 对裸开关 --force 返回空串，无法区分"未出现"与"出现但无值"，
			// 因此直接扫描原始参数判断该开关是否被显式给出。
			args := os.Args[1:]
			force := forceFlagPresent(args)
			resetHack := switchFlagPresent(args, "reset-hack")
			assumeYes := switchFlagPresent(args, "yes")
			env, _ := ctx.Value(installEnvironmentKey{}).(string)

			options := install.Options{
				Root:      root,
				Env:       env,
				AppName:   parser.GetOpt("app-name", "").String(),
				Force:     force,
				ResetHack: resetHack,
				Bootstrap: bootstrap,
			}

			if plan := install.PlanInstall(options); plan.RequiresConfirmation() {
				if !assumeYes && !confirmOverwrite(plan.OverwritePaths) {
					fmt.Println("已取消，未修改任何文件。")
					return nil
				}
			}

			result, err := install.Run(options)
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
				fmt.Printf("跳过 %s（已存在）\n", filepath.ToSlash(file))
			}
			if result.PreservedPasswordKey {
				fmt.Println("\n已沿用原有 app.password.key：数据库中的密码仍然有效。")
			}

			fmt.Printf("\n应用标识：%s\n环境：%s\n", result.AppName, result.Env)
			if len(result.Created) == 0 && len(result.Overwritten) == 0 {
				fmt.Println("\n项目已初始化，无需重复安装。")
				return nil
			}
			command := "app"
			if bootstrap {
				command = "go run ."
			}
			if result.Env != "local" {
				command += " --env=" + result.Env
			}
			fmt.Println("\n下一步：")
			fmt.Println("  1. 按需修改配置文件中的数据库连接：", filepath.ToSlash(result.ConfigPath))
			fmt.Println("  2. 创建数据库")
			fmt.Println("  3. 执行迁移并初始化：")
			fmt.Println("       " + command + " migrate:up")
			fmt.Println("       " + command + " seed:system")
			fmt.Println("       " + command + " admin:create --username=admin")
			fmt.Println("       " + command + " menu:sync")
			fmt.Println("  4. 启动：")
			fmt.Println("       " + command)
			return nil
		},
	}
}

// confirmOverwrite 就覆盖既有项目设置向用户二次确认。
func confirmOverwrite(paths []string) bool {
	fmt.Println("将覆盖以下文件，其中已有的修改会被重置。")
	for _, path := range paths {
		fmt.Println("  " + filepath.ToSlash(path))
	}
	fmt.Print("请确认要继续？[y/N]: ")

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		// 非交互环境（无 stdin）时不做危险操作。
		fmt.Println()
		return false
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true
	default:
		return false
	}
}

// forceFlagPresent 判断原始参数中是否出现 --force。
// 支持 --force、--force=true、-force 三种写法；--force=false 视为关闭。
func forceFlagPresent(args []string) bool {
	return switchFlagPresent(args, "force")
}

// switchFlagPresent 判断某个布尔开关是否被显式打开。
func switchFlagPresent(args []string, name string) bool {
	for _, arg := range args {
		trimmed := arg
		if !strings.HasPrefix(trimmed, "-") {
			continue
		}
		key, value, hasValue := strings.Cut(trimmed, "=")
		if strings.TrimLeft(key, "-") != name {
			continue
		}
		if hasValue && (strings.EqualFold(value, "false") || value == "0") {
			return false
		}
		return true
	}
	return false
}
