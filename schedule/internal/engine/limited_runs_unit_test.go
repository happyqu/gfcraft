package engine

import "testing"

// TestLimitedRunMax 计入次数的模式才能限制执行。
func TestLimitedRunMax(t *testing.T) {
	tests := []struct {
		mode  string
		times int
		want  int
	}{
		{ModeOnce, 0, 1},
		{ModeTimes, 3, 3},
		{ModeTimes, 0, 0},
		{ModeNormal, 0, 0},
		{ModeNormal, 5, 0},
	}
	for _, tt := range tests {
		if got := limitedRunMax(tt.mode, tt.times); got != tt.want {
			t.Fatalf("limitedRunMax(%q, %d) = %d, want %d", tt.mode, tt.times, got, tt.want)
		}
	}
}

// TestLimitedRunsExhausted 代次为 0 表示未启用计数模式，永不算耗尽。
func TestLimitedRunsExhausted(t *testing.T) {
	tests := []struct {
		name string
		cfg  taskConfig
		want bool
	}{
		{"generation zero", taskConfig{Mode: ModeOnce, LimitedRunGeneration: 0, LimitedRunCount: 1}, false},
		{"once not claimed", taskConfig{Mode: ModeOnce, LimitedRunGeneration: 1, LimitedRunCount: 0}, false},
		{"once claimed", taskConfig{Mode: ModeOnce, LimitedRunGeneration: 1, LimitedRunCount: 1}, true},
		{"times below limit", taskConfig{Mode: ModeTimes, Times: 3, LimitedRunGeneration: 1, LimitedRunCount: 2}, false},
		{"times at limit", taskConfig{Mode: ModeTimes, Times: 3, LimitedRunGeneration: 1, LimitedRunCount: 3}, true},
		{"normal never limited", taskConfig{Mode: ModeNormal, LimitedRunGeneration: 1, LimitedRunCount: 99}, false},
	}
	for _, tt := range tests {
		if got := limitedRunsExhausted(tt.cfg); got != tt.want {
			t.Fatalf("%s: limitedRunsExhausted = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestSameExecutionConfigIgnoresCounters 计数变化不应触发定时器重建。
func TestSameExecutionConfigIgnoresCounters(t *testing.T) {
	base := taskConfig{Code: "a", Cron: "0 * * * * *", Mode: ModeTimes, Times: 2, LimitedRunGeneration: 1}
	claimed := base
	claimed.LimitedRunCount = 2
	if !sameExecutionConfig(base, claimed) {
		t.Fatal("run count change must not count as config change")
	}

	changed := base
	changed.Cron = "0 0 * * * *"
	if sameExecutionConfig(base, changed) {
		t.Fatal("cron change must be treated as config change")
	}

	// 名称、分组、备注属于元数据，不触发重建。
	meta := base
	meta.Name, meta.Group, meta.Remark = "新名称", "新分组", "新备注"
	if !sameExecutionConfig(base, meta) {
		t.Fatal("metadata change must not count as config change")
	}
}

// TestSameExecutionConfigDetectsGeneration 代次变化意味着需要重新加载。
func TestSameExecutionConfigDetectsGeneration(t *testing.T) {
	base := taskConfig{Code: "a", Cron: "0 * * * * *", Mode: ModeOnce, LimitedRunGeneration: 1}
	next := base
	next.LimitedRunGeneration = 2
	if sameExecutionConfig(base, next) {
		t.Fatal("generation change must be treated as config change")
	}
}
