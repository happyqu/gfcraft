package engine

import (
	"context"
	"testing"
	"time"
)

func TestReservedCapacity(t *testing.T) {
	s := NewScheduler()
	normal := Task{Code: "example.normal", Handler: func(context.Context) error { return nil }}
	critical := Task{Code: "example.critical", Critical: true, Handler: func(context.Context) error { return nil }}
	s.Register(normal)
	s.Register(critical)
	s.SetRuntimeConfig(RuntimeConfig{MaxConcurrent: 5, CriticalReserved: 1})
	for i := 0; i < 4; i++ {
		if !s.tryAcquireSlot(normal) {
			t.Fatal("normal capacity unavailable")
		}
	}
	if s.tryAcquireSlot(normal) {
		t.Fatal("reserved capacity consumed by normal task")
	}
	if !s.tryAcquireSlot(critical) {
		t.Fatal("critical capacity unavailable")
	}
	if s.tryAcquireSlot(critical) {
		t.Fatal("global capacity exceeded")
	}
	s.releaseSlot(critical)
	for i := 0; i < 4; i++ {
		s.releaseSlot(normal)
	}
	if len(s.sem) != 0 || len(s.normalSem) != 0 {
		t.Fatal("capacity leaked")
	}
}

func TestCapacityWaitTimeout(t *testing.T) {
	s := NewScheduler()
	critical := Task{Code: "example.critical", Critical: true, Handler: func(context.Context) error { return nil }}
	normal := Task{Code: "example.normal", Handler: func(context.Context) error { return nil }}
	s.Register(critical)
	s.Register(normal)
	s.SetRuntimeConfig(RuntimeConfig{MaxConcurrent: 2, CriticalReserved: 1, WhenBusy: WhenBusyWait, BusyWaitTimeout: time.Millisecond})
	for i := 0; i < 2; i++ {
		if !s.tryAcquireSlot(critical) {
			t.Fatal("critical capacity unavailable")
		}
	}
	if s.acquireSlot(context.Background(), normal) {
		t.Fatal("unexpected admission")
	}
	if len(s.normalSem) != 0 {
		t.Fatal("normal capacity leaked after timeout")
	}
	s.releaseSlot(critical)
	s.releaseSlot(critical)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if s.acquireSlot(ctx, normal) {
		t.Fatal("cancelled context admitted")
	}
}

func TestUnusedCriticalReservationIsReleased(t *testing.T) {
	handler := func(context.Context) error { return nil }
	for _, tc := range []struct {
		name  string
		tasks []Task
	}{
		{name: "no critical task"},
		{name: "disabled module only", tasks: []Task{{Code: "disabled.critical", Critical: true, ModuleDisabled: true, Handler: handler}}},
		{name: "old business names are ordinary", tasks: []Task{{Code: "shop.wxpay-query-refund", Handler: handler}, {Code: "shop.cancel-timeout-unpaid-order", Handler: handler}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScheduler()
			for _, definition := range tc.tasks {
				s.Register(definition)
			}
			s.SetRuntimeConfig(RuntimeConfig{MaxConcurrent: 5, CriticalReserved: 1})
			if s.config.CriticalReserved != 0 || s.normalSem != nil {
				t.Fatalf("unused reservation: %+v, normal capacity %d", s.config, cap(s.normalSem))
			}
			normal := Task{Code: "example.normal"}
			for i := 0; i < 5; i++ {
				if !s.tryAcquireSlot(normal) {
					t.Fatal("normal task could not use all available capacity")
				}
			}
			if s.tryAcquireSlot(normal) {
				t.Fatal("global capacity exceeded")
			}
			for i := 0; i < 5; i++ {
				s.releaseSlot(normal)
			}
			if len(s.sem) != 0 || len(s.normalSem) != 0 {
				t.Fatal("capacity leaked")
			}
		})
	}
}

func TestCriticalReservationBounds(t *testing.T) {
	for _, tc := range []struct {
		maxConcurrent int
		requested     int
		want          int
	}{
		{1, 3, 0},
		{5, 9, 4},
		{5, -1, 0},
		{5, 0, 0},
		{5, 1, 1},
	} {
		s := NewScheduler()
		// 任务默认停用仍可在后台启用或手动执行，故保留代码定义的关键分类。
		s.Register(Task{Code: "ops.monitor", Critical: true, Enabled: false, Handler: func(context.Context) error { return nil }})
		s.SetRuntimeConfig(RuntimeConfig{MaxConcurrent: tc.maxConcurrent, CriticalReserved: tc.requested})
		wantNormal := 0
		if tc.want > 0 {
			wantNormal = tc.maxConcurrent - tc.want
		}
		if s.config.CriticalReserved != tc.want || cap(s.normalSem) != wantNormal {
			t.Fatalf("reservation for %+v: %+v", tc, s.config)
		}
	}
}

func TestRuntimeTaskConfigPreservesCriticalClassification(t *testing.T) {
	base := Task{Code: "example.critical", Group: "example", Critical: true}
	config := configFromTask(base)
	config.Group = "ordinary"
	config.Enabled = true
	if actual := applyTaskConfig(base, config); !actual.Critical {
		t.Fatal("runtime configuration removed code-owned critical flag")
	}
	base.Critical = false
	if actual := applyTaskConfig(base, config); actual.Critical {
		t.Fatal("runtime configuration promoted a normal task")
	}
}
