package menu

import "testing"

func TestQuickCreateStatusValue(t *testing.T) {
	if got := quickCreateStatusValue(nil); got != 1 {
		t.Fatalf("expected nil status to default to 1, got %d", got)
	}

	disabled := 0
	if got := quickCreateStatusValue(&disabled); got != 0 {
		t.Fatalf("expected explicit status 0, got %d", got)
	}

	enabled := 1
	if got := quickCreateStatusValue(&enabled); got != 1 {
		t.Fatalf("expected explicit status 1, got %d", got)
	}

	invalid := 9
	if got := quickCreateStatusValue(&invalid); got != 1 {
		t.Fatalf("expected invalid status to default to 1, got %d", got)
	}
}
