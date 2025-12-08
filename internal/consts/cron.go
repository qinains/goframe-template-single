package consts

// =====================================================
// 定时任务系统相关常量
// =====================================================

// 定时任务类型常量
type CronTaskType string

const (
	CronTaskTypeOrderAutoClose    CronTaskType = "orderAutoClose"    // 订单自动关闭
	CronTaskTypeInventorySync     CronTaskType = "inventorySync"     // 库存同步
	CronTaskTypeDataCleanup       CronTaskType = "dataCleanup"       // 数据清理
	CronTaskTypeCouponExpire      CronTaskType = "couponExpire"      // 优惠券过期
	CronTaskTypePointsExpire      CronTaskType = "pointsExpire"      // 积分过期
	CronTaskTypeUserBehaviorAgg   CronTaskType = "userBehaviorAgg"   // 用户行为数据聚合
	CronTaskTypePaymentTimeout    CronTaskType = "paymentTimeout"    // 支付超时处理
	CronTaskTypeShippingSync      CronTaskType = "shippingSync"      // 物流状态同步
	CronTaskTypeSalesReport       CronTaskType = "salesReport"       // 销售报表生成
	CronTaskTypeInventoryAlert    CronTaskType = "inventoryAlert"    // 库存预警检查
	CronTaskTypeMemberLevelCheck  CronTaskType = "memberLevelCheck"  // 会员等级检查
	CronTaskTypePromotionStart    CronTaskType = "promotionStart"    // 促销活动开始
	CronTaskTypePromotionEnd      CronTaskType = "promotionEnd"      // 促销活动结束
	CronTaskTypeDataBackup        CronTaskType = "dataBackup"        // 数据备份
	CronTaskTypeLogCleanup        CronTaskType = "logCleanup"        // 日志清理
	CronTaskTypeCacheRefresh      CronTaskType = "cacheRefresh"      // 缓存刷新
	CronTaskTypeSystemHealthCheck CronTaskType = "systemHealthCheck" // 系统健康检查
)

// 定时任务状态常量
type CronTaskStatus int8

const (
	CronTaskStatusAll       CronTaskStatus = 0  // 全部
	CronTaskStatusPending   CronTaskStatus = 10 // 待执行
	CronTaskStatusRunning   CronTaskStatus = 20 // 执行中
	CronTaskStatusSkipped   CronTaskStatus = 30 // 已跳过
	CronTaskStatusFailed    CronTaskStatus = 40 // 执行失败
	CronTaskStatusTimeout   CronTaskStatus = 50 // 执行超时
	CronTaskStatusPaused    CronTaskStatus = 60 // 已暂停
	CronTaskStatusCompleted CronTaskStatus = 80 // 已完成
	CronTaskStatusCancelled CronTaskStatus = 99 // 已取消
)

// Cron表达式预设常量
const (
	CronEveryMinute    = "0 * * * * *"    // 每分钟
	CronEvery5Minutes  = "*/5 * * * * *"  // 每5分钟
	CronEvery15Minutes = "*/15 * * * * *" // 每15分钟
	CronEvery30Minutes = "*/30 * * * * *" // 每30分钟
	CronEveryHour      = "0 0 * * * *"    // 每小时
	CronEveryDay       = "0 0 0 * * *"    // 每天
	CronEveryWeek      = "0 0 0 * * 0"    // 每周日
	CronEveryMonth     = "0 0 0 1 * *"    // 每月1日
	CronWorkdays9AM    = "0 0 9 * * 1-5"  // 工作日9AM
	CronWorkdays6PM    = "0 0 18 * * 1-5" // 工作日6PM
)

// 定时任务分组常量
type CronTaskGroup string

const (
	CronTaskGroupSystem      CronTaskGroup = "system"      // 系统任务
	CronTaskGroupBusiness    CronTaskGroup = "business"    // 业务任务
	CronTaskGroupMaintenance CronTaskGroup = "maintenance" // 维护任务
	CronTaskGroupReport      CronTaskGroup = "report"      // 报表任务
	CronTaskGroupCleanup     CronTaskGroup = "cleanup"     // 清理任务
	CronTaskGroupBackup      CronTaskGroup = "backup"      // 备份任务
)
