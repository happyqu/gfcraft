package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/robfig/cron/v3"
)

type triggerSchedule struct {
	calendar      *cron.SpecSchedule
	interval      int64
	phase         int64
	ignoreSeconds bool
}

type scheduledTask struct {
	task       Task
	schedule   triggerSchedule
	generation uint64
	lastTick   time.Time
	remaining  int
	inFlight   bool
}

func (s *Scheduler) clock(ctx context.Context) {
	defer s.work.Done()
	untilNextSecond := func() time.Duration {
		return time.Until(time.Now().Truncate(time.Second).Add(time.Second))
	}
	timer := time.NewTimer(untilNextSecond())
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.tick(ctx, time.Now())
			timer.Reset(untilNextSecond())
		}
	}
}

func (s *Scheduler) tick(ctx context.Context, now time.Time) {
	if ctx.Err() != nil {
		return
	}
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	for code, entry := range s.scheduled {
		triggeredAt, due := entry.schedule.occurrence(now)
		if !due || !triggeredAt.After(entry.lastTick) || (entry.task.NoOverlap && entry.inFlight) {
			continue
		}
		if entry.schedule.ignoreSeconds && triggeredAt.Sub(entry.lastTick) < time.Minute {
			continue
		}
		if !s.beginWork() {
			return
		}
		entry.lastTick = triggeredAt
		entry.inFlight = entry.task.NoOverlap
		if entry.remaining > 0 {
			entry.remaining--
			if entry.remaining == 0 {
				delete(s.scheduled, code)
			}
		}
		go s.runScheduled(ctx, entry, entry.task, triggeredAt)
	}
}

func (s *Scheduler) runScheduled(ctx context.Context, entry *scheduledTask, task Task, triggeredAt time.Time) {
	defer s.work.Done()
	defer func() {
		if task.NoOverlap {
			s.refreshMu.Lock()
			entry.inFlight = false
			s.refreshMu.Unlock()
		}
		if failure := recover(); failure != nil {
			g.Log().Errorf(context.WithoutCancel(ctx), "schedule callback %s: %v", task.Code, failure)
		}
	}()
	if entry.generation != 0 && limitedRunMax(task.Mode, task.Times) > 0 {
		ctx = context.WithValue(ctx, limitedRunGenerationKey{}, entry.generation)
	}
	s.dispatch(ctx, task, TriggerSchedule, triggeredAt)
}

var triggerParser = cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

var monthNames = strings.NewReplacer(
	"january", "jan", "february", "feb", "march", "mar", "april", "apr",
	"june", "jun", "july", "jul", "august", "aug", "september", "sep",
	"october", "oct", "november", "nov", "december", "dec",
)

var weekdayNames = strings.NewReplacer(
	"sunday", "sun", "monday", "mon", "tuesday", "tue", "wednesday", "wed",
	"thursday", "thu", "friday", "fri", "saturday", "sat",
)

func parseTriggerSchedule(expression string, singleNode bool) (triggerSchedule, error) {
	fields := strings.Fields(strings.ToLower(expression))
	if len(fields) == 0 {
		return triggerSchedule{}, fmt.Errorf("empty cron expression")
	}
	if fields[0] == "@every" {
		if len(fields) != 2 {
			return triggerSchedule{}, fmt.Errorf("invalid @every expression %q", expression)
		}
		duration, err := gtime.ParseDuration(fields[1])
		if err != nil || duration < time.Second || duration%time.Second != 0 {
			return triggerSchedule{}, fmt.Errorf("@every requires a positive whole-second duration: %q", expression)
		}
		// Single-node jobs use the Unix epoch. Local jobs set their phase at registration.
		return triggerSchedule{interval: int64(duration / time.Second)}, nil
	}
	var minutePattern bool
	switch {
	case len(fields) == 1 && strings.HasPrefix(fields[0], "@"):
		minutePattern = true
	case len(fields) == 6:
		if fields[0] == "#" {
			fields[0] = "0"
			minutePattern = true
		}
		// GoFrame accepts full month/weekday names as well as abbreviations.
		fields[4] = monthNames.Replace(fields[4])
		fields[5] = weekdayNames.Replace(fields[5])
	default:
		return triggerSchedule{}, fmt.Errorf("cron requires six fields or a calendar descriptor: %q", expression)
	}
	schedule, err := triggerParser.Parse(strings.Join(fields, " "))
	if err != nil {
		return triggerSchedule{}, err
	}
	calendar, ok := schedule.(*cron.SpecSchedule)
	if !ok {
		return triggerSchedule{}, fmt.Errorf("unsupported cron expression %q", expression)
	}
	// GoFrame's minute patterns accept any second for EveryNode tasks.
	return triggerSchedule{calendar: calendar, ignoreSeconds: minutePattern && !singleNode}, nil
}

// occurrence checks one captured clock sample, never rounds a nonmatching
// second into a different occurrence and never replays missed ticks.
func (s triggerSchedule) occurrence(now time.Time) (time.Time, bool) {
	tick := now.Truncate(time.Second)
	if s.interval > 0 {
		return tick, (tick.Unix()-s.phase)%s.interval == 0
	}
	if s.calendar == nil {
		return time.Time{}, false
	}
	c := s.calendar
	// Match the GoFrame calendar semantics: day-of-month AND day-of-week.
	// robfig's Next uses traditional cron OR semantics, so only reuse its parser.
	matches := func(bits uint64, value int) bool { return bits&(uint64(1)<<uint(value)) != 0 }
	return tick, (s.ignoreSeconds || matches(c.Second, tick.Second())) &&
		matches(c.Minute, tick.Minute()) &&
		matches(c.Hour, tick.Hour()) &&
		matches(c.Dom, tick.Day()) &&
		matches(c.Month, int(tick.Month())) &&
		matches(c.Dow, int(tick.Weekday()))
}
