package engine

import (
	"context"
	"testing"
	"time"
)

func TestReservedCapacity(t *testing.T) {
	s := NewScheduler()
	s.SetRuntimeConfig(RuntimeConfig{MaxConcurrent: 5, CriticalReserved: 1})
	normal := Task{Code: "point.expire"}
	critical := Task{Code: "shop.wxpay-query-refund"}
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
	s.SetRuntimeConfig(RuntimeConfig{MaxConcurrent: 2, CriticalReserved: 1, WhenBusy: WhenBusyWait, BusyWaitTimeout: time.Millisecond})
	critical := Task{Code: "shop.wxpay-query-refund"}
	normal := Task{Code: "point.expire"}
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
