package consts

// =====================================================
// 业务通用常量
// =====================================================

// Partner 相关常量
const (
	// DefaultPartnerId 默认合作伙伴ID（自己）
	DefaultPartnerId = 1
)

// 角色代码常量
const (
	RoleCodeSuperAdmin = "superAdmin" // 超级管理员角色
	RoleCodeAdmin      = "admin"      // 管理员角色
	RoleCodeUser       = "user"       // 默认用户角色
)

// 订单类型常量
type OrderType string

const (
	OrderTypeNormal       OrderType = "normal"       // 普通订单
	OrderTypePrescription OrderType = "prescription" // 预售订单
	OrderTypeCustom       OrderType = "custom"       // 定制订单
)

// 风险等级常量
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"    // 低风险
	RiskLevelMedium RiskLevel = "medium" // 中风险
	RiskLevelHigh   RiskLevel = "high"   // 高风险
)

// 短信服务提供商常量
type SmsProvider string

const (
	SmsProviderAliyun     SmsProvider = "aliyun"
	SmsProviderAliyunIntl SmsProvider = "aliyunIntl"
	SmsProviderTencent    SmsProvider = "tencent"
	SmsProviderTwilio     SmsProvider = "twilio"
)
