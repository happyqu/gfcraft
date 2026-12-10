package app

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/gogf/gf/v2/frame/g"
)

// processContext 将调用方取消、Ctrl+C 和 SIGTERM 统一转换为退出通知。
// 退出流程卡住时，第二个信号直接终止进程，避免只能干等或 kill -9。
//
// signal.NotifyContext 收到首个信号后只取消上下文，它注册的通道仍占用，
// 之后的信号会被静默吞掉；因此这里额外注册一个通道按次数识别强制退出。
func processContext(ctx context.Context) (context.Context, context.CancelFunc) {
	forced := make(chan os.Signal, 2)
	signal.Notify(forced, os.Interrupt, syscall.SIGTERM)
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	var once sync.Once
	go watchForcedExit(forced, done)
	return ctx, func() {
		once.Do(func() { close(done) })
		// 恢复默认信号处理，避免退出流程结束后信号仍被吞掉。
		signal.Stop(forced)
		stop()
	}
}

// exitProcess 是强制退出的执行点，抽成变量以便测试验证决策而不终止测试进程。
var exitProcess = os.Exit

// watchForcedExit 把首个信号留给优雅退出，从第二个信号起立即终止进程。
// 计数从头开始，因为首个信号正是触发 ctx 取消的那一个。
func watchForcedExit(signals <-chan os.Signal, done <-chan struct{}) {
	received := 0
	for {
		select {
		case sig := <-signals:
			received++
			if shouldForceExit(received) {
				g.Log().Warningf(context.Background(), "收到退出信号 %s（第 %d 个），跳过优雅退出并立即终止进程", sig, received)
				exitProcess(1)
				return
			}
		case <-done:
			return
		}
	}
}

// shouldForceExit 报告第 n 个退出信号是否应直接终止进程。
func shouldForceExit(received int) bool {
	return received > 1
}
