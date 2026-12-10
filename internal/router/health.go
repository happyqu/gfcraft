package router

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
)

// healthTimeout 是健康检查探测依赖的上限，避免探针被慢依赖拖住。
const healthTimeout = 2 * time.Second

type healthRes struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// registerHealth 注册存活与就绪探测。
// /healthz 只反映进程存活；/readyz 额外检查 MySQL 与 Redis，供负载均衡摘流。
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

// checkDependencies 探测数据库与 Redis，任一不可用即视为未就绪。
func checkDependencies(ctx context.Context) (healthRes, bool) {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	res := healthRes{Status: "ok", Checks: map[string]string{
		"mysql": "ok",
		"redis": "ok",
	}}
	healthy := true
	if _, err := g.DB().GetAll(ctx, "SELECT 1"); err != nil {
		res.Checks["mysql"] = err.Error()
		res.Status, healthy = "degraded", false
	}
	if err := checkRedis(ctx); err != nil {
		res.Checks["redis"] = err.Error()
		res.Status, healthy = "degraded", false
	}
	return res, healthy
}

// checkRedis 使用独立的短连接池，避免探测超时影响业务连接。
func checkRedis(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	config, ok := gredis.GetConfig()
	if !ok {
		value, err := g.Cfg().Get(ctx, "redis.default")
		if err != nil {
			return err
		}
		config, err = gredis.ConfigFromMap(value.Map())
		if err != nil {
			return err
		}
	}
	probeConfig := *config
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
