package timeutil

import (
	"context"
	"fmt"
	"time"
)

// NowUTC 获取UTC时间
func NowUTC() time.Time {
	return Now().UTC()
}

// NowServer 获取服务器本地时间
func NowServer() time.Time {
	return Now().In(ServerLocation)
}

// ToServerTime 转换为服务器时间
func ToServerTime(t time.Time) time.Time {
	return t.In(ServerLocation)
}

// ToUserTime 根据用户时区转换时间
func ToUserTime(t time.Time, timezone string) (time.Time, error) {
	if timezone == "" {
		timezone = DefaultConfig.UserTimezoneFallback
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}
	return t.In(loc), nil
}

// GetUserLocalTime 获取用户本地时间
func GetUserLocalTime(ctx context.Context, t time.Time) (time.Time, error) {
	// 从context获取用户时区设置
	if timezone, ok := ctx.Value("timezone").(string); ok && timezone != "" {
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			return time.Time{}, err
		}
		return t.In(loc), nil
	}
	return t, nil
}

// FormatTime 格式化时间
func FormatTime(t time.Time, format string) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(format)
}

// FormatNullableTime 格式化可空时间
func FormatNullableTime(t *time.Time, format string) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format(format)
}

// ParseTime 解析时间字符串
func ParseTime(timeStr string) (time.Time, error) {
	if timeStr == "" {
		return time.Time{}, fmt.Errorf("empty time string")
	}

	// 支持多种格式
	formats := []string{
		time.RFC3339,
		DefaultConfig.APIDateTimeFormat,
		DefaultConfig.DatetimeFormat,
		DefaultConfig.DateFormat,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.000",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t.UTC(), nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse time: %s", timeStr)
}

// ValidateTimeRange 验证时间范围
func ValidateTimeRange(start, end time.Time) error {
	if start.IsZero() {
		return fmt.Errorf("start time cannot be zero")
	}

	if end.IsZero() {
		return fmt.Errorf("end time cannot be zero")
	}

	if start.After(end) {
		return fmt.Errorf("start time cannot be after end time")
	}

	// 检查时间是否在合理范围内
	now := Now()
	if start.After(now.Add(365 * 24 * time.Hour)) {
		return fmt.Errorf("start time is too far in the future")
	}

	return nil
}

// IsValidTime 检查时间是否有效
func IsValidTime(t *time.Time) bool {
	return t != nil && !t.IsZero() && t.After(time.Time{})
}

// GetTimeDuration 获取时间差
func GetTimeDuration(start, end *time.Time) *time.Duration {
	if start == nil || end == nil {
		return nil
	}
	duration := end.Sub(*start)
	return &duration
}

// GetStartOfDay 获取一天开始时间
func GetStartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// GetEndOfDay 获取一天结束时间
func GetEndOfDay(t time.Time) time.Time {
	start := GetStartOfDay(t)
	return start.Add(24 * time.Hour).Add(-time.Nanosecond)
}

// GetStartOfWeek 获取一周开始时间（周一）
func GetStartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return GetStartOfDay(t.AddDate(0, 0, -weekday+1))
}

// GetStartOfMonth 获取一月开始时间
func GetStartOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// GetStartOfYear 获取一年开始时间
func GetStartOfYear(t time.Time) time.Time {
	return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
}

// IsExpired 检查是否过期
func IsExpired(t time.Time) bool {
	return t.Before(Now())
}

// IsWithinRange 检查时间是否在范围内
func IsWithinRange(t, start, end time.Time) bool {
	return (t.Equal(start) || t.After(start)) && (t.Equal(end) || t.Before(end))
}

// TruncateToDay 截断到天
func TruncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// TruncateToHour 截断到小时
func TruncateToHour(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
}

// TruncateToMinute 截断到分钟
func TruncateToMinute(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())
}

// AddBusinessDays 添加工作日（排除周末）
func AddBusinessDays(t time.Time, days int) time.Time {
	result := t
	for i := 0; i < days; {
		result = result.AddDate(0, 0, 1)
		weekday := result.Weekday()
		if weekday != time.Saturday && weekday != time.Sunday {
			i++
		}
	}
	return result
}

// GetAge 计算年龄
func GetAge(birthday time.Time) int {
	now := Now()
	age := now.Year() - birthday.Year()
	if now.Month() < birthday.Month() || (now.Month() == birthday.Month() && now.Day() < birthday.Day()) {
		age--
	}
	return age
}
