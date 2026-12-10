package config

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func ConfigureTimezone(ctx context.Context) error {
	zone, err := configuredTimezone(ctx)
	if err != nil {
		return err
	}
	return gtime.SetTimeZone(zone)
}

// DatabaseTime 返回按应用时区格式化的数据库时间，避免驱动再次转换 DATETIME 的时区。
// 独立部署命令也会调用此函数，因此不依赖服务启动时的全局时区初始化。
func DatabaseTime(ctx context.Context) (string, error) {
	return databaseTimeAt(ctx, time.Now())
}

func databaseTimeAt(ctx context.Context, now time.Time) (string, error) {
	zone, err := configuredTimezone(ctx)
	if err != nil {
		return "", err
	}
	// ToZone 复用 GoFrame 内置的时区缓存。
	value, err := gtime.New(now).ToZone(zone)
	if err != nil {
		return "", err
	}
	return value.Time.Format(time.DateTime), nil
}

func configuredTimezone(ctx context.Context) (string, error) {
	value, err := g.Cfg().Get(ctx, "app.timezone", "Asia/Shanghai")
	if err != nil {
		return "", err
	}
	return value.String(), nil
}
