package dateutil

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

func TestFormatAndPhpLayout(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	c := FromTime(time.Date(2026, 5, 14, 9, 8, 7, 123456789, loc))

	if got := c.Format(DateTimeLayout); got != "2026-05-14 09:08:07" {
		t.Fatalf("Format(go layout) = %q, want %q", got, "2026-05-14 09:08:07")
	}
	if got := c.Format("Y-m-d H:i:s"); got != "2026-05-14 09:08:07" {
		t.Fatalf("Format(php layout) = %q, want %q", got, "2026-05-14 09:08:07")
	}
	if got := c.Format("ymd"); got != "260514" {
		t.Fatalf("Format(ymd) = %q, want %q", got, "260514")
	}
	if got := c.DateString(); got != "2026-05-14" {
		t.Fatalf("DateString() = %q, want %q", got, "2026-05-14")
	}
	if got := c.TimeString(); got != "09:08:07" {
		t.Fatalf("TimeString() = %q, want %q", got, "09:08:07")
	}
}

func TestParse(t *testing.T) {
	c, err := ParseLayoutInLocation("Y-m-d H:i:s", "2026-05-14 09:08:07", time.UTC)
	if err != nil {
		t.Fatalf("ParseLayoutInLocation() error = %v", err)
	}
	if got := c.Time(); !got.Equal(time.Date(2026, 5, 14, 9, 8, 7, 0, time.UTC)) {
		t.Fatalf("ParseLayoutInLocation() = %v", got)
	}

	c, err = ParseInLocation("20260514090807", time.UTC)
	if err != nil {
		t.Fatalf("ParseInLocation() error = %v", err)
	}
	if got := c.DateTimeString(); got != "2026-05-14 09:08:07" {
		t.Fatalf("ParseInLocation() = %q, want %q", got, "2026-05-14 09:08:07")
	}

	if _, err = Parse(""); err == nil {
		t.Fatal("Parse() error = nil, want error")
	}
}

func TestAddAndSub(t *testing.T) {
	c := FromTime(time.Date(2026, 5, 14, 9, 8, 7, 0, time.UTC)).
		AddYears(1).
		AddMonths(2).
		AddDays(3).
		AddHours(4).
		AddMinutes(5).
		AddSeconds(6)

	if got := c.DateTimeString(); got != "2027-07-17 13:13:13" {
		t.Fatalf("Add chain = %q, want %q", got, "2027-07-17 13:13:13")
	}

	c = c.SubYears(1).SubMonths(2).SubDays(3).SubHours(4).SubMinutes(5).SubSeconds(6)
	if got := c.DateTimeString(); got != "2026-05-14 09:08:07" {
		t.Fatalf("Sub chain = %q, want %q", got, "2026-05-14 09:08:07")
	}
}

func TestTimestamps(t *testing.T) {
	c := FromTime(time.Unix(1_765_432_100, 987_000_000))

	if got := c.Timestamp(); got != 1_765_432_100 {
		t.Fatalf("Timestamp() = %d, want %d", got, int64(1_765_432_100))
	}
	if got := c.TimestampMilli(); got != 1_765_432_100_987 {
		t.Fatalf("TimestampMilli() = %d, want %d", got, int64(1_765_432_100_987))
	}
	if got := FromTimestampMilli(1_765_432_100_987).TimestampMilli(); got != 1_765_432_100_987 {
		t.Fatalf("FromTimestampMilli().TimestampMilli() = %d", got)
	}
}

func TestNormalizeTime(t *testing.T) {
	base := gtime.NewFromStr("2026-05-14 09:08:07")
	if got := NormalizeTime(base); got != base {
		t.Fatal("NormalizeTime(*gtime.Time) should return the original pointer")
	}

	goTime := time.Date(2026, 5, 14, 9, 8, 7, 0, time.Local)
	if got := NormalizeTime(goTime).String(); got != "2026-05-14 09:08:07" {
		t.Fatalf("NormalizeTime(time.Time) = %q", got)
	}

	if got := NormalizeTime(int64(1_765_432_100)).Timestamp(); got != 1_765_432_100 {
		t.Fatalf("NormalizeTime(timestamp) = %d", got)
	}

	if got := NormalizeTime("2026-05-14 09:08:07").String(); got != "2026-05-14 09:08:07" {
		t.Fatalf("NormalizeTime(string datetime) = %q", got)
	}
}

func TestComponents(t *testing.T) {
	c := FromTime(time.Date(2026, 5, 14, 9, 8, 7, 0, time.UTC))

	if got := c.Year(); got != 2026 {
		t.Fatalf("Year() = %d, want %d", got, 2026)
	}
	if got := c.Month(); got != 5 {
		t.Fatalf("Month() = %d, want %d", got, 5)
	}
	if got := c.Day(); got != 14 {
		t.Fatalf("Day() = %d, want %d", got, 14)
	}
	if got := c.Hour(); got != 9 {
		t.Fatalf("Hour() = %d, want %d", got, 9)
	}
	if got := c.Minute(); got != 8 {
		t.Fatalf("Minute() = %d, want %d", got, 8)
	}
	if got := c.Second(); got != 7 {
		t.Fatalf("Second() = %d, want %d", got, 7)
	}
	if got := c.Weekday(); got != time.Thursday {
		t.Fatalf("Weekday() = %v, want %v", got, time.Thursday)
	}
}

func TestBoundariesAndCompare(t *testing.T) {
	c := FromTime(time.Date(2024, 2, 15, 9, 8, 7, 0, time.UTC))

	if got := c.StartOfDay().DateTimeString(); got != "2024-02-15 00:00:00" {
		t.Fatalf("StartOfDay() = %q", got)
	}
	if got := c.EndOfDay().DateTimeString(); got != "2024-02-15 23:59:59" {
		t.Fatalf("EndOfDay() = %q", got)
	}
	if got := c.EndOfDay().Time().Nanosecond(); got != 0 {
		t.Fatalf("EndOfDay().Nanosecond() = %d", got)
	}
	if got := c.StartOfWeek().DateTimeString(); got != "2024-02-12 00:00:00" {
		t.Fatalf("StartOfWeek() = %q", got)
	}
	if got := c.EndOfWeek().DateTimeString(); got != "2024-02-18 23:59:59" {
		t.Fatalf("EndOfWeek() = %q", got)
	}
	if got := c.StartOfWeekWith(time.Sunday).DateTimeString(); got != "2024-02-11 00:00:00" {
		t.Fatalf("StartOfWeekWith() = %q", got)
	}
	if got := c.EndOfWeekWith(time.Sunday).DateTimeString(); got != "2024-02-17 23:59:59" {
		t.Fatalf("EndOfWeekWith() = %q", got)
	}
	if got := c.StartOfMonth().DateTimeString(); got != "2024-02-01 00:00:00" {
		t.Fatalf("StartOfMonth() = %q", got)
	}
	if got := c.EndOfMonth().DateTimeString(); got != "2024-02-29 23:59:59" {
		t.Fatalf("EndOfMonth() = %q", got)
	}
	if got := c.EndOfMonth().Time().Nanosecond(); got != 0 {
		t.Fatalf("EndOfMonth().Nanosecond() = %d", got)
	}
	if got := c.FirstDayOfMonth().DateTimeString(); got != "2024-02-01 00:00:00" {
		t.Fatalf("FirstDayOfMonth() = %q", got)
	}
	if got := c.LastDayOfMonth().DateTimeString(); got != "2024-02-29 23:59:59" {
		t.Fatalf("LastDayOfMonth() = %q", got)
	}
	if got := c.FirstDayOfYear().DateTimeString(); got != "2024-01-01 00:00:00" {
		t.Fatalf("FirstDayOfYear() = %q", got)
	}
	if got := c.LastDayOfYear().DateTimeString(); got != "2024-12-31 23:59:59" {
		t.Fatalf("LastDayOfYear() = %q", got)
	}
	if !c.IsAfter(c.SubSeconds(1)) {
		t.Fatal("IsAfter() should report true")
	}
	if !c.IsBefore(c.AddSeconds(1)) {
		t.Fatal("IsBefore() should report true")
	}
	if !c.Equal(FromTime(c.Time())) {
		t.Fatal("Equal() should report true")
	}
}
