package consts

// =====================================================
// 购物车和评论相关状态常量
// =====================================================

// 购物车状态常量
type CartStatus int8

const (
	CartStatusAll     CartStatus = 0  // 全部
	CartStatusActive  CartStatus = 10 // 激活
	CartStatusExpired CartStatus = 20 // 过期
	CartStatusDeleted CartStatus = 99 // 删除
)

// 评论状态常量
type ReviewStatus int8

const (
	ReviewStatusAll      ReviewStatus = 0  // 全部
	ReviewStatusPending  ReviewStatus = 10 // 待审核
	ReviewStatusApproved ReviewStatus = 20 // 已通过
	ReviewStatusRejected ReviewStatus = 30 // 已拒绝
	ReviewStatusHidden   ReviewStatus = 99 // 已隐藏
)

// 举报状态常量
type ReviewReportStatus int8

const (
	ReviewReportStatusAll     ReviewReportStatus = 0  // 全部
	ReviewReportStatusPending ReviewReportStatus = 10 // 待处理
	ReviewReportStatusHandled ReviewReportStatus = 20 // 已处理
	ReviewReportStatusIgnored ReviewReportStatus = 30 // 已忽略
)

// 库存预警状态常量
type InventoryAlertStatus int8

const (
	InventoryAlertStatusAll          InventoryAlertStatus = 0  // 全部
	InventoryAlertStatusActive       InventoryAlertStatus = 10 // 激活
	InventoryAlertStatusInactive     InventoryAlertStatus = 20 // 非激活
	InventoryAlertStatusTriggered    InventoryAlertStatus = 30 // 已触发
	InventoryAlertStatusAcknowledged InventoryAlertStatus = 40 // 已确认
	InventoryAlertStatusResolved     InventoryAlertStatus = 80 // 已解决(成功)
	InventoryAlertStatusIgnored      InventoryAlertStatus = 99 // 已忽略
)

// 库存预警类型常量
type InventoryAlertType string

const (
	InventoryAlertTypeLowStock   InventoryAlertType = "lowStock"   // 低库存
	InventoryAlertTypeOutOfStock InventoryAlertType = "outOfStock" // 缺货
	InventoryAlertTypeOverStock  InventoryAlertType = "overStock"  // 过量库存
	InventoryAlertTypeExpiry     InventoryAlertType = "expiry"     // 临期预警
)

// 库存预警级别常量
type InventoryAlertLevel string

const (
	InventoryAlertLevelInfo     InventoryAlertLevel = "info"     // 信息
	InventoryAlertLevelWarning  InventoryAlertLevel = "warning"  // 警告
	InventoryAlertLevelCritical InventoryAlertLevel = "critical" // 严重
)

// 发票类型常量
type InvoiceType string

const (
	InvoiceTypeNone     InvoiceType = "none"     // 不开发票
	InvoiceTypePersonal InvoiceType = "personal" // 个人发票
	InvoiceTypeCompany  InvoiceType = "company"  // 企业发票
)
