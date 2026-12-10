package engine

import "testing"

func TestLimitedRunConfigComparison(t *testing.T) {
	cfg := taskConfig{Code: "once", Mode: ModeOnce, LimitedRunGeneration: 1}
	if limitedRunsExhausted(cfg) {
		t.Fatal("new generation exhausted")
	}
	claimed := cfg
	claimed.LimitedRunCount = 1
	if !limitedRunsExhausted(claimed) || !sameExecutionConfig(cfg, claimed) {
		t.Fatal("claim count must exhaust without changing execution config")
	}
	reset := claimed
	reset.LimitedRunGeneration++
	reset.LimitedRunCount = 0
	if limitedRunsExhausted(reset) || sameExecutionConfig(claimed, reset) {
		t.Fatal("new generation must rearm the task")
	}
	reset.Mode = ModeNormal
	reset.LimitedRunCount = 100
	if limitedRunsExhausted(reset) {
		t.Fatal("ordinary mode has no run budget")
	}
}
