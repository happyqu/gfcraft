package cmd

import (
	"context"
	"fmt"
	"runtime"
	"runtime/debug"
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

func versionText(ctx context.Context) string {
	var app string
	if value, err := g.Cfg().Get(ctx, "version"); err == nil {
		app = strings.TrimSpace(value.String())
	}
	info := gbuild.Info()
	craft, frame := "dev", info.GoFrame
	if build, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range build.Deps {
			version := dep.Version
			if dep.Replace != nil {
				version = firstNonEmpty(dep.Replace.Version, "local")
			}
			switch dep.Path {
			case "github.com/happyqu/gfcraft":
				craft = version
			case "github.com/gogf/gf/v2":
				frame = version
			}
		}
	}
	return fmt.Sprintf("Application: %s\nGFCraft: %s\nGoFrame: %s\nGo: %s",
		firstNonEmpty(app, buildVersion, info.Version, "dev"), craft, firstNonEmpty(frame, "dev"), runtime.Version())
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
