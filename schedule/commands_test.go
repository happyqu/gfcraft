package schedule

import (
	"strings"
	"testing"

	scheduletask "github.com/happyqu/gfcraft/schedule/task"
)

func TestTaskListDistinguishesMissingConfiguration(t *testing.T) {
	task := scheduletask.Task{Code: "test.task", Name: "test", Enabled: true, Cron: "0 * * * * *", Mode: ModeNormal}
	missing := taskListLine(task, false)
	if !strings.Contains(missing, "pending-sync") || strings.Contains(missing, "enabled") || strings.Contains(missing, task.Cron) {
		t.Fatalf("missing configuration presented as executable: %s", missing)
	}
	for _, enabled := range []bool{true, false} {
		task.Enabled = enabled
		line := taskListLine(task, true)
		want := "disabled"
		if enabled {
			want = "enabled"
		}
		if !strings.Contains(line, "| "+want+" | synced") || strings.Contains(line, "registered") {
			t.Fatalf("unexpected task state: %s", line)
		}
	}
}
