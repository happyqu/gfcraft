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
	if !task.Enabled || task.Mode != consts.ModeNormal || !task.NoOverlap || !task.SingleNode || task.Critical {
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

func TestRegisteredBuilderUsesFinalDefinition(t *testing.T) {
	builder := New("shop.cleanup", "清理订单", func(context.Context) error { return nil })
	builder.DailyAt("02:30").Timeout(2 * time.Minute).Environments("prod").Between("01:00", "05:00")
	definition := builder.Build()
	if definition.Cron != "0 30 02 * * *" || definition.MaxRuntime != 2*time.Minute {
		t.Fatalf("final builder settings lost: %+v", definition)
	}
	builder.EveryMinute().Timeout(time.Minute)
	next := builder.Build()
	next.Envs[0] = "test"
	next.RunWindow.Start = "03:00"
	if definition.Cron != "0 30 02 * * *" || definition.MaxRuntime != 2*time.Minute ||
		definition.Envs[0] != "prod" || definition.RunWindow.Start != "01:00" {
		t.Fatalf("built task was mutated: %+v", definition)
	}
	if got := builder.Build(); got.Envs[0] != "prod" || got.RunWindow.Start != "01:00" {
		t.Fatalf("built task shares mutable configuration with builder: %+v", got)
	}
}

func TestCriticalBuilder(t *testing.T) {
	builder := New("ops.monitor", "关键监控", func(context.Context) error { return nil })
	if builder.Build().Critical {
		t.Fatal("ordinary tasks must be the default")
	}
	if builder.Critical().EveryMinute() != builder {
		t.Fatal("critical configuration must preserve the registered builder")
	}
	if !builder.Build().Critical {
		t.Fatal("critical flag not present in final task definition")
	}
}
