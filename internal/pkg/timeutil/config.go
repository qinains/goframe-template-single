package timeutil

import (
	"time"
)

// TimeConfig 时间配置结构体
type TimeConfig struct {
	// 时区配置
	DefaultTimezone      string `yaml:"defaultTimezone"`
	ServerTimezone       string `yaml:"serverTimezone"`
	UserTimezoneFallback string `yaml:"userTimezoneFallback"`

	// 时间格式配置
	DateFormat        string `yaml:"dateFormat"`
	DatetimeFormat    string `yaml:"datetimeFormat"`
	APIDateTimeFormat string `yaml:"apiDatetimeFormat"`

	// 业务时间配置
	Order   OrderTimeConfig   `yaml:"order"`
	Payment PaymentTimeConfig `yaml:"payment"`
	Coupon  CouponTimeConfig  `yaml:"coupon"`
}

// OrderTimeConfig 订单时间配置
type OrderTimeConfig struct {
	DefaultExpireMinutes int `yaml:"defaultExpireMinutes"`
	AutoCancelHours      int `yaml:"autoCancelHours"`
	DeliveryEstimateDays int `yaml:"deliveryEstimateDays"`
}

// PaymentTimeConfig 支付时间配置
type PaymentTimeConfig struct {
	TimeoutMinutes int `yaml:"timeoutMinutes"`
	RefundDays     int `yaml:"refundDays"`
}

// CouponTimeConfig 优惠券时间配置
type CouponTimeConfig struct {
	MinValidDays int `yaml:"minValidDays"`
	MaxValidDays int `yaml:"maxValidDays"`
}

// 全局时间配置实例
var (
	DefaultConfig = &TimeConfig{
		DefaultTimezone:      "UTC",
		ServerTimezone:       "Asia/Shanghai",
		UserTimezoneFallback: "UTC",
		DateFormat:           "2006-01-02",
		DatetimeFormat:       "2006-01-02 15:04:05",
		APIDateTimeFormat:    "2006-01-02T15:04:05Z07:00",
		Order: OrderTimeConfig{
			DefaultExpireMinutes: 30,
			AutoCancelHours:      24,
			DeliveryEstimateDays: 3,
		},
		Payment: PaymentTimeConfig{
			TimeoutMinutes: 15,
			RefundDays:     30,
		},
		Coupon: CouponTimeConfig{
			MinValidDays: 1,
			MaxValidDays: 365,
		},
	}

	// 全局时区实例
	DefaultLocation = time.UTC
	ServerLocation  = mustLoadLocation("Asia/Shanghai")
)

// mustLoadLocation 安全加载时区
func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// SetConfig 设置时间配置
func SetConfig(config *TimeConfig) {
	if config != nil {
		DefaultConfig = config
		if config.ServerTimezone != "" {
			ServerLocation = mustLoadLocation(config.ServerTimezone)
		}
		if config.DefaultTimezone != "" {
			DefaultLocation = mustLoadLocation(config.DefaultTimezone)
		}
	}
}

// GetConfig 获取时间配置
func GetConfig() *TimeConfig {
	return DefaultConfig
}
