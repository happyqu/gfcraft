// Package app 负责应用组件装配、运行模式和进程生命周期管理。
package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/schedule"
	_ "github.com/happyqu/gfcraft/storage/oss"
)

// Run 统一协调所选组件的启动、信号处理和退出清理。
func Run(ctx context.Context, mode string) (err error) {
	if mode != "http" && mode != "schedule" && mode != "all" {
		return fmt.Errorf("invalid app.mode %q: expected http, schedule or all", mode)
	}
	if err = PrepareTasks(ctx); err != nil {
		return err
	}
	ctx, cancel := processContext(ctx)
	defer cancel()
	var httpServer *ghttp.Server
	schedulerRunning := false
	switch {
	case mode == "schedule":
		if err = schedule.Start(ctx); err != nil {
			return err
		}
		schedulerRunning = true
		defer rollbackScheduler(ctx, &schedulerRunning, &err)
	case mode == "all" && scheduleEnabled(ctx):
		if err = schedule.Start(ctx); err != nil {
			return err
		}
		schedulerRunning = true
		defer rollbackScheduler(ctx, &schedulerRunning, &err)
	case mode == "all":
		// all 模式下 schedule.enabled=false 是操作者对执行器的显式关闭，
		// 只影响调度组件，不应连带停掉 HTTP；独立调度模式仍由执行器报错。
		g.Log().Warningf(ctx, "schedule.enabled=false: all 模式仅启动 HTTP，需要调度执行器请使用 --mode=schedule")
	}
	if mode == "http" || mode == "all" {
		if httpServer, err = startHTTP(ctx, businessModules.routerOptions(ctx)); err != nil {
			return err
		}
	}
	g.Log().Infof(ctx, "application started mode=%s", mode)
	<-ctx.Done()
	return shutdownComponents(ctx, httpServer, &schedulerRunning)
}

const (
	defaultShutdownTimeout = 30
	shutdownReportGrace    = time.Second
)

// shutdownComponents 并行排空 HTTP 与调度器，并在总时限内收敛各自错误。
func shutdownComponents(ctx context.Context, httpServer *ghttp.Server, schedulerRunning *bool) (err error) {
	stopCtx, stop := context.WithTimeout(context.Background(), shutdownWait(ctx))
	defer stop()
	done := make(chan error, 2)
	count := 0
	if httpServer != nil {
		count++
		// GoFrame 的 Shutdown 不接收超时上下文，由外层限制等待。
		go func() { done <- httpServer.Shutdown() }()
	}
	if *schedulerRunning {
		count++
		*schedulerRunning = false
		go func() { done <- schedule.Shutdown(stopCtx) }()
	}
	for i := 0; i < count; i++ {
		select {
		case componentErr := <-done:
			err = errors.Join(err, componentErr)
		case <-stopCtx.Done():
			return errors.Join(err, stopCtx.Err())
		}
	}
	return err
}

// shutdownTimeout 读取组件排空等待秒数，配置无效时使用 30 秒。
// HTTP 排空时限与调度器等待共用此配置解析逻辑。
func shutdownTimeout(ctx context.Context) time.Duration {
	seconds := g.Cfg().MustGet(ctx, "app.shutdownTimeout", defaultShutdownTimeout).Int()
	if seconds <= 0 {
		seconds = defaultShutdownTimeout
	}
	return time.Duration(seconds) * time.Second
}

// shutdownWait 是整体退出等待时长：组件排空使用 app.shutdownTimeout，
// 再留出汇报余量，保证组件自身的错误先于总超时返回。
func shutdownWait(ctx context.Context) time.Duration {
	return shutdownTimeout(ctx) + shutdownReportGrace
}
