package model

import "time"

// =====================================================
// 缓存相关模型定义
// =====================================================

// CacheMode 缓存模式
type CacheMode string

const (
	CacheModeRedis    CacheMode = "redis"
	CacheModeMemory   CacheMode = "memory"
	CacheModeMixed    CacheMode = "mixed"
	CacheModeDisabled CacheMode = "disabled"
)

// CacheConfig 缓存配置
type CacheConfig struct {
	Mode            CacheMode     `json:"mode"`    // 缓存模式
	Enabled         bool          `json:"enabled"` // 是否启用
	RedisConfig     *RedisConfig  `json:"redisConfig,omitempty"`
	MemoryConfig    *MemoryConfig `json:"memoryConfig,omitempty"`
	DefaultTTL      time.Duration `json:"defaultTtl"`      // 默认TTL
	MaxSize         int           `json:"maxSize"`         // 最大缓存条目
	CleanupInterval time.Duration `json:"cleanupInterval"` // 清理间隔
	EnabledTypes    []string      `json:"enabledTypes"`    // 启用的缓存类型
	DisabledTypes   []string      `json:"disabledTypes"`   // 禁用的缓存类型
}

// RedisConfig Redis配置
type RedisConfig struct {
	Address     string        `json:"address"`
	Password    string        `json:"password"`
	DB          int           `json:"db"`
	MaxOpen     int           `json:"maxOpen"`
	MaxIdle     int           `json:"maxIdle"`
	IdleTimeout time.Duration `json:"idleTimeout"`
	MaxLifetime time.Duration `json:"maxLifetime"`
	Enabled     bool          `json:"enabled"`
}

// MemoryConfig 内存缓存配置
type MemoryConfig struct {
	MaxSize         int           `json:"maxSize"`
	TTL             time.Duration `json:"ttl"`
	CleanupInterval time.Duration `json:"cleanupInterval"`
	Enabled         bool          `json:"enabled"`
}

// CacheStats 缓存统计信息
type CacheStats struct {
	Mode        CacheMode     `json:"mode"`
	Enabled     bool          `json:"enabled"`
	TotalItems  int64         `json:"totalItems"`
	HitCount    int64         `json:"hitCount"`
	MissCount   int64         `json:"missCount"`
	HitRate     float64       `json:"hitRate"`
	MemoryUsage int64         `json:"memoryUsage"`
	Uptime      time.Duration `json:"uptime"`
	LastAccess  *time.Time    `json:"lastAccess"`
}

// CacheHealth 缓存健康状态
type CacheHealth struct {
	Status    string        `json:"status"` // healthy, unhealthy, degraded
	Message   string        `json:"message"`
	Mode      CacheMode     `json:"mode"`
	Connected bool          `json:"connected"`
	Latency   time.Duration `json:"latency"`
	LastError string        `json:"lastError,omitempty"`
	CheckAt   *time.Time    `json:"checkAt"`
}

// CacheItem 内存缓存项
type CacheItem struct {
	Value       interface{} `json:"value"`
	ExpiresAt   *time.Time  `json:"expiresAt"`
	AccessAt    *time.Time  `json:"accessAt"`
	AccessCount int64       `json:"accessCount"`
}

// CacheDistributionInfo 优惠券发放信息
type CacheDistributionInfo struct {
	Strategy     string                 `json:"strategy"`     // 发放策略
	TargetType   string                 `json:"targetType"`   // 目标类型
	TargetUsers  []uint64               `json:"targetUsers"`  // 目标用户
	TargetGroups []string               `json:"targetGroups"` // 目标用户组
	Quantity     int                    `json:"quantity"`     // 发放数量
	Conditions   map[string]interface{} `json:"conditions"`   // 发放条件
	Schedule     *CacheSchedule         `json:"schedule"`     // 定时发放计划
}

// CacheSchedule 优惠券发放计划
type CacheSchedule struct {
	Type         string     `json:"type"`         // 发放类型:immediate=立即,scheduled=定时
	ScheduleTime string     `json:"scheduleTime"` // 定时时间(cron表达式)
	Frequency    string     `json:"frequency"`    // 发放频率
	EndAt        *time.Time `json:"endAt"`        // 结束时间
	Duration     string     `json:"duration"`     // 持续时间
}

// CacheUsageRule 优惠券使用规则（扩展版本，包含更多缓存特定的字段）
type CacheUsageRule struct {
	MinOrderAmount        float64  `json:"minOrderAmount"`        // 最低订单金额
	MaxDiscountAmount     float64  `json:"maxDiscountAmount"`     // 最大折扣金额
	ApplicableProducts    []uint64 `json:"applicableProducts"`    // 适用商品ID
	ApplicableCategories  []uint64 `json:"applicableCategories"`  // 适用分类ID
	ExcludeProducts       []uint64 `json:"excludeProducts"`       // 排除商品ID
	RequiredProductCount  int      `json:"requiredProductCount"`  // 必需商品数量
	TimeRestrictions      []string `json:"timeRestrictions"`      // 时间限制
	UserLevelRestrictions []string `json:"userLevelRestrictions"` // 用户等级限制
	ChannelRestrictions   []string `json:"channelRestrictions"`   // 渠道限制
}

// CacheUsageValidation 优惠券使用验证结果
type CacheUsageValidation struct {
	IsValid         bool                   `json:"isValid"`         // 是否有效
	CanUse          bool                   `json:"canUse"`          // 是否可以使用
	Reasons         []string               `json:"reasons"`         // 验证失败原因
	DiscountAmount  float64                `json:"discountAmount"`  // 实际折扣金额
	ApplicableItems []CouponApplicableItem `json:"applicableItems"` // 适用商品项
}
