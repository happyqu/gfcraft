package app

import (
	"context"
	"strings"
	"testing"
)

func TestRunTaskRequiresTaskCode(t *testing.T) {
	err := RunTask(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "--task") || !strings.Contains(err.Error(), "schedule:list") {
		t.Fatalf("missing task error: %v", err)
	}
}
