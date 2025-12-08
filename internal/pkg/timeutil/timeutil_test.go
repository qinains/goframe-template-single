package timeutil

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockClock(t *testing.T) {
	baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := NewMockClock(baseTime)

	assert.Equal(t, baseTime, mockClock.Now())
	assert.Equal(t, time.Duration(0), mockClock.Since(baseTime))

	// 测试AddTime
	mockClock.AddTime(time.Hour)
	assert.Equal(t, baseTime.Add(time.Hour), mockClock.Now())
	assert.Equal(t, time.Hour, mockClock.Since(baseTime))

	// 测试SetTime
	newTime := baseTime.AddDate(0, 0, 1)
	mockClock.SetTime(newTime)
	assert.Equal(t, newTime, mockClock.Now())

	// 测试Timer
	mockClock.SetTime(baseTime)
	timer := mockClock.Timer(time.Hour)
	select {
	case <-timer:
		assert.Equal(t, baseTime.Add(time.Hour), mockClock.Now())
	case <-time.After(time.Second):
		t.Fatal("Timer should have fired")
	}
}

func TestTimeParsing(t *testing.T) {
	testCases := []struct {
		name      string
		timeStr   string
		expectErr bool
		expected  time.Time
	}{
		{
			name:      "RFC3339",
			timeStr:   "2023-01-01T12:00:00Z",
			expectErr: false,
			expected:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		},
		{
			name:      "API datetime format",
			timeStr:   "2023-01-01T15:04:05+08:00",
			expectErr: false,
			expected:  time.Date(2023, 1, 1, 7, 4, 5, 0, time.UTC),
		},
		{
			name:      "Standard datetime format",
			timeStr:   "2023-01-01 15:04:05",
			expectErr: false,
			expected:  time.Date(2023, 1, 1, 15, 4, 5, 0, time.UTC),
		},
		{
			name:      "Date only format",
			timeStr:   "2023-01-01",
			expectErr: false,
			expected:  time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "Empty string",
			timeStr:   "",
			expectErr: true,
		},
		{
			name:      "Invalid format",
			timeStr:   "invalid-time",
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseTime(tc.timeStr)
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.expected, result)
			}
		})
	}
}

func TestTimeValidation(t *testing.T) {
	t.Run("Valid time range", func(t *testing.T) {
		start := time.Now()
		end := start.Add(time.Hour)
		err := ValidateTimeRange(start, end)
		assert.NoError(t, err)
	})

	t.Run("Start after end", func(t *testing.T) {
		start := time.Now()
		end := start.Add(-time.Hour)
		err := ValidateTimeRange(start, end)
		assert.Error(t, err)
	})

	t.Run("Zero start time", func(t *testing.T) {
		start := time.Time{}
		end := time.Now()
		err := ValidateTimeRange(start, end)
		assert.Error(t, err)
	})

	t.Run("Zero end time", func(t *testing.T) {
		start := time.Now()
		end := time.Time{}
		err := ValidateTimeRange(start, end)
		assert.Error(t, err)
	})
}

func TestTimeTruncation(t *testing.T) {
	baseTime := time.Date(2023, 1, 1, 15, 30, 45, 123456789, time.UTC)

	t.Run("Truncate to day", func(t *testing.T) {
		result := TruncateToDay(baseTime)
		expected := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
		assert.Equal(t, expected, result)
	})

	t.Run("Truncate to hour", func(t *testing.T) {
		result := TruncateToHour(baseTime)
		expected := time.Date(2023, 1, 1, 15, 0, 0, 0, time.UTC)
		assert.Equal(t, expected, result)
	})

	t.Run("Truncate to minute", func(t *testing.T) {
		result := TruncateToMinute(baseTime)
		expected := time.Date(2023, 1, 1, 15, 30, 0, 0, time.UTC)
		assert.Equal(t, expected, result)
	})
}

func TestTimeHelpers(t *testing.T) {
	baseTime := time.Date(2023, 1, 15, 15, 30, 0, 0, time.UTC)

	t.Run("Get start of day", func(t *testing.T) {
		result := GetStartOfDay(baseTime)
		expected := time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC)
		assert.Equal(t, expected, result)
	})

	t.Run("Get end of day", func(t *testing.T) {
		result := GetEndOfDay(baseTime)
		expected := time.Date(2023, 1, 15, 23, 59, 59, 999999999, time.UTC)
		assert.Equal(t, expected, result)
	})

	t.Run("Get start of week", func(t *testing.T) {
		// 2023-01-15 is Sunday
		result := GetStartOfWeek(baseTime)
		expected := time.Date(2023, 1, 9, 0, 0, 0, 0, time.UTC) // Monday
		assert.Equal(t, expected, result)
	})

	t.Run("Get start of month", func(t *testing.T) {
		result := GetStartOfMonth(baseTime)
		expected := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
		assert.Equal(t, expected, result)
	})

	t.Run("Get start of year", func(t *testing.T) {
		result := GetStartOfYear(baseTime)
		expected := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
		assert.Equal(t, expected, result)
	})
}

func TestOrderTimeCalculator(t *testing.T) {
	baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := NewMockClock(baseTime)
	config := &TimeConfig{
		Order: OrderTimeConfig{
			DefaultExpireMinutes: 30,
			AutoCancelHours:      24,
			DeliveryEstimateDays: 3,
		},
	}

	calculator := NewOrderTimeCalculator(config, mockClock)

	t.Run("Calculate expire time", func(t *testing.T) {
		result := calculator.CalculateExpireTime(baseTime, 60)
		expected := baseTime.Add(60 * time.Minute)
		assert.Equal(t, expected, result)
	})

	t.Run("Calculate expire time with default", func(t *testing.T) {
		result := calculator.CalculateExpireTime(baseTime, 0)
		expected := baseTime.Add(30 * time.Minute)
		assert.Equal(t, expected, result)
	})

	t.Run("Calculate auto cancel time", func(t *testing.T) {
		result := calculator.CalculateAutoCancelTime(baseTime)
		expected := baseTime.Add(24 * time.Hour)
		assert.Equal(t, expected, result)
	})

	t.Run("Calculate estimate delivery time", func(t *testing.T) {
		result := calculator.CalculateEstimateDeliveryTime(baseTime)
		expected := baseTime.AddDate(0, 0, 3)
		assert.Equal(t, expected, result)
	})

	t.Run("Is order expired", func(t *testing.T) {
		// 未过期
		assert.False(t, calculator.IsOrderExpired(baseTime, 60))

		// 模拟时间前进
		mockClock.AddTime(61 * time.Minute)
		assert.True(t, calculator.IsOrderExpired(baseTime, 60))
	})
}

func TestPaymentTimeCalculator(t *testing.T) {
	baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := NewMockClock(baseTime)
	config := &TimeConfig{
		Payment: PaymentTimeConfig{
			TimeoutMinutes: 15,
			RefundDays:     30,
		},
	}

	calculator := NewPaymentTimeCalculator(config, mockClock)

	t.Run("Calculate timeout time", func(t *testing.T) {
		result := calculator.CalculateTimeoutTime(baseTime)
		expected := baseTime.Add(15 * time.Minute)
		assert.Equal(t, expected, result)
	})

	t.Run("Calculate refund deadline", func(t *testing.T) {
		result := calculator.CalculateRefundDeadline(baseTime)
		expected := baseTime.AddDate(0, 0, 30)
		assert.Equal(t, expected, result)
	})

	t.Run("Is payment timeout", func(t *testing.T) {
		// 未超时
		assert.False(t, calculator.IsPaymentTimeout(baseTime))

		// 模拟时间前进
		mockClock.AddTime(16 * time.Minute)
		assert.True(t, calculator.IsPaymentTimeout(baseTime))
	})

	t.Run("Is refund expired", func(t *testing.T) {
		paymentTime := baseTime.AddDate(0, 0, -31) // 31天前
		assert.True(t, calculator.IsRefundExpired(paymentTime))

		paymentTime = baseTime.AddDate(0, 0, -29) // 29天前
		assert.False(t, calculator.IsRefundExpired(paymentTime))
	})
}

func TestCouponTimeCalculator(t *testing.T) {
	baseTime := time.Date(2023, 6, 1, 12, 0, 0, 0, time.UTC)
	mockClock := NewMockClock(baseTime)
	config := &TimeConfig{
		Coupon: CouponTimeConfig{
			MinValidDays: 1,
			MaxValidDays: 365,
		},
	}

	calculator := NewCouponTimeCalculator(config, mockClock)

	t.Run("Valid coupon period", func(t *testing.T) {
		validFrom := baseTime.Add(-time.Hour)
		validTo := baseTime.Add(24 * time.Hour)
		err := calculator.ValidateCouponPeriod(validFrom, validTo)
		assert.NoError(t, err)
		assert.True(t, calculator.IsCouponActive(validFrom, validTo))
	})

	t.Run("Coupon not yet active", func(t *testing.T) {
		validFrom := baseTime.Add(time.Hour)
		validTo := baseTime.Add(24 * time.Hour)
		err := calculator.ValidateCouponPeriod(validFrom, validTo)
		assert.Error(t, err)
		assert.False(t, calculator.IsCouponActive(validFrom, validTo))
	})

	t.Run("Coupon expired", func(t *testing.T) {
		validFrom := baseTime.Add(-24 * time.Hour)
		validTo := baseTime.Add(-time.Hour)
		err := calculator.ValidateCouponPeriod(validFrom, validTo)
		assert.Error(t, err)
		assert.False(t, calculator.IsCouponActive(validFrom, validTo))
	})

	t.Run("Period too short", func(t *testing.T) {
		validFrom := baseTime.Add(-30 * time.Minute)
		validTo := baseTime.Add(30 * time.Minute)
		err := calculator.ValidateCouponPeriod(validFrom, validTo)
		assert.Error(t, err)
	})

	t.Run("Period too long", func(t *testing.T) {
		validFrom := baseTime
		validTo := baseTime.AddDate(0, 0, 366) // 超过365天
		err := calculator.ValidateCouponPeriod(validFrom, validTo)
		assert.Error(t, err)
	})
}

func TestContextClock(t *testing.T) {
	baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := NewMockClock(baseTime)

	ctx := context.Background()
	ctx = ContextWithClock(ctx, mockClock)

	clockFromCtx := ClockFromContext(ctx)
	assert.Equal(t, mockClock, clockFromCtx)
	assert.Equal(t, baseTime, clockFromCtx.Now())
}

func TestBusinessTimeService(t *testing.T) {
	baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := NewMockClock(baseTime)
	_ = &TimeConfig{ //config
		Order: OrderTimeConfig{
			DefaultExpireMinutes: 30,
		},
		Payment: PaymentTimeConfig{
			TimeoutMinutes: 15,
		},
	}

	ctx := context.Background()
	ctx = ContextWithClock(ctx, mockClock)

	service := NewBusinessTimeService(ctx)

	t.Run("Order operations", func(t *testing.T) {
		expireTime := service.CalculateOrderExpireTime(baseTime, 0)
		assert.Equal(t, baseTime.Add(30*time.Minute), expireTime)

		assert.False(t, service.IsOrderExpired(baseTime, 0))

		mockClock.AddTime(31 * time.Minute)
		assert.True(t, service.IsOrderExpired(baseTime, 0))
	})

	t.Run("Payment operations", func(t *testing.T) {
		baseTime2 := time.Date(2023, 1, 2, 12, 0, 0, 0, time.UTC)
		mockClock.SetTime(baseTime2)

		timeoutTime := service.CalculatePaymentTimeoutTime(baseTime2)
		assert.Equal(t, baseTime2.Add(15*time.Minute), timeoutTime)

		assert.False(t, service.IsPaymentTimeout(baseTime2))

		mockClock.AddTime(16 * time.Minute)
		assert.True(t, service.IsPaymentTimeout(baseTime2))
	})
}

func BenchmarkTimeOperations(b *testing.B) {
	baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

	b.Run("ParseTime", func(b *testing.B) {
		timeStr := "2023-01-01T15:04:05+08:00"
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = ParseTime(timeStr)
		}
	})

	b.Run("FormatTime", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = FormatTime(baseTime, "2006-01-02 15:04:05")
		}
	})

	b.Run("TruncateToDay", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = TruncateToDay(baseTime)
		}
	})

	b.Run("IsExpired", func(b *testing.B) {
		pastTime := baseTime.Add(-time.Hour)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = IsExpired(pastTime)
		}
	})
}
