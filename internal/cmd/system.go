package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/gogf/gf/v2/os/gcmd"
	"golang.org/x/term"

	"github.com/happyqu/gfcraft/internal/module/system/service/admin/provisioning"
)

func newSystemCommands() []*gcmd.Command {
	return []*gcmd.Command{
		{Name: "seed:system", Usage: "seed:system", Brief: "补充内置角色和超级管理员权限", Func: func(ctx context.Context, _ *gcmd.Parser) error {
			db, err := deploymentDB()
			if err != nil {
				return err
			}
			if err := provisioning.SeedSystem(ctx, db); err != nil {
				return err
			}
			fmt.Println("seed:system：执行完成")
			return nil
		}},
		{Name: "admin:create", Usage: "admin:create --username=admin [--email=admin@example.com]", Brief: "创建超级管理员，不覆盖已有账号",
			Arguments: []gcmd.Argument{{Name: "username", Brief: "管理员用户名"}, {Name: "email", Brief: "管理员邮箱，开启邮箱 MFA 时必填"}},
			Func: func(ctx context.Context, p *gcmd.Parser) error {
				username := p.GetOpt("username", "").String()
				if username == "" {
					return fmt.Errorf("必须指定 --username")
				}
				password, err := readAdminPassword()
				if err != nil {
					return err
				}
				defer clear(password)
				db, err := deploymentDB()
				if err != nil {
					return err
				}
				id, err := provisioning.CreateAdmin(ctx, db, username, string(password), p.GetOpt("email", "").String())
				if err != nil {
					return err
				}
				fmt.Printf("管理员已创建：username=%s id=%d\n", username, id)
				return nil
			}},
		{Name: "admin:reset-password", Usage: "admin:reset-password --username=admin", Brief: "重置现有后台用户的密码",
			Arguments: []gcmd.Argument{{Name: "username", Brief: "后台用户名"}},
			Func: func(ctx context.Context, parser *gcmd.Parser) error {
				username := parser.GetOpt("username", "").String()
				if username == "" {
					return fmt.Errorf("必须指定 --username")
				}
				password, err := readAdminPassword()
				if err != nil {
					return err
				}
				defer clear(password)
				if err := provisioning.ResetAdminPassword(ctx, username, string(password)); err != nil {
					return err
				}
				fmt.Printf("后台用户 %q 的密码已重置\n", username)
				return nil
			}},
	}
}

func readAdminPassword() ([]byte, error) {
	// Use the documented name, retaining the legacy deployment variable
	// as a fallback for existing noninteractive deployment scripts.
	for _, key := range []string{"GFCRAFT_ADMIN_PASSWORD", "GOADMIN_ADMIN_PASSWORD"} {
		if value, ok := os.LookupEnv(key); ok {
			if value == "" {
				return nil, fmt.Errorf("%s 不能为空", key)
			}
			return []byte(value), nil
		}
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf("需要交互终端；自动化部署可通过 GFCRAFT_ADMIN_PASSWORD 传入密码")
	}
	fmt.Fprint(os.Stderr, "请输入密码：")
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, err
	}
	fmt.Fprint(os.Stderr, "请再次输入密码：")
	confirmation, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	defer clear(confirmation)
	if err != nil {
		clear(password)
		return nil, err
	}
	if !bytes.Equal(password, confirmation) {
		clear(password)
		return nil, fmt.Errorf("两次输入的密码不一致")
	}
	return password, nil
}
