package dateutil

import (
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/utils/exception"
)

const (
	// DateLayout 是标准日期格式：YYYY-MM-DD。
	DateLayout = "2006-01-02"
	// TimeLayout 是标准时间格式：HH:mm:ss。
	TimeLayout = "15:04:05"
	// DateTimeLayout 是标准日期时间格式：YYYY-MM-DD HH:mm:ss。
	DateTimeLayout = "2006-01-02 15:04:05"
	// RFC3339Layout 是 RFC3339 日期时间格式。
	RFC3339Layout = time.RFC3339
)

var phpLayoutTokens = []struct {
	token  string
	layout string
}{
	{token: "Y", layout: "2006"},
	{token: "y", layout: "06"},
	{token: "m", layout: "01"},
	{token: "n", layout: "1"},
	{token: "d", layout: "02"},
	{token: "j", layout: "2"},
	{token: "H", layout: "15"},
	{token: "h", layout: "03"},
	{token: "g", layout: "3"},
	{token: "i", layout: "04"},
	{token: "s", layout: "05"},
	{token: "A", layout: "PM"},
	{token: "a", layout: "pm"},
	{token: "T", layout: "MST"},
	{token: "P", layout: "Z07:00"},
	{token: "O", layout: "Z0700"},
}

// Carbon 是一个受 PHP Carbon 启发的轻量不可变日期时间包装器。
type Carbon struct {
	t time.Time
}

// Now 返回当前本地时间。
func Now() Carbon {
	return FromTime(time.Now())
}

// Today 返回本地时区今天 00:00:00 的时间。
func Today() Carbon {
	return Now().StartOfDay()
}

// WeekFirstDay 返回本周第一天（周一）的开始时间。
func WeekFirstDay() Carbon {
	return Now().StartOfWeek()
}

// WeekLastDay 返回本周最后一天（周日）的结束时间。
func WeekLastDay() Carbon {
	return Now().EndOfWeek()
}

// MonthFirstDay 返回本月第一天的开始时间。
func MonthFirstDay() Carbon {
	return Now().StartOfMonth()
}

// MonthLastDay 返回本月最后一天的结束时间。
func MonthLastDay() Carbon {
	return Now().EndOfMonth()
}

// YearFirstDay 返回本年第一天的开始时间。
func YearFirstDay() Carbon {
	return Now().StartOfYear()
}

// YearLastDay 返回本年最后一天的结束时间。
func YearLastDay() Carbon {
	return Now().EndOfYear()
}

// FromTime 将 time.Time 包装为 Carbon。
func FromTime(t time.Time) Carbon {
	return Carbon{t: t}
}

// FromTimestamp 根据 Unix 秒级时间戳创建 Carbon。
func FromTimestamp(timestamp int64) Carbon {
	return FromTime(time.Unix(timestamp, 0))
}

// FromTimestampMilli 根据 Unix 毫秒级时间戳创建 Carbon。
func FromTimestampMilli(timestamp int64) Carbon {
	return FromTime(time.UnixMilli(timestamp))
}

// NormalizeTime 接受 gtime.Time、time.Time、秒级时间戳或日期字符串，统一转换为 GoFrame 时间。
func NormalizeTime(values ...any) *gtime.Time {
	if len(values) == 0 || values[0] == nil {
		return gtime.Now()
	}

	switch value := values[0].(type) {
	case *gtime.Time:
		if value != nil {
			return value
		}
	case time.Time:
		return gtime.New(value)
	case int:
		if value > 0 {
			return gtime.NewFromTimeStamp(int64(value))
		}
	case int64:
		if value > 0 {
			return gtime.NewFromTimeStamp(value)
		}
	case string:
		if value != "" {
			if parsed := gtime.NewFromStr(value); parsed != nil {
				return parsed
			}
			if timestamp := gconv.Int64(value); timestamp > 0 {
				return gtime.NewFromTimeStamp(timestamp)
			}
		}
	}
	return gtime.Now()
}

// Parse 使用常见日期时间格式解析本地时间。
func Parse(value string) (Carbon, error) {
	return ParseInLocation(value, time.Local)
}

// MustParse 使用常见日期时间格式解析本地时间，解析失败时 panic。
func MustParse(value string) Carbon {
	t, err := Parse(value)
	if err != nil {
		panic(err)
	}

	return t
}

// ParseLayout 使用指定格式解析本地时间，支持 Go layout，也支持 "Y-m-d H:i:s" 等 PHP 风格格式。
func ParseLayout(layout string, value string) (Carbon, error) {
	return ParseLayoutInLocation(layout, value, time.Local)
}

// ParseInLocation 使用常见日期时间格式解析指定时区的时间。
func ParseInLocation(value string, loc *time.Location) (Carbon, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Carbon{}, exception.Error("日期时间不能为空")
	}
	if loc == nil {
		loc = time.Local
	}

	layouts := []string{
		DateTimeLayout,
		DateLayout,
		TimeLayout,
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04",
		"2006/01/02 15:04:05",
		"2006/01/02",
		"20060102",
		"20060102150405",
	}
	for _, layout := range layouts {
		if t, err := parseWithLocation(layout, value, loc); err == nil {
			return FromTime(t), nil
		}
	}

	return Carbon{}, exception.Error("无效的日期时间：" + value)
}

// ParseLayoutInLocation 使用指定格式解析指定时区的时间，支持 Go layout，也支持 "Y-m-d H:i:s" 等 PHP 风格格式。
func ParseLayoutInLocation(layout string, value string, loc *time.Location) (Carbon, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Carbon{}, exception.Error("日期时间不能为空")
	}
	if loc == nil {
		loc = time.Local
	}

	t, err := parseWithLocation(GoLayout(layout), value, loc)
	if err != nil {
		return Carbon{}, exception.Error("日期时间解析失败：" + value + "，格式：" + layout)
	}

	return FromTime(t), nil
}

// GoLayout 将常见 PHP 日期格式符转换为 Go time layout；已是 Go layout 时原样返回。
func GoLayout(layout string) string {
	if strings.Contains(layout, "2006") || strings.Contains(layout, "15:04") {
		return layout
	}

	var builder strings.Builder
	escaped := false
	for _, r := range layout {
		char := string(r)
		if escaped {
			builder.WriteString(char)
			escaped = false
			continue
		}
		if char == "\\" {
			escaped = true
			continue
		}

		replaced := false
		for _, token := range phpLayoutTokens {
			if char == token.token {
				builder.WriteString(token.layout)
				replaced = true
				break
			}
		}
		if !replaced {
			builder.WriteString(char)
		}
	}

	return builder.String()
}

// Time 返回内部包装的 time.Time。
func (c Carbon) Time() time.Time {
	return c.t
}

// Format 格式化日期时间，支持 Go layout，也支持 "Y-m-d H:i:s" 等 PHP 风格格式。
func (c Carbon) Format(layout string) string {
	return c.t.Format(GoLayout(layout))
}

// DateString 返回 YYYY-MM-DD 格式的日期字符串。
func (c Carbon) DateString() string {
	return c.Format(DateLayout)
}

// TimeString 返回 HH:mm:ss 格式的时间字符串。
func (c Carbon) TimeString() string {
	return c.Format(TimeLayout)
}

// DateTimeString 返回 YYYY-MM-DD HH:mm:ss 格式的日期时间字符串。
func (c Carbon) DateTimeString() string {
	return c.Format(DateTimeLayout)
}

// Year 返回年份。
func (c Carbon) Year() int {
	return c.t.Year()
}

// Month 返回月份，范围 1-12。
func (c Carbon) Month() int {
	return int(c.t.Month())
}

// Day 返回日，范围 1-31。
func (c Carbon) Day() int {
	return c.t.Day()
}

// Hour 返回小时，范围 0-23。
func (c Carbon) Hour() int {
	return c.t.Hour()
}

// Minute 返回分钟，范围 0-59。
func (c Carbon) Minute() int {
	return c.t.Minute()
}

// Second 返回秒，范围 0-59。
func (c Carbon) Second() int {
	return c.t.Second()
}

// Weekday 返回星期。
func (c Carbon) Weekday() time.Weekday {
	return c.t.Weekday()
}

// Timestamp 返回 Unix 秒级时间戳。
func (c Carbon) Timestamp() int64 {
	return c.t.Unix()
}

// TimestampMilli 返回 Unix 毫秒级时间戳。
func (c Carbon) TimestampMilli() int64 {
	return c.t.UnixMilli()
}

// TimestampMicro 返回 Unix 微秒级时间戳。
func (c Carbon) TimestampMicro() int64 {
	return c.t.UnixMicro()
}

// TimestampNano 返回 Unix 纳秒级时间戳。
func (c Carbon) TimestampNano() int64 {
	return c.t.UnixNano()
}

// AddYears 增加指定年数。
func (c Carbon) AddYears(years int) Carbon {
	return FromTime(c.t.AddDate(years, 0, 0))
}

// AddMonths 增加指定月数。
func (c Carbon) AddMonths(months int) Carbon {
	return FromTime(c.t.AddDate(0, months, 0))
}

// AddDays 增加指定天数。
func (c Carbon) AddDays(days int) Carbon {
	return FromTime(c.t.AddDate(0, 0, days))
}

// AddHours 增加指定小时数。
func (c Carbon) AddHours(hours int) Carbon {
	return FromTime(c.t.Add(time.Duration(hours) * time.Hour))
}

// AddMinutes 增加指定分钟数。
func (c Carbon) AddMinutes(minutes int) Carbon {
	return FromTime(c.t.Add(time.Duration(minutes) * time.Minute))
}

// AddSeconds 增加指定秒数。
func (c Carbon) AddSeconds(seconds int) Carbon {
	return FromTime(c.t.Add(time.Duration(seconds) * time.Second))
}

// SubYears 减少指定年数。
func (c Carbon) SubYears(years int) Carbon {
	return c.AddYears(-years)
}

// SubMonths 减少指定月数。
func (c Carbon) SubMonths(months int) Carbon {
	return c.AddMonths(-months)
}

// SubDays 减少指定天数。
func (c Carbon) SubDays(days int) Carbon {
	return c.AddDays(-days)
}

// SubHours 减少指定小时数。
func (c Carbon) SubHours(hours int) Carbon {
	return c.AddHours(-hours)
}

// SubMinutes 减少指定分钟数。
func (c Carbon) SubMinutes(minutes int) Carbon {
	return c.AddMinutes(-minutes)
}

// SubSeconds 减少指定秒数。
func (c Carbon) SubSeconds(seconds int) Carbon {
	return c.AddSeconds(-seconds)
}

// StartOfDay 返回当天开始时间 00:00:00。
func (c Carbon) StartOfDay() Carbon {
	return FromTime(time.Date(c.t.Year(), c.t.Month(), c.t.Day(), 0, 0, 0, 0, c.t.Location()))
}

// EndOfDay 返回当天结束时间 23:59:59。
func (c Carbon) EndOfDay() Carbon {
	return FromTime(time.Date(c.t.Year(), c.t.Month(), c.t.Day(), 23, 59, 59, 0, c.t.Location()))
}

// StartOfWeek 返回本周第一天（周一）的开始时间。
func (c Carbon) StartOfWeek() Carbon {
	return c.StartOfWeekWith(time.Monday)
}

// EndOfWeek 返回本周最后一天（周日）的结束时间。
func (c Carbon) EndOfWeek() Carbon {
	return c.EndOfWeekWith(time.Monday)
}

// StartOfWeekWith 返回指定一周起始日所在周的开始时间。
func (c Carbon) StartOfWeekWith(firstWeekday time.Weekday) Carbon {
	weekday := c.t.Weekday()
	offset := (int(weekday) - int(firstWeekday) + 7) % 7
	return c.StartOfDay().SubDays(offset)
}

// EndOfWeekWith 返回指定一周起始日所在周的结束时间。
func (c Carbon) EndOfWeekWith(firstWeekday time.Weekday) Carbon {
	return c.StartOfWeekWith(firstWeekday).AddDays(6).EndOfDay()
}

// FirstDayOfWeek 返回本周第一天（周一）的开始时间。
func (c Carbon) FirstDayOfWeek() Carbon {
	return c.StartOfWeek()
}

// LastDayOfWeek 返回本周最后一天（周日）的结束时间。
func (c Carbon) LastDayOfWeek() Carbon {
	return c.EndOfWeek()
}

// StartOfMonth 返回当月开始时间。
func (c Carbon) StartOfMonth() Carbon {
	return FromTime(time.Date(c.t.Year(), c.t.Month(), 1, 0, 0, 0, 0, c.t.Location()))
}

// EndOfMonth 返回当月结束时间。
func (c Carbon) EndOfMonth() Carbon {
	return c.StartOfMonth().AddMonths(1).SubDays(1).EndOfDay()
}

// FirstDayOfMonth 返回当月第一天的开始时间。
func (c Carbon) FirstDayOfMonth() Carbon {
	return c.StartOfMonth()
}

// LastDayOfMonth 返回当月最后一天的结束时间。
func (c Carbon) LastDayOfMonth() Carbon {
	return c.EndOfMonth()
}

// StartOfYear 返回当年开始时间。
func (c Carbon) StartOfYear() Carbon {
	return FromTime(time.Date(c.t.Year(), time.January, 1, 0, 0, 0, 0, c.t.Location()))
}

// EndOfYear 返回当年结束时间。
func (c Carbon) EndOfYear() Carbon {
	return c.StartOfYear().AddYears(1).SubDays(1).EndOfDay()
}

// FirstDayOfYear 返回当年第一天的开始时间。
func (c Carbon) FirstDayOfYear() Carbon {
	return c.StartOfYear()
}

// LastDayOfYear 返回当年最后一天的结束时间。
func (c Carbon) LastDayOfYear() Carbon {
	return c.EndOfYear()
}

// IsZero 判断是否为零值时间。
func (c Carbon) IsZero() bool {
	return c.t.IsZero()
}

// IsBefore 判断当前时间是否早于 other。
func (c Carbon) IsBefore(other Carbon) bool {
	return c.t.Before(other.t)
}

// IsAfter 判断当前时间是否晚于 other。
func (c Carbon) IsAfter(other Carbon) bool {
	return c.t.After(other.t)
}

// Equal 判断当前时间是否等于 other。
func (c Carbon) Equal(other Carbon) bool {
	return c.t.Equal(other.t)
}

func parseWithLocation(layout string, value string, loc *time.Location) (time.Time, error) {
	if strings.Contains(layout, "Z07") || strings.Contains(layout, "MST") {
		return time.Parse(layout, value)
	}

	return time.ParseInLocation(layout, value, loc)
}
