package timeutil

import (
	"context"
	"fmt"
	"time"
)

// OrderTimeCalculator 订单时间计算器
type OrderTimeCalculator struct {
	config *TimeConfig
	clock  Clock
}

func NewOrderTimeCalculator(config *TimeConfig, clock Clock) *OrderTimeCalculator {
	if config == nil {
		config = DefaultConfig
	}
	if clock == nil {
		clock = GlobalClock
	}
	return &OrderTimeCalculator{
		config: config,
		clock:  clock,
	}
}

// CalculateExpireTime 计算订单过期时间
func (c *OrderTimeCalculator) CalculateExpireTime(createdAt time.Time, expireMinutes int) time.Time {
	if expireMinutes <= 0 {
		expireMinutes = c.config.Order.DefaultExpireMinutes
	}
	return createdAt.Add(time.Duration(expireMinutes) * time.Minute)
}

// CalculateAutoCancelTime 计算自动取消时间
func (c *OrderTimeCalculator) CalculateAutoCancelTime(createdAt time.Time) time.Time {
	return createdAt.Add(time.Duration(c.config.Order.AutoCancelHours) * time.Hour)
}

// CalculateEstimateDeliveryTime 计算预计送达时间
func (c *OrderTimeCalculator) CalculateEstimateDeliveryTime(shippedAt time.Time) time.Time {
	return shippedAt.AddDate(0, 0, c.config.Order.DeliveryEstimateDays)
}

// IsOrderExpired 检查订单是否过期
func (c *OrderTimeCalculator) IsOrderExpired(createdAt time.Time, expireMinutes int) bool {
	expireTime := c.CalculateExpireTime(createdAt, expireMinutes)
	return c.clock.Now().After(expireTime)
}

// PaymentTimeCalculator 支付时间计算器
type PaymentTimeCalculator struct {
	config *TimeConfig
	clock  Clock
}

func NewPaymentTimeCalculator(config *TimeConfig, clock Clock) *PaymentTimeCalculator {
	if config == nil {
		config = DefaultConfig
	}
	if clock == nil {
		clock = GlobalClock
	}
	return &PaymentTimeCalculator{
		config: config,
		clock:  clock,
	}
}

// CalculateTimeoutTime 计算支付超时时间
func (c *PaymentTimeCalculator) CalculateTimeoutTime(createdAt time.Time) time.Time {
	return createdAt.Add(time.Duration(c.config.Payment.TimeoutMinutes) * time.Minute)
}

// CalculateRefundDeadline 计算退款截止时间
func (c *PaymentTimeCalculator) CalculateRefundDeadline(paymentTime time.Time) time.Time {
	return paymentTime.AddDate(0, 0, c.config.Payment.RefundDays)
}

// IsPaymentTimeout 检查支付是否超时
func (c *PaymentTimeCalculator) IsPaymentTimeout(createdAt time.Time) bool {
	timeoutTime := c.CalculateTimeoutTime(createdAt)
	return c.clock.Now().After(timeoutTime)
}

// IsRefundExpired 检查是否超过退款期限
func (c *PaymentTimeCalculator) IsRefundExpired(paymentTime time.Time) bool {
	deadline := c.CalculateRefundDeadline(paymentTime)
	return c.clock.Now().After(deadline)
}

// CouponTimeCalculator 优惠券时间计算器
type CouponTimeCalculator struct {
	config *TimeConfig
	clock  Clock
}

func NewCouponTimeCalculator(config *TimeConfig, clock Clock) *CouponTimeCalculator {
	if config == nil {
		config = DefaultConfig
	}
	if clock == nil {
		clock = GlobalClock
	}
	return &CouponTimeCalculator{
		config: config,
		clock:  clock,
	}
}

// ValidateCouponPeriod 验证优惠券有效期
func (c *CouponTimeCalculator) ValidateCouponPeriod(validFrom, validTo time.Time) error {
	now := c.clock.Now()

	// 检查有效期范围
	if !validFrom.IsZero() && !validTo.IsZero() {
		if err := ValidateTimeRange(validFrom, validTo); err != nil {
			return fmt.Errorf("invalid coupon period: %w", err)
		}
	}

	// 检查最小有效期
	minDuration := time.Duration(c.config.Coupon.MinValidDays) * 24 * time.Hour
	if !validFrom.IsZero() && !validTo.IsZero() {
		if validTo.Sub(validFrom) < minDuration {
			return fmt.Errorf("coupon validity period is too short, minimum %d days required", c.config.Coupon.MinValidDays)
		}
	}

	// 检查最大有效期
	maxDuration := time.Duration(c.config.Coupon.MaxValidDays) * 24 * time.Hour
	if !validFrom.IsZero() && !validTo.IsZero() {
		if validTo.Sub(validFrom) > maxDuration {
			return fmt.Errorf("coupon validity period is too long, maximum %d days allowed", c.config.Coupon.MaxValidDays)
		}
	}

	// 检查是否已开始
	if !validFrom.IsZero() && now.Before(validFrom) {
		return fmt.Errorf("coupon is not yet active")
	}

	// 检查是否已过期
	if !validTo.IsZero() && now.After(validTo) {
		return fmt.Errorf("coupon has expired")
	}

	return nil
}

// IsCouponActive 检查优惠券是否激活
func (c *CouponTimeCalculator) IsCouponActive(validFrom, validTo time.Time) bool {
	now := c.clock.Now()

	// 如果没有设置有效期，则认为是激活的
	if validFrom.IsZero() && validTo.IsZero() {
		return true
	}

	// 检查是否在有效期内
	isAfterStart := validFrom.IsZero() || (now.Equal(validFrom) || now.After(validFrom))
	isBeforeEnd := validTo.IsZero() || (now.Equal(validTo) || now.Before(validTo))

	return isAfterStart && isBeforeEnd
}

// TimeService 时间服务
type TimeService struct {
	orderCalculator   *OrderTimeCalculator
	paymentCalculator *PaymentTimeCalculator
	couponCalculator  *CouponTimeCalculator
}

func NewTimeService(config *TimeConfig, clock Clock) *TimeService {
	return &TimeService{
		orderCalculator:   NewOrderTimeCalculator(config, clock),
		paymentCalculator: NewPaymentTimeCalculator(config, clock),
		couponCalculator:  NewCouponTimeCalculator(config, clock),
	}
}

// OrderCalculator 获取订单时间计算器
func (s *TimeService) OrderCalculator() *OrderTimeCalculator {
	return s.orderCalculator
}

// PaymentCalculator 获取支付时间计算器
func (s *TimeService) PaymentCalculator() *PaymentTimeCalculator {
	return s.paymentCalculator
}

// CouponCalculator 获取优惠券时间计算器
func (s *TimeService) CouponCalculator() *CouponTimeCalculator {
	return s.couponCalculator
}

// BusinessTimeService 业务时间服务
type BusinessTimeService interface {
	// 订单相关
	CalculateOrderExpireTime(createdAt time.Time, expireMinutes int) time.Time
	CalculateOrderAutoCancelTime(createdAt time.Time) time.Time
	IsOrderExpired(createdAt time.Time, expireMinutes int) bool

	// 支付相关
	CalculatePaymentTimeoutTime(createdAt time.Time) time.Time
	IsPaymentTimeout(createdAt time.Time) bool

	// 优惠券相关
	ValidateCouponPeriod(validFrom, validTo time.Time) error
	IsCouponActive(validFrom, validTo time.Time) bool
}

// businessTimeService 实现
type businessTimeService struct {
	orderCalculator   *OrderTimeCalculator
	paymentCalculator *PaymentTimeCalculator
	couponCalculator  *CouponTimeCalculator
}

func NewBusinessTimeService(ctx context.Context) BusinessTimeService {
	clock := ClockFromContext(ctx)
	config := GetConfig()
	return &businessTimeService{
		orderCalculator:   NewOrderTimeCalculator(config, clock),
		paymentCalculator: NewPaymentTimeCalculator(config, clock),
		couponCalculator:  NewCouponTimeCalculator(config, clock),
	}
}

func (s *businessTimeService) CalculateOrderExpireTime(createdAt time.Time, expireMinutes int) time.Time {
	return s.orderCalculator.CalculateExpireTime(createdAt, expireMinutes)
}

func (s *businessTimeService) CalculateOrderAutoCancelTime(createdAt time.Time) time.Time {
	return s.orderCalculator.CalculateAutoCancelTime(createdAt)
}

func (s *businessTimeService) IsOrderExpired(createdAt time.Time, expireMinutes int) bool {
	return s.orderCalculator.IsOrderExpired(createdAt, expireMinutes)
}

func (s *businessTimeService) CalculatePaymentTimeoutTime(createdAt time.Time) time.Time {
	return s.paymentCalculator.CalculateTimeoutTime(createdAt)
}

func (s *businessTimeService) IsPaymentTimeout(createdAt time.Time) bool {
	return s.paymentCalculator.IsPaymentTimeout(createdAt)
}

func (s *businessTimeService) ValidateCouponPeriod(validFrom, validTo time.Time) error {
	return s.couponCalculator.ValidateCouponPeriod(validFrom, validTo)
}

func (s *businessTimeService) IsCouponActive(validFrom, validTo time.Time) bool {
	return s.couponCalculator.IsCouponActive(validFrom, validTo)
}
