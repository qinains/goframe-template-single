package consts

// =====================================================
// 库存预警系统相关常量
// =====================================================

// 预警类型常量
type AlertType string

const (
	AlertTypeLowStock     AlertType = "lowStock"     // 低库存预警
	AlertTypeOutOfStock   AlertType = "outOfStock"   // 缺货预警
	AlertTypeOverStock    AlertType = "overStock"    // 积压预警
	AlertTypeExpiryStock  AlertType = "expiryStock"  // 临期预警
	AlertTypeAbnormal     AlertType = "abnormal"     // 异常预警
	AlertTypeSafetyStock  AlertType = "safetyStock"  // 安全库存预警
	AlertTypeSalesDecline AlertType = "salesDecline" // 销量下降预警
)

// 预警级别常量
type AlertLevel string

const (
	AlertLevelInfo     AlertLevel = "info"     // 信息
	AlertLevelWarning  AlertLevel = "warning"  // 警告
	AlertLevelError    AlertLevel = "error"    // 错误
	AlertLevelCritical AlertLevel = "critical" // 严重
)

// 预警状态常量
type AlertStatus int8

const (
	AlertStatusAll        AlertStatus = 0  // 全部
	AlertStatusPending    AlertStatus = 10 // 待处理
	AlertStatusProcessing AlertStatus = 20 // 处理中
	AlertStatusIgnored    AlertStatus = 30 // 已忽略
	AlertStatusExpired    AlertStatus = 40 // 已过期
	AlertStatusResolved   AlertStatus = 80 // 已解决
)

// 补货策略常量
type ReplenishmentStrategy string

const (
	ReplenishmentStrategyManual     ReplenishmentStrategy = "manual"     // 手动补货
	ReplenishmentStrategyAuto       ReplenishmentStrategy = "auto"       // 自动补货
	ReplenishmentStrategyScheduled  ReplenishmentStrategy = "scheduled"  // 定时补货
	ReplenishmentStrategyPredictive ReplenishmentStrategy = "predictive" // 预测补货
	ReplenishmentStrategyVendor     ReplenishmentStrategy = "vendor"     // 供应商补货
)

// 补货状态常量
type ReplenishmentStatus int8

const (
	ReplenishmentStatusAll       ReplenishmentStatus = 0  // 全部
	ReplenishmentStatusPending   ReplenishmentStatus = 10 // 待补货
	ReplenishmentStatusOrdered   ReplenishmentStatus = 20 // 已下单
	ReplenishmentStatusShipping  ReplenishmentStatus = 30 // 运输中
	ReplenishmentStatusDelivered ReplenishmentStatus = 40 // 已送达
	ReplenishmentStatusReceived  ReplenishmentStatus = 50 // 已收货
	ReplenishmentStatusCancelled ReplenishmentStatus = 60 // 已取消
	ReplenishmentStatusCompleted ReplenishmentStatus = 70 // 已完成
)

// 库存详细类型常量
type InventoryStockType string

const (
	InventoryStockTypeAvailable  InventoryStockType = "available"  // 可用库存
	InventoryStockTypeReserved   InventoryStockType = "reserved"   // 预留库存
	InventoryStockTypeOnOrder    InventoryStockType = "onOrder"    // 在途库存
	InventoryStockTypeDefective  InventoryStockType = "defective"  // 次品库存
	InventoryStockTypeTransit    InventoryStockType = "transit"    // 调拨中库存
	InventoryStockTypeQuarantine InventoryStockType = "quarantine" // 检疫库存
)

// 库存状态常量
type StockStatus int8

const (
	StockStatusAll      StockStatus = 0  // 全部
	StockStatusNormal   StockStatus = 10 // 正常
	StockStatusLow      StockStatus = 20 // 低库存
	StockStatusCritical StockStatus = 30 // 极低库存
	StockStatusOutOf    StockStatus = 40 // 缺货
	StockStatusOver     StockStatus = 50 // 积压
	StockStatusAbnormal StockStatus = 60 // 异常
)

// 预警触发条件常量
type AlertTriggerType string

const (
	AlertTriggerTypeStockLevel AlertTriggerType = "stockLevel" // 库存水平
	AlertTriggerTypeSalesRate  AlertTriggerType = "salesRate"  // 销售速率
	AlertTriggerTypeTurnover   AlertTriggerType = "turnover"   // 周转率
	AlertTriggerTypeExpiration AlertTriggerType = "expiration" // 临期时间
	AlertTriggerTypeAbnormal   AlertTriggerType = "abnormal"   // 异常波动
	AlertTriggerTypeManual     AlertTriggerType = "manual"     // 手动触发
	AlertTriggerTypeScheduled  AlertTriggerType = "scheduled"  // 定时触发
)

// 预警通知方式常量
type AlertNotificationMethod string

const (
	AlertNotificationMethodEmail    AlertNotificationMethod = "email"    // 邮件通知
	AlertNotificationMethodSMS      AlertNotificationMethod = "sms"      // 短信通知
	AlertNotificationMethodWechat   AlertNotificationMethod = "wechat"   // 微信通知
	AlertNotificationMethodApp      AlertNotificationMethod = "app"      // APP通知
	AlertNotificationMethodWebhook  AlertNotificationMethod = "webhook"  // Webhook通知
	AlertNotificationMethodPhone    AlertNotificationMethod = "phone"    // 电话通知
	AlertNotificationMethodDingTalk AlertNotificationMethod = "dingtalk" // 钉钉通知
)

// 库存变动类型常量
type StockChangeType string

const (
	StockChangeTypeInbound  StockChangeType = "inbound"  // 入库
	StockChangeTypeOutbound StockChangeType = "outbound" // 出库
	StockChangeTypeAdjust   StockChangeType = "adjust"   // 调整
	StockChangeTypeTransfer StockChangeType = "transfer" // 调拨
	StockChangeTypeReturn   StockChangeType = "return"   // 退货
	StockChangeTypeDamage   StockChangeType = "damage"   // 报损
	StockChangeTypeLost     StockChangeType = "lost"     // 盘亏
	StockChangeTypeFound    StockChangeType = "found"    // 盘盈
	StockChangeTypeReserve  StockChangeType = "reserve"  // 预留
	StockChangeTypeRelease  StockChangeType = "release"  // 解除预留
)

// 盘点状态常量
type InventoryCheckStatus int8

const (
	InventoryCheckStatusAll       InventoryCheckStatus = 0  // 全部
	InventoryCheckStatusPending   InventoryCheckStatus = 10 // 待盘点
	InventoryCheckStatusOngoing   InventoryCheckStatus = 20 // 盘点中
	InventoryCheckStatusCompleted InventoryCheckStatus = 30 // 已完成
	InventoryCheckStatusApproved  InventoryCheckStatus = 40 // 已审核
	InventoryCheckStatusRejected  InventoryCheckStatus = 50 // 已驳回
)

// 预警规则操作符常量
type AlertRuleOperator string

const (
	AlertRuleOperatorEqual        AlertRuleOperator = "equal"        // 等于
	AlertRuleOperatorNotEqual     AlertRuleOperator = "notEqual"     // 不等于
	AlertRuleOperatorLessThan     AlertRuleOperator = "lessThan"     // 小于
	AlertRuleOperatorLessEqual    AlertRuleOperator = "lessEqual"    // 小于等于
	AlertRuleOperatorGreaterThan  AlertRuleOperator = "greaterThan"  // 大于
	AlertRuleOperatorGreaterEqual AlertRuleOperator = "greaterEqual" // 大于等于
	AlertRuleOperatorBetween      AlertRuleOperator = "between"      // 在...之间
	AlertRuleOperatorNotBetween   AlertRuleOperator = "notBetween"   // 不在...之间
	AlertRuleOperatorIn           AlertRuleOperator = "in"           // 在列表中
	AlertRuleOperatorNotIn        AlertRuleOperator = "notIn"        // 不在列表中
	AlertRuleOperatorContains     AlertRuleOperator = "contains"     // 包含
	AlertRuleOperatorNotContains  AlertRuleOperator = "notContains"  // 不包含
)

// 库存分析周期常量
type InventoryAnalysisPeriod string

const (
	InventoryAnalysisPeriodDaily     InventoryAnalysisPeriod = "daily"     // 每日
	InventoryAnalysisPeriodWeekly    InventoryAnalysisPeriod = "weekly"    // 每周
	InventoryAnalysisPeriodMonthly   InventoryAnalysisPeriod = "monthly"   // 每月
	InventoryAnalysisPeriodQuarterly InventoryAnalysisPeriod = "quarterly" // 每季度
	InventoryAnalysisPeriodYearly    InventoryAnalysisPeriod = "yearly"    // 每年
)

// 安全库存计算方法常量
type SafetyStockMethod string

const (
	SafetyStockMethodFixed        SafetyStockMethod = "fixed"        // 固定值
	SafetyStockMethodPercentage   SafetyStockMethod = "percentage"   // 百分比
	SafetyStockMethodStatistical  SafetyStockMethod = "statistical"  // 统计方法
	SafetyStockMethodMinMax       SafetyStockMethod = "minMax"       // 最小最大法
	SafetyStockMethodServiceLevel SafetyStockMethod = "serviceLevel" // 服务水平法
	SafetyStockMethodDemand       SafetyStockMethod = "demand"       // 需求预测法
)

// 库存优化目标常量
type InventoryOptimizationGoal string

const (
	InventoryOptimizationGoalMinimizeCost    InventoryOptimizationGoal = "minimizeCost"    // 最小化成本
	InventoryOptimizationGoalMaximizeService InventoryOptimizationGoal = "maximizeService" // 最大化服务
	InventoryOptimizationGoalBalance         InventoryOptimizationGoal = "balance"         // 平衡成本与服务
	InventoryOptimizationGoalReduceWaste     InventoryOptimizationGoal = "reduceWaste"     // 减少浪费
	InventoryOptimizationGoalImproveTurnover InventoryOptimizationGoal = "improveTurnover" // 提高周转率
)

// 批次管理策略常量
type BatchStrategy string

const (
	BatchStrategyFIFO   BatchStrategy = "fifo"   // 先进先出
	BatchStrategyLIFO   BatchStrategy = "lifo"   // 后进先出
	BatchStrategyFEFO   BatchStrategy = "fefe"   // 先到期先出
	BatchStrategyLEFO   BatchStrategy = "lefo"   // 后到期先出
	BatchStrategyRandom BatchStrategy = "random" // 随机
)

// 库存预警通知模板常量
type AlertNotificationTemplate string

const (
	AlertTemplateLowStock    AlertNotificationTemplate = "lowStock"    // 低库存预警模板
	AlertTemplateOutOfStock  AlertNotificationTemplate = "outOfStock"  // 缺货预警模板
	AlertTemplateExpiryStock AlertNotificationTemplate = "expiryStock" // 临期预警模板
	AlertTemplateOverStock   AlertNotificationTemplate = "overStock"   // 积压预警模板
	AlertTemplateAbnormal    AlertNotificationTemplate = "abnormal"    // 异常预警模板
)

// 库存调整原因常量
type AdjustmentReason string

const (
	AdjustmentReasonPurchase     AdjustmentReason = "purchase"     // 采购
	AdjustmentReasonSale         AdjustmentReason = "sale"         // 销售
	AdjustmentReasonReturn       AdjustmentReason = "return"       // 退货
	AdjustmentReasonDamage       AdjustmentReason = "damage"       // 损坏
	AdjustmentReasonLoss         AdjustmentReason = "loss"         // 盘亏
	AdjustmentReasonFound        AdjustmentReason = "found"        // 盘盈
	AdjustmentReasonTransferIn   AdjustmentReason = "transferIn"   // 调入
	AdjustmentReasonTransferOut  AdjustmentReason = "transferOut"  // 调出
	AdjustmentReasonSystemError  AdjustmentReason = "systemError"  // 系统错误
	AdjustmentReasonManualAdjust AdjustmentReason = "manualAdjust" // 手动调整
)

// 库存分析指标常量
type InventoryMetric string

const (
	InventoryMetricTurnoverRate InventoryMetric = "turnoverRate" // 周转率
	InventoryMetricStockDays    InventoryMetric = "stockDays"    // 库存天数
	InventoryMetricServiceLevel InventoryMetric = "serviceLevel" // 服务水平
	InventoryMetricFillRate     InventoryMetric = "fillRate"     // 满足率
	InventoryMetricStockoutRate InventoryMetric = "stockoutRate" // 缺货率
	InventoryMetricDeadStock    InventoryMetric = "deadStock"    // 呆滞库存
	InventoryMetricSlowMoving   InventoryMetric = "slowMoving"   // 慢动库存
	InventoryMetricABCAnalysis  InventoryMetric = "abcAnalysis"  // ABC分析
	InventoryMetricXYZAnalysis  InventoryMetric = "xyzAnalysis"  // XYZ分析
	InventoryMetricFsnAnalysis  InventoryMetric = "fsnAnalysis"  // FSN分析
)
