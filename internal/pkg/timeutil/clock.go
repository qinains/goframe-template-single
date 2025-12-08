package timeutil

import (
	"context"
	"time"
)

// Clock 时间抽象接口，便于测试
type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
	Sleep(d time.Duration)
	Timer(d time.Duration) <-chan time.Time
	Ticker(d time.Duration) <-chan time.Time
}

// SystemClock 生产环境实现
type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now().UTC()
}

func (SystemClock) Since(t time.Time) time.Duration {
	return time.Since(t)
}

func (SystemClock) Sleep(d time.Duration) {
	time.Sleep(d)
}

func (SystemClock) Timer(d time.Duration) <-chan time.Time {
	return time.After(d)
}

func (SystemClock) Ticker(d time.Duration) <-chan time.Time {
	return time.Tick(d)
}

// MockClock 测试环境实现
type MockClock struct {
	currentTime time.Time
}

func NewMockClock(t time.Time) *MockClock {
	return &MockClock{currentTime: t}
}

func (mc *MockClock) Now() time.Time {
	return mc.currentTime
}

func (mc *MockClock) Since(t time.Time) time.Duration {
	return mc.currentTime.Sub(t)
}

func (mc *MockClock) Sleep(d time.Duration) {
	mc.currentTime = mc.currentTime.Add(d)
}

func (mc *MockClock) Timer(d time.Duration) <-chan time.Time {
	ch := make(chan time.Time, 1)
	go func() {
		mc.Sleep(d)
		ch <- mc.currentTime
	}()
	return ch
}

func (mc *MockClock) Ticker(d time.Duration) <-chan time.Time {
	ch := make(chan time.Time)
	go func() {
		for {
			mc.Sleep(d)
			ch <- mc.currentTime
		}
	}()
	return ch
}

func (mc *MockClock) SetTime(t time.Time) {
	mc.currentTime = t
}

func (mc *MockClock) AddTime(d time.Duration) {
	mc.currentTime = mc.currentTime.Add(d)
}

// 全局时钟实例
var (
	GlobalClock Clock = SystemClock{}
)

// SetClock 设置全局时钟
func SetClock(clock Clock) {
	GlobalClock = clock
}

// GetClock 获取全局时钟
func GetClock() Clock {
	return GlobalClock
}

// Now 获取当前时间
func Now() time.Time {
	return GlobalClock.Now()
}

// Since 计算时间差
func Since(t time.Time) time.Duration {
	return GlobalClock.Since(t)
}

// Sleep 等待指定时间
func Sleep(d time.Duration) {
	GlobalClock.Sleep(d)
}

// Timer 创建定时器
func Timer(d time.Duration) <-chan time.Time {
	return GlobalClock.Timer(d)
}

// Ticker 创建周期定时器
func Ticker(d time.Duration) <-chan time.Time {
	return GlobalClock.Ticker(d)
}

// ContextWithClock 在context中设置时钟
func ContextWithClock(ctx context.Context, clock Clock) context.Context {
	return context.WithValue(ctx, "clock", clock)
}

// ClockFromContext 从context中获取时钟
func ClockFromContext(ctx context.Context) Clock {
	if clock, ok := ctx.Value("clock").(Clock); ok {
		return clock
	}
	return GlobalClock
}
