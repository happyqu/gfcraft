package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
)

func TestMetadataChangesDoNotRearmCompletedLimitedTasks(t *testing.T) {
	withNoopScheduleRecorders(t)
	for _, mode := range []string{ModeOnce, ModeTimes} {
		t.Run(mode, func(t *testing.T) {
			s := NewScheduler()
			defer closeScheduler(t, s)
			var runs atomic.Int32
			completed := make(chan struct{}, 2)
			task := normalizeTask(Task{Code: mode, Cron: "* * * * * *", Mode: mode, Times: 2, Enabled: true, Handler: func(context.Context) error {
				runs.Add(1)
				completed <- struct{}{}
				return nil
			}})
			s.Register(task)
			cfg := configFromTask(task)
			configs := map[string]taskConfig{task.Code: cfg}
			if err := s.reconcile(context.Background(), configs); err != nil {
				t.Fatal(err)
			}
			want := 1
			if mode == ModeTimes {
				want = 2
			}
			at := s.scheduledEntry(task.Code).lastTick
			for i := 0; i < want; i++ {
				at = at.Add(time.Second)
				s.tick(context.Background(), at)
				select {
				case <-completed:
				case <-time.After(5 * time.Second):
					t.Fatal("limited task did not complete")
				}
			}
			s.work.Wait()
			if s.IsScheduled(task.Code) {
				t.Fatal("limited task was not exhausted")
			}
			cfg.Name, cfg.Group, cfg.Remark = "new name", "new group", "new remark"
			configs[task.Code] = cfg
			if err := s.reconcile(context.Background(), configs); err != nil {
				t.Fatal(err)
			}
			if s.IsScheduled(task.Code) || runs.Load() != int32(want) {
				t.Fatal("metadata rearmed an exhausted task")
			}
			// Changing an execution field intentionally creates a new timer.
			cfg.Cron = "0 * * * * *"
			configs[task.Code] = cfg
			if err := s.reconcile(context.Background(), configs); err != nil || !s.IsScheduled(task.Code) {
				t.Fatalf("execution change did not rearm task: %v", err)
			}
		})
	}
}

func TestMetadataUpdatesReachExistingCallback(t *testing.T) {
	withNoopScheduleRecorders(t)
	s := NewScheduler()
	defer closeScheduler(t, s)
	task := normalizeTask(Task{Code: "metadata", Cron: "0 0 1 1 * *", Enabled: true, Handler: func(context.Context) error { return nil }})
	s.Register(task)
	cfg := configFromTask(task)
	configs := map[string]taskConfig{task.Code: cfg}
	if err := s.reconcile(context.Background(), configs); err != nil {
		t.Fatal(err)
	}
	entry := s.scheduledEntry(task.Code)
	cfg.Name, cfg.Remark = "updated", "updated remark"
	configs[task.Code] = cfg
	if err := s.reconcile(context.Background(), configs); err != nil {
		t.Fatal(err)
	}
	if s.scheduledEntry(task.Code) != entry {
		t.Fatal("metadata replaced timer")
	}
	var recorded Task
	recordLog = func(_ context.Context, task Task, _ string, _ time.Time, _ runResult) { recorded = task }
	next := entry.lastTick.AddDate(1, 0, 0)
	s.tick(context.Background(), time.Date(next.Year(), 1, 1, 1, 0, 0, 0, next.Location()))
	s.work.Wait()
	if recorded.Name != cfg.Name || recorded.Remark != cfg.Remark {
		t.Fatalf("callback used stale metadata: %+v", recorded)
	}
}

func TestRequestAndDirectExecutionShareEligibility(t *testing.T) {
	withNoopScheduleRecorders(t)
	s := NewScheduler()
	defer closeScheduler(t, s)
	for _, scenario := range []string{"disabled-manual", "environment", "window"} {
		t.Run(scenario, func(t *testing.T) {
			runs := 0
			task := normalizeTask(Task{Code: scenario, Handler: func(context.Context) error { runs++; return nil }})
			if scenario == "environment" {
				task.Envs = []string{"nonexistent-test-environment"}
			}
			if scenario == "window" {
				// A minute that is guaranteed to differ from the current minute.
				at := time.Now().Add(10 * time.Minute).Format("15:04")
				task.RunWindow = &RunWindow{Start: at, End: at}
			}
			direct := s.dispatchSync(context.Background(), task, TriggerManual)
			queued := s.executeRequest(context.Background(), task, configFromTask(task), true)
			if direct != queued {
				t.Fatalf("direct=%+v queued=%+v", direct, queued)
			}
			wantRuns := 0
			if scenario == "disabled-manual" {
				wantRuns = 2
			}
			if runs != wantRuns {
				t.Fatalf("runs=%d, want %d", runs, wantRuns)
			}
		})
	}
}

func TestInvalidRequestConfigurationIsLogged(t *testing.T) {
	withNoopScheduleRecorders(t)
	s := NewScheduler()
	defer closeScheduler(t, s)
	runs, logs := 0, 0
	task := normalizeTask(Task{Code: "invalid-request", Handler: func(context.Context) error { runs++; return nil }})
	recordLog = func(_ context.Context, recorded Task, trigger string, _ time.Time, result runResult) {
		logs++
		if recorded.Code != task.Code || trigger != TriggerManual || result.status != StatusFailed {
			t.Fatalf("unexpected failure log: %+v %+v", recorded, result)
		}
	}
	for _, exists := range []bool{false, true} {
		cfg := configFromTask(task)
		cfg.Cron = "invalid"
		result := s.executeRequest(context.Background(), task, cfg, exists)
		if result.status != StatusFailed {
			t.Fatalf("invalid request result: %+v", result)
		}
	}
	if runs != 0 || logs != 2 {
		t.Fatalf("runs=%d logs=%d", runs, logs)
	}
}

func TestClaimedRequestExecutesAfterPollingCancellation(t *testing.T) {
	withNoopScheduleRecorders(t)
	s := NewScheduler()
	defer closeScheduler(t, s)
	type traceKey struct{}
	pollCtx, cancel := context.WithCancel(context.WithValue(context.Background(), traceKey{}, "worker"))
	runCtx := context.WithoutCancel(pollCtx)
	cancel()
	runs := 0
	task := normalizeTask(Task{Code: "independent-request", Handler: func(ctx context.Context) error {
		runs++
		if ctx.Err() != nil || gdb.DBFromCtx(ctx) != nil || ctx.Value(traceKey{}) != "worker" {
			t.Error("handler did not receive the independent business context")
		}
		return nil
	}})
	result := s.executeRequest(runCtx, task, configFromTask(task), true)
	if result.status != StatusSuccess || runs != 1 {
		t.Fatalf("claimed request did not finish: %+v; runs=%d", result, runs)
	}
}
