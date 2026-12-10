package app

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// TestWatchForcedExitForcesOnSecondSignal 用真实信号通道驱动强制退出逻辑，
// 不依赖向子进程发信号，因此各平台都能验证。
func TestWatchForcedExitForcesOnSecondSignal(t *testing.T) {
	original := exitProcess
	t.Cleanup(func() { exitProcess = original })
	exited := make(chan int, 1)
	exitProcess = func(code int) { exited <- code }

	signals := make(chan os.Signal, 2)
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		watchForcedExit(signals, done)
		close(finished)
	}()

	// 首个信号：应留给优雅退出，不终止进程。
	signals <- syscall.SIGTERM
	select {
	case code := <-exited:
		t.Fatalf("first signal forced exit with code %d", code)
	case <-time.After(200 * time.Millisecond):
	}

	// 第二个信号：必须立即终止进程。
	signals <- syscall.SIGTERM
	select {
	case code := <-exited:
		if code == 0 {
			t.Fatalf("forced exit code = %d, want non-zero", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second signal did not force exit")
	}
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("watchForcedExit did not return after forcing exit")
	}
}

// TestWatchForcedExitStopsOnDone 确认清理路径能让 watcher 正常退出，
// 避免退出流程结束后 goroutine 泄漏。
func TestWatchForcedExitStopsOnDone(t *testing.T) {
	signals := make(chan os.Signal, 1)
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		watchForcedExit(signals, done)
		close(finished)
	}()
	close(done)
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("watchForcedExit did not stop after done")
	}
}

// TestShouldForceExitBoundary 覆盖强制退出的信号计数边界。
func TestShouldForceExitBoundary(t *testing.T) {
	if shouldForceExit(1) {
		t.Fatal("first signal must not force exit")
	}
	if !shouldForceExit(2) {
		t.Fatal("second signal must force exit")
	}
	if !shouldForceExit(3) {
		t.Fatal("subsequent signals must force exit")
	}
}
