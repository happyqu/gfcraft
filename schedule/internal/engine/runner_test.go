package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/util/gconv"
)

func withNoopScheduleRecorders(t *testing.T) {
	t.Helper()
	oldUpdateTaskStatus := updateTaskStatus
	oldRecordLog := recordLog
	updateTaskStatus = func(ctx context.Context, task Task, status, message string) {}
	recordLog = func(ctx context.Context, task Task, trigger string, started time.Time, result runResult) {}
	t.Cleanup(func() {
		updateTaskStatus = oldUpdateTaskStatus
		recordLog = oldRecordLog
	})
}

func TestDispatchSyncWaitsForTaskCompletion(t *testing.T) {
	withNoopScheduleRecorders(t)
	scheduler := NewScheduler()
	started := make(chan struct{})
	release := make(chan struct{})
	finished := false

	task := Task{
		Code:       "sync_wait",
		Name:       "sync wait",
		Enabled:    true,
		MaxRuntime: time.Second,
		Handler: func(ctx context.Context) error {
			close(started)
			<-release
			finished = true
			return nil
		},
	}

	done := make(chan runResult, 1)
	go func() {
		done <- scheduler.dispatchSync(context.Background(), task, TriggerManual)
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}

	select {
	case <-done:
		t.Fatal("dispatchSync returned before handler completed")
	default:
	}

	close(release)
	result := <-done
	if result.status != StatusSuccess {
		t.Fatalf("status = %q, want %q", result.status, StatusSuccess)
	}
	if !finished {
		t.Fatal("handler should complete before dispatchSync returns")
	}
}

func TestDispatchSyncReturnsTaskError(t *testing.T) {
	withNoopScheduleRecorders(t)
	scheduler := NewScheduler()
	wantErr := errors.New("boom")
	task := Task{
		Code:       "sync_error",
		Name:       "sync error",
		Enabled:    true,
		MaxRuntime: time.Second,
		Handler: func(ctx context.Context) error {
			return wantErr
		},
	}

	result := scheduler.dispatchSync(context.Background(), task, TriggerManual)
	if result.status != StatusFailed {
		t.Fatalf("status = %q, want %q", result.status, StatusFailed)
	}
	if result.errText != wantErr.Error() {
		t.Fatalf("errText = %q, want %q", result.errText, wantErr.Error())
	}
}

// 只模拟本模块使用的 Redis 原子命令，不访问实际 Redis 或数据库。
type scheduleRedisValue struct {
	value   string
	expires time.Time
}

type scheduleRedisStub struct {
	gredis.Adapter
	mu          sync.Mutex
	offline     bool
	failTrigger bool
	values      map[string]scheduleRedisValue
}

func (r *scheduleRedisStub) Do(ctx context.Context, command string, args ...any) (*gvar.Var, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.offline {
		return nil, errors.New("Redis unavailable")
	}
	switch command {
	case "PING":
		return gvar.New("PONG"), nil
	case "SET":
		key := gconv.String(args[0])
		if r.failTrigger && strings.HasPrefix(key, "schedule:trigger:") {
			return nil, errors.New("trigger write failed")
		}
		if gconv.String(args[2]) != "NX" || gconv.String(args[3]) != "PX" {
			return nil, errors.New("SET must use NX PX")
		}
		if value, ok := r.values[key]; ok && time.Now().Before(value.expires) {
			return gvar.New(nil), nil
		}
		r.values[key] = scheduleRedisValue{gconv.String(args[1]), time.Now().Add(time.Duration(gconv.Int64(args[4])) * time.Millisecond)}
		return gvar.New("OK"), nil
	case "EVAL":
		key := gconv.String(args[2])
		if value, ok := r.values[key]; ok && value.value == gconv.String(args[3]) {
			delete(r.values, key)
			return gvar.New(1), nil
		}
		return gvar.New(0), nil
	}
	return nil, fmt.Errorf("unexpected Redis command %s", command)
}

func stubScheduleRedis(t *testing.T, group string) *scheduleRedisStub {
	t.Helper()
	gredis.SetConfig(&gredis.Config{Address: "127.0.0.1:1"}, group)
	client := g.Redis(group)
	previous := client.GetAdapter()
	stub := &scheduleRedisStub{Adapter: previous, values: map[string]scheduleRedisValue{}}
	client.SetAdapter(stub)
	t.Cleanup(func() { client.SetAdapter(previous) })
	return stub
}

func TestPrepareExecutionReportsRedisFailureAndAllowsRetry(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(`{"schedule":{"redisGroup":"schedule-prepare-test"}}`)
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	group := g.Cfg().MustGet(context.Background(), "schedule.redisGroup", "default").String()
	redis := stubScheduleRedis(t, group)
	redis.offline = true
	s := NewScheduler()
	defer closeScheduler(t, s)
	if err := s.PrepareExecution(context.Background()); err == nil {
		t.Fatal("Redis failure was hidden")
	}
	if s.ready || s.redisLockReady {
		t.Fatal("failed initialization marked execution ready")
	}
	redis.offline = false
	if err := s.PrepareExecution(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !s.ready || !s.redisLockReady {
		t.Fatal("retry did not initialize execution")
	}
}

func TestEnvironmentEligibilityUsesSelectedConfig(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	ctx := context.Background()
	for _, env := range []string{"", "local", "dev", "test", "prod", "PROD", "uat-cn", "UAT"} {
		adapter, err := gcfg.NewAdapterContent(`{"app":{"env":"` + env + `"}}`)
		if err != nil {
			t.Fatal(err)
		}
		g.Cfg().SetAdapter(adapter)
		if envAllowed(ctx, []string{"prod"}) != (env == "prod") {
			t.Fatalf("production eligibility for env %q", env)
		}
		if !envAllowed(ctx, nil) {
			t.Fatal("unrestricted task rejected")
		}
		if env != "" && !envAllowed(ctx, []string{env}) {
			t.Fatalf("custom environment %q rejected", env)
		}
	}
}

func TestSingleNodeDeduplicatesScheduledTriggerAfterLockRelease(t *testing.T) {
	withNoopScheduleRecorders(t)
	const group = "schedule_trigger_test"
	redis := stubScheduleRedis(t, group)
	a, b := NewScheduler(), NewScheduler()
	defer closeScheduler(t, a)
	defer closeScheduler(t, b)
	a.SetRedisLockGroup(group)
	b.SetRedisLockGroup(group)
	runs := 0
	task := normalizeTask(Task{Code: "same-trigger", Enabled: true, SingleNode: true, Handler: func(context.Context) error { runs++; return nil }})
	at := time.Now().Truncate(time.Second).Add(123 * time.Millisecond)
	if result := a.dispatchSyncAt(context.Background(), task, TriggerSchedule, at); result.status != StatusSuccess {
		t.Fatalf("first result: %+v", result)
	}
	if _, held := redis.values["schedule:task:"+task.Code]; held {
		t.Fatal("execution lock was not released")
	}
	// 同一触发秒稍晚到达，且前一个节点已经执行完并释放了执行锁。
	if result := b.dispatchSyncAt(context.Background(), task, TriggerSchedule, at.Add(500*time.Millisecond)); result.message != "single_node_triggered" {
		t.Fatalf("duplicate result: %+v", result)
	}
	if runs != 1 {
		t.Fatalf("same trigger executed %d times", runs)
	}
	key := fmt.Sprintf("schedule:trigger:%s:%d", task.Code, at.Unix())
	if value, ok := redis.values[key]; !ok || !value.expires.After(time.Now()) {
		t.Fatal("trigger marker missing or has no expiration")
	}
	if result := b.dispatchSyncAt(context.Background(), task, TriggerSchedule, at.Add(time.Second)); result.status != StatusSuccess {
		t.Fatalf("next trigger: %+v", result)
	}
	// 后台/CLI 手动执行使用现有执行锁，不被同一秒的定时标记误拦截。
	for i := 0; i < 2; i++ {
		if result := a.dispatchSyncAt(context.Background(), task, TriggerManual, at); result.status != StatusSuccess {
			t.Fatalf("manual result: %+v", result)
		}
	}
	if runs != 4 {
		t.Fatalf("runs=%d, want 4", runs)
	}
	allNodes := task
	allNodes.Code = "every-node"
	allNodes.SingleNode = false
	for _, scheduler := range []*Scheduler{a, b} {
		if result := scheduler.dispatchSyncAt(context.Background(), allNodes, TriggerSchedule, at); result.status != StatusSuccess {
			t.Fatalf("every-node result: %+v", result)
		}
	}
	if runs != 6 {
		t.Fatalf("every-node task did not run on both nodes: %d", runs)
	}
}

func TestScheduledTriggerWriteFailureDoesNotExecuteHandler(t *testing.T) {
	withNoopScheduleRecorders(t)
	const group = "schedule_trigger_error_test"
	redis := stubScheduleRedis(t, group)
	redis.failTrigger = true
	s := NewScheduler()
	defer closeScheduler(t, s)
	s.SetRedisLockGroup(group)
	runs := 0
	task := normalizeTask(Task{Code: "trigger-error", Enabled: true, SingleNode: true, Handler: func(context.Context) error { runs++; return nil }})
	result := s.dispatchSync(context.Background(), task, TriggerSchedule)
	if result.status != StatusFailed || runs != 0 {
		t.Fatalf("failure ran handler: result=%+v runs=%d", result, runs)
	}
	if _, held := redis.values["schedule:task:"+task.Code]; held {
		t.Fatal("failed trigger write leaked execution lock")
	}
}

func TestRunWindowBoundaries(t *testing.T) {
	for _, tc := range []struct {
		start, end, now string
		want            bool
	}{
		{"", "", "12:00", true}, {"09:00", "17:00", "09:00", true},
		{"09:00", "17:00", "17:00", true}, {"09:00", "17:00", "08:59", false},
		{"09:00", "17:00", "17:01", false}, {"22:00", "02:00", "22:00", true},
		{"22:00", "02:00", "23:59", true}, {"22:00", "02:00", "00:00", true},
		{"22:00", "02:00", "02:00", true}, {"22:00", "02:00", "02:01", false},
		{"22:00", "02:00", "12:00", false}, {"09:00", "09:00", "09:00", true},
		{"09:00", "09:00", "09:01", false}, {"09:00", "", "23:00", true},
		{"", "09:00", "08:00", true}, {"9:00", "17:00", "10:00", false},
		{"24:00", "", "10:00", false}, {"", "02:60", "10:00", false},
	} {
		if got := inRunWindowAt(&RunWindow{Start: tc.start, End: tc.end}, tc.now); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
	if !inRunWindowAt(nil, "12:00") {
		t.Fatal("nil window restricted execution")
	}
	if err := ValidateRunWindow("22:00", "02:00"); err != nil {
		t.Fatal(err)
	}
	cfg := taskConfig{Cron: "0 * * * * *", Mode: ModeNormal, MaxRuntimeSeconds: 30, RunWindowStart: "9:00"}
	if _, err := validateConfig(cfg); err == nil {
		t.Fatal("invalid window accepted by executor validation")
	}
}

func TestTrimMessageUsesCharactersAndPreservesUTF8(t *testing.T) {
	for _, tc := range []struct {
		value     string
		max, want int
	}{
		{strings.Repeat("错", 167), 500, 167}, {strings.Repeat("错", 501), 500, 500},
		{strings.Repeat("🙂", 501), 500, 500}, {strings.Repeat("a", 501), 500, 500},
		{"消息", 0, 0}, {"消息", -1, 0}, {"", 500, 0},
	} {
		got := trimMessage(tc.value, tc.max)
		if !utf8.ValidString(got) || utf8.RuneCountInString(got) != tc.want {
			t.Fatalf("invalid truncation: chars=%d want=%d UTF8=%v", utf8.RuneCountInString(got), tc.want, utf8.ValidString(got))
		}
	}
}

func TestDistributedCalendarOccurrenceDeduplication(t *testing.T) {
	withNoopScheduleRecorders(t)
	const group = "schedule_calendar_trigger_test"
	stubScheduleRedis(t, group)
	a, b := NewScheduler(), NewScheduler()
	defer closeScheduler(t, a)
	defer closeScheduler(t, b)
	a.SetRedisLockGroup(group)
	b.SetRedisLockGroup(group)
	runs := 0
	task := normalizeTask(Task{Code: "calendar", Enabled: true, SingleNode: true, Handler: func(context.Context) error { runs++; return nil }})
	schedule, err := parseTriggerSchedule(task.Cron, task.SingleNode)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().Truncate(time.Minute)
	first, due := schedule.occurrence(at.Add(100 * time.Millisecond))
	if !due {
		t.Fatal("minute boundary did not match")
	}
	second, due := schedule.occurrence(at.Add(900 * time.Millisecond))
	if !due || !first.Equal(second) {
		t.Fatal("nodes did not select the same calendar occurrence")
	}
	if result := a.dispatchSyncAt(context.Background(), task, TriggerSchedule, first); result.status != StatusSuccess {
		t.Fatalf("first result: %+v", result)
	}
	// Selection happens before refresh/admission waits. Even when a second
	// node resumes in a later second, it keeps the originally captured tick.
	if result := b.dispatchSyncAt(context.Background(), task, TriggerSchedule, second); result.message != "single_node_triggered" {
		t.Fatalf("duplicate result: %+v", result)
	}
	if runs != 1 {
		t.Fatalf("runs = %d, want 1", runs)
	}
	if _, due := schedule.occurrence(at.Add(time.Second)); due {
		t.Fatal("a late timer wakeup replayed a missed calendar occurrence")
	}
}

func TestStaleDistributedOccurrenceIsNotReplayed(t *testing.T) {
	withNoopScheduleRecorders(t)
	const group = "schedule_stale_trigger_test"
	stubScheduleRedis(t, group)
	s := NewScheduler()
	defer closeScheduler(t, s)
	s.SetRedisLockGroup(group)
	task := normalizeTask(Task{Code: "stale", Enabled: true, SingleNode: true, Handler: func(context.Context) error {
		t.Error("stale occurrence executed")
		return nil
	}})
	at := time.Now().Add(-s.config.BusyWaitTimeout - time.Minute - time.Second)
	if result := s.dispatchSyncAt(context.Background(), task, TriggerSchedule, at); result.message != "stale_trigger" {
		t.Fatalf("stale result: %+v", result)
	}
}
