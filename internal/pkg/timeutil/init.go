package timeutil

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// InitTimeConfig 初始化时间配置
func InitTimeConfig() error {
	var config TimeConfig
	err := g.Cfg().MustGet(context.Background(), "time").Struct(&config)
	if err != nil {
		g.Log().Warningf(context.Background(), "Failed to load time config from file, using default config: %v", err)
		// 使用默认配置
		SetConfig(nil)
		return nil
	}

	// 验证配置
	if err := validateTimeConfig(&config); err != nil {
		g.Log().Errorf(context.Background(), "Invalid time config: %v", err)
		return err
	}

	SetConfig(&config)
	g.Log().Infof(context.Background(), "Time config initialized: defaultTimezone=%s, serverTimezone=%s",
		config.DefaultTimezone, config.ServerTimezone)

	return nil
}

// validateTimeConfig 验证时间配置
func validateTimeConfig(config *TimeConfig) error {
	// 验证时区配置
	if config.DefaultTimezone == "" {
		config.DefaultTimezone = "UTC"
	}
	if _, err := time.LoadLocation(config.DefaultTimezone); err != nil {
		return err
	}

	if config.ServerTimezone == "" {
		config.ServerTimezone = "Asia/Shanghai"
	}
	if _, err := time.LoadLocation(config.ServerTimezone); err != nil {
		return err
	}

	if config.UserTimezoneFallback == "" {
		config.UserTimezoneFallback = "UTC"
	}

	// 验证时间格式配置
	if config.DateFormat == "" {
		config.DateFormat = "2006-01-02"
	}
	if config.DatetimeFormat == "" {
		config.DatetimeFormat = "2006-01-02 15:04:05"
	}
	if config.APIDateTimeFormat == "" {
		config.APIDateTimeFormat = "2006-01-02T15:04:05Z07:00"
	}

	// 验证业务时间配置
	if config.Order.DefaultExpireMinutes <= 0 {
		config.Order.DefaultExpireMinutes = 30
	}
	if config.Order.AutoCancelHours <= 0 {
		config.Order.AutoCancelHours = 24
	}
	if config.Order.DeliveryEstimateDays <= 0 {
		config.Order.DeliveryEstimateDays = 3
	}

	if config.Payment.TimeoutMinutes <= 0 {
		config.Payment.TimeoutMinutes = 15
	}
	if config.Payment.RefundDays <= 0 {
		config.Payment.RefundDays = 30
	}

	if config.Coupon.MinValidDays <= 0 {
		config.Coupon.MinValidDays = 1
	}
	if config.Coupon.MaxValidDays <= 0 {
		config.Coupon.MaxValidDays = 365
	}

	return nil
}
