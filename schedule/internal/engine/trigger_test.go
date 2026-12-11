package engine

import (
	"context"
	"testing"
	"time"
)

func TestCalendarTriggerOccurrences(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	at := time.Date(2026, 12, 10, 3, 0, 0, 0, loc) // Thursday
	for _, tc := range []struct {
		cron  string
		delta time.Duration
		want  bool
	}{
		{"0 * * * * *", 900 * time.Millisecond, true},
		{"0 * * * * *", time.Second, false},
		{"0 */5 * * * *", 5 * time.Minute, true},
		{"0 */5 * * * *", time.Minute, false},
		{"*/10 * * * * *", 10 * time.Second, true},
		{"*/10 * * * * *", 11 * time.Second, false},
		{"0 0 3 10 December Thursday", 0, true},
		{"0 0 3 10 December Friday", 0, false},
		{"0 0 3 11 December Thursday", 0, false},
		{"0 0 3 ? DEC THU", 0, true},
		{"# 0 3 * * *", 0, true},
		{"# 0 3 * * *", time.Second, false},
		{"@hourly", 0, true},
		{"@hourly", time.Second, false},
		{"@daily", 0, false},
	} {
		s, err := parseTriggerSchedule(tc.cron, true)
		if err != nil {
			t.Fatalf("%q: %v", tc.cron, err)
		}
		tick, due := s.occurrence(at.Add(tc.delta))
		if due != tc.want {
			t.Errorf("%q at %s: due=%v want %v", tc.cron, at.Add(tc.delta), due, tc.want)
		}
		if due && !tick.Equal(at.Add(tc.delta).Truncate(time.Second)) {
			t.Errorf("unstable timestamp for %q: %v", tc.cron, tick)
		}
	}
}

func TestEveryNodeMinutePatterns(t *testing.T) {
	withNoopScheduleRecorders(t)
	ctx := context.Background()
	hour := time.Now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	for _, tc := range []struct {
		expression string
		period     time.Duration
	}{
		{"# * * * * *", time.Minute},
		{"@hourly", time.Hour},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			s := NewScheduler()
			defer closeScheduler(t, s)
			runs := 0
			task := normalizeTask(Task{Code: "test.minute", Cron: tc.expression, Enabled: true, NoOverlap: true,
				Handler: func(context.Context) error { runs++; return nil }})
			s.Register(task)
			if err := s.reconcile(ctx, map[string]taskConfig{task.Code: configFromTask(task)}); err != nil {
				t.Fatal(err)
			}

			for _, step := range []struct {
				offset time.Duration
				want   int
			}{
				{5 * time.Second, 1},
				{6 * time.Second, 1},
				{time.Minute, 1},
				{tc.period + 5*time.Second, 2},
			} {
				s.tick(ctx, hour.Add(step.offset))
				s.work.Wait()
				if runs != step.want {
					t.Fatalf("after %s ran %d times, want %d", step.offset, runs, step.want)
				}
			}
		})
	}
}

func TestIntervalTriggerSharesEpochPhase(t *testing.T) {
	a, err := parseTriggerSchedule("@every 5s", true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := parseTriggerSchedule("@every 5s", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, second := range []int64{100, 101, 105, 106} {
		at := time.Unix(second, 0)
		left, dueA := a.occurrence(at.Add(100 * time.Millisecond))
		right, dueB := b.occurrence(at.Add(950 * time.Millisecond))
		if !left.Equal(right) || dueA != dueB || dueA != (second%5 == 0) {
			t.Fatalf("inconsistent interval occurrence at %s: %v/%v", at, dueA, dueB)
		}
	}
}

func TestInvalidTriggerExpressions(t *testing.T) {
	for _, expr := range []string{
		"", "invalid", "0 * * * *", "*/0 * * * * *", "60 * * * * *",
		"0 99 * * * *", "@every", "@every 0s", "@every -5s", "@every 500ms",
		"@every 1500ms", "@unknown",
	} {
		if _, err := parseTriggerSchedule(expr, true); err == nil {
			t.Errorf("accepted invalid cron %q", expr)
		}
	}
}
