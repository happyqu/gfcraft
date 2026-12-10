package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gbuild"
	"github.com/gogf/gf/v2/os/gcmd"
)

// buildVersion 保留给未配置版本号时的构建期注入。
var buildVersion string

func newVersionCommand() *gcmd.Command {
	return &gcmd.Command{
		Name: "version", Usage: "version", Brief: "print build version",
		Func: func(ctx context.Context, _ *gcmd.Parser) error {
			fmt.Println(versionText(ctx))
			return nil
		},
	}
}

// versionText 优先读取配置版本号，未配置时沿用构建信息回退逻辑。
func versionText(ctx context.Context) string {
	if value, err := g.Cfg().Get(ctx, "version"); err == nil {
		if version := strings.TrimSpace(value.String()); version != "" {
			return version
		}
	}
	if buildVersion != "" {
		return buildVersion
	}
	info := gbuild.Info()
	if info.Version != "" || info.Git != "" {
		return fmt.Sprintf("version=%s commit=%s goframe=%s go=%s built=%s",
			firstNonEmpty(info.Version, "dev"), info.Git, info.GoFrame, info.Golang, info.Time)
	}
	return "version=dev"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
