package router

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/database/migration"
)

// healthTimeout 是健康检查探测依赖的上限，避免探针被慢依赖拖住。
const healthTimeout = 2 * time.Second

type healthRes struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// registerHealth 注册存活与就绪探测。
// /readyz 检查系统迁移和 Redis 连接，供负载均衡摘流。
func registerHealth(root *ghttp.RouterGroup) {
	root.GET("/healthz", func(r *ghttp.Request) {
		handler.Success("OK", healthRes{Status: "ok", Checks: map[string]string{}}, r)
	})
	root.GET("/readyz", func(r *ghttp.Request) {
		res, ok := checkDependencies(r.Context())
		if !ok {
			r.Response.WriteStatusExit(503, res)
			return
		}
		handler.Success("OK", res, r)
	})
}

func checkDependencies(ctx context.Context) (healthRes, bool) {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	res := healthRes{Status: "ok", Checks: map[string]string{
		"mysql": "ok",
	}}
	if err := checkDatabase(ctx); err != nil {
		res.Checks["mysql"] = "not_ready"
		res.Status = "degraded"
	}
	redisChecks := []struct{ name, group string }{
		{"redis", gredis.DefaultGroupName},
		{"redisCache", config.CacheRedisGroup},
	}
	if sessionGroup, err := config.SessionRedisGroup(ctx); err != nil {
		res.Checks["redisSession"] = "unavailable"
		res.Status = "degraded"
	} else {
		redisChecks = append(redisChecks, struct{ name, group string }{"redisSession", sessionGroup})
	}
	groupStatus := make(map[string]string, len(redisChecks))
	for _, check := range redisChecks {
		if status, checked := groupStatus[check.group]; checked {
			res.Checks[check.name] = status
			continue
		}
		status := "ok"
		if err := checkRedis(ctx, check.group); err != nil {
			status = "unavailable"
			res.Status = "degraded"
		}
		groupStatus[check.group] = status
		res.Checks[check.name] = status
	}
	return res, res.Status == "ok"
}

func checkDatabase(ctx context.Context) error {
	db, err := g.DB().Master()
	if err != nil {
		return err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return migration.RequireReady(ctx, conn)
}

// checkRedis 使用独立的短连接池，避免探测超时影响业务连接。
func checkRedis(ctx context.Context, group string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	redisConfig, ok := gredis.GetConfig(group)
	if !ok {
		value, err := g.Cfg().Get(ctx, "redis."+group)
		if err != nil {
			return err
		}
		redisConfig, err = gredis.ConfigFromMap(value.Map())
		if err != nil {
			return err
		}
	}
	if redisConfig.Address == "" {
		return fmt.Errorf("missing Redis address for %q", group)
	}
	probeConfig := *redisConfig
	probeConfig.MinIdle, probeConfig.MaxIdle, probeConfig.MaxActive = 0, 1, 1
	probeConfig.DialTimeout, probeConfig.ReadTimeout = healthTimeout, healthTimeout
	probeConfig.WriteTimeout, probeConfig.WaitTimeout = healthTimeout, healthTimeout
	client, err := gredis.New(&probeConfig)
	if err != nil {
		return err
	}
	defer client.Close(context.Background())
	// 当前 Redis 适配器不将 context deadline 用于 socket 读取。
	// 总时限到达时关闭独立连接，连握手阶段不回包也能及时结束。
	stop := context.AfterFunc(ctx, func() { _ = client.Close(context.Background()) })
	defer stop()
	_, err = client.Do(ctx, "PING")
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}
