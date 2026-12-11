package engine

import (
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/robfig/cron/v3"
)

// triggerSchedule uses a deterministic wall-clock schedule for distributed tasks.
// The timer wakes the callback; this matcher selects the actual occurrence and
// returns the very same timestamp for the Redis claim.
type triggerSchedule struct {
	calendar *cron.SpecSchedule
	interval int64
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

func parseTriggerSchedule(expression string) (triggerSchedule, error) {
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
		// Unlike registration-relative timers, every node shares this epoch phase.
		return triggerSchedule{interval: int64(duration / time.Second)}, nil
	}
	switch {
	case len(fields) == 1 && strings.HasPrefix(fields[0], "@"):
		// Calendar descriptors are aligned to their exact calendar boundary.
	case len(fields) == 6:
		if fields[0] == "#" {
			fields[0] = "0"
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
	return triggerSchedule{calendar: calendar}, nil
}

// occurrence checks one captured clock sample, never rounds a nonmatching
// second into a different occurrence and never replays missed ticks.
func (s triggerSchedule) occurrence(now time.Time) (time.Time, bool) {
	tick := now.Truncate(time.Second)
	if s.interval > 0 {
		return tick, tick.Unix()%s.interval == 0
	}
	if s.calendar == nil {
		return time.Time{}, false
	}
	c := s.calendar
	// Match the GoFrame calendar semantics: day-of-month AND day-of-week.
	// robfig's Next uses traditional cron OR semantics, so only reuse its parser.
	matches := func(bits uint64, value int) bool { return bits&(uint64(1)<<uint(value)) != 0 }
	return tick, matches(c.Second, tick.Second()) &&
		matches(c.Minute, tick.Minute()) &&
		matches(c.Hour, tick.Hour()) &&
		matches(c.Dom, tick.Day()) &&
		matches(c.Month, int(tick.Month())) &&
		matches(c.Dow, int(tick.Weekday()))
}
