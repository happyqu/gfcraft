package config

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// AdminTokenLifetime 返回后台登录凭据的闲置有效期（秒），独立于业务 Session。
func AdminTokenLifetime(ctx context.Context) (time.Duration, error) {
	value, err := g.Cfg().Get(ctx, "adminx.login.tokenLifetime", 7200)
	if err != nil {
		return 0, err
	}
	seconds, err := strconv.ParseInt(value.String(), 10, 64)
	if err != nil || seconds < 1 || seconds > 7200 {
		return 0, fmt.Errorf("invalid config adminx.login.tokenLifetime=%q, expected integer seconds between 1 and 7200", value.String())
	}
	return time.Duration(seconds) * time.Second, nil
}
