package task

import (
	"context"
	"testing"
	"time"

	"github.com/happyqu/gfcraft/schedule/consts"
)

func TestNewTaskDefaults(t *testing.T) {
	task := New("point.expire", "处理过期积分", func(ctx context.Context) error { return nil }).Build()

	if task.Group != "point" {
		t.Fatalf("Group = %q, want point", task.Group)
	}
	if task.Command != "point:expire" {
		t.Fatalf("Command = %q, want point:expire", task.Command)
	}
	if !task.Enabled || task.Mode != consts.ModeNormal || !task.NoOverlap || !task.SingleNode {
		t.Fatalf("unexpected defaults: %+v", task)
	}
	if task.MaxRuntime != 5*time.Minute {
		t.Fatalf("MaxRuntime = %s, want 5m", task.MaxRuntime)
	}
}

func TestBuilderOverrides(t *testing.T) {
	task := New("point.level-settle", "处理成长值等级到期", func(ctx context.Context) error { return nil }).
		DailyAt("03:10").
		Timeout(10 * time.Minute).
		Disabled().
		AllowOverlap().
		EveryNode().
		Build()

	if task.Cron != "0 10 03 * * *" {
		t.Fatalf("Cron = %q, want 0 10 03 * * *", task.Cron)
	}
	if task.Enabled || task.NoOverlap || task.SingleNode {
		t.Fatalf("unexpected override flags: %+v", task)
	}
	if task.MaxRuntime != 10*time.Minute {
		t.Fatalf("MaxRuntime = %s, want 10m", task.MaxRuntime)
	}
}
