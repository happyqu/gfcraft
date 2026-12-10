package config

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestTimezoneConfigurationHasSingleSource(t *testing.T) {
	// 包目录为 <repo>/config，仓库根在其上一级。
	for _, path := range []string{
		"../manifest/config/config.local.yaml.example",
		"../manifest/config/config.dev.yaml.example",
		"../manifest/config/config.test.yaml.example",
		"../manifest/config/config.prod.yaml.example",
	} {
		t.Run(path, func(t *testing.T) {
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// 修改唯一时区定义后，数据库配置也应随之改变。
			adapter, err := gcfg.NewAdapterContent(strings.Replace(string(content), "Asia/Shanghai", "America/New_York", 1))
			if err != nil {
				t.Fatal(err)
			}
			cfg := gcfg.NewWithAdapter(adapter)
			ctx := context.Background()
			for _, key := range []string{"app.timezone", "database.default.timezone"} {
				value, err := cfg.Get(ctx, key)
				if err != nil || value.String() != "America/New_York" {
					t.Fatalf("%s = %v, error = %v", key, value, err)
				}
			}
			link, err := cfg.Get(ctx, "database.default.link")
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(link.String(), "loc=") {
				t.Fatal("数据库连接串不应重复设置时区")
			}
		})
	}
}

func TestDatabaseTimeUsesConfiguredTimezone(t *testing.T) {
	// 同一时刻使用与应用不同的宿主机时区，验证写入时间不依赖系统或驱动时区。
	now := time.Date(2026, 11, 9, 12, 34, 56, 0, time.UTC).In(time.FixedZone("host", -4*60*60))
	for _, test := range []struct{ name, config, want string }{
		{"默认", `{"app":{}}`, "2026-11-09 20:34:56"},
		{"上海", "app:\n  timezone: Asia/Shanghai", "2026-11-09 20:34:56"},
		{"UTC", "app:\n  timezone: UTC", "2026-11-09 12:34:56"},
		{"纽约", "app:\n  timezone: America/New_York", "2026-11-09 07:34:56"},
		{"无效配置", "app:\n  timezone: Invalid/Timezone", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			previous := g.Cfg().GetAdapter()
			adapter, err := gcfg.NewAdapterContent(test.config)
			if err != nil {
				t.Fatal(err)
			}
			g.Cfg().SetAdapter(adapter)
			t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
			got, err := databaseTimeAt(context.Background(), now)
			if test.want == "" {
				if err == nil {
					t.Fatal("无效时区应返回错误")
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("数据库时间 = %q, 错误 = %v, 期望 = %q", got, err, test.want)
			}
		})
	}
}
