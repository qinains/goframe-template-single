package consts

// =====================================================
// 消息通知系统相关常量
// =====================================================

// 通知类型常量
type NotificationType string

const (
	NotificationTypeOrderCreated        NotificationType = "orderCreated"        // 订单创建
	NotificationTypeOrderPaid           NotificationType = "orderPaid"           // 订单支付
	NotificationTypeOrderShipped        NotificationType = "orderShipped"        // 订单发货
	NotificationTypeOrderDelivered      NotificationType = "orderDelivered"      // 订单送达
	NotificationTypeOrderCancelled      NotificationType = "orderCancelled"      // 订单取消
	NotificationTypeOrderCompleted      NotificationType = "orderCompleted"      // 订单完成
	NotificationTypePaymentSuccess      NotificationType = "paymentSuccess"      // 支付成功
	NotificationTypePaymentFailed       NotificationType = "paymentFailed"       // 支付失败
	NotificationTypeRefundApproved      NotificationType = "refundApproved"      // 退款批准
	NotificationTypeRefundRejected      NotificationType = "refundRejected"      // 退款拒绝
	NotificationTypeRefundCompleted     NotificationType = "refundCompleted"     // 退款完成
	NotificationTypeLowStock            NotificationType = "lowStock"            // 低库存预警
	NotificationTypeOutOfStock          NotificationType = "outOfStock"          // 缺货预警
	NotificationTypePromotionStart      NotificationType = "promotionStart"      // 促销活动开始
	NotificationTypePromotionEnd        NotificationType = "promotionEnd"        // 促销活动结束
	NotificationTypeCouponExpire        NotificationType = "couponExpire"        // 优惠券即将过期
	NotificationTypeCouponIssued        NotificationType = "couponIssued"        // 优惠券发放
	NotificationTypeLoginAlert          NotificationType = "loginAlert"          // 登录提醒
	NotificationTypeSecurityAlert       NotificationType = "securityAlert"       // 安全提醒
	NotificationTypeSystemMaintenance   NotificationType = "systemMaintenance"   // 系统维护通知
	NotificationTypeAccountLocked       NotificationType = "accountLocked"       // 账户锁定通知
	NotificationTypeAccountUnlocked     NotificationType = "accountUnlocked"     // 账户解锁通知
	NotificationTypePasswordChanged     NotificationType = "passwordChanged"     // 密码修改通知
	NotificationTypeEmailVerified       NotificationType = "emailVerified"       // 邮箱验证成功
	NotificationTypePhoneVerified       NotificationType = "phoneVerified"       // 手机验证成功
	NotificationTypeProfileUpdated      NotificationType = "profileUpdated"      // 个人信息更新
	NotificationTypeLevelUpgrade        NotificationType = "levelUpgrade"        // 会员等级升级
	NotificationTypePointsEarned        NotificationType = "pointsEarned"        // 积分获得
	NotificationTypePointsExpired       NotificationType = "pointsExpired"       // 积分即将过期
	NotificationTypeRewardIssued        NotificationType = "rewardIssued"        // 奖励发放
	NotificationTypeReviewApproved      NotificationType = "reviewApproved"      // 评价审核通过
	NotificationTypeReviewRejected      NotificationType = "reviewRejected"      // 评价审核拒绝
	NotificationTypeAppointmentReminder NotificationType = "appointmentReminder" // 预约提醒
	NotificationTypeAnnouncement        NotificationType = "announcement"        // 公告通知
)

// 通知渠道常量
type NotificationChannel string

const (
	NotificationChannelApp        NotificationChannel = "app"        // APP内通知
	NotificationChannelEmail      NotificationChannel = "email"      // 邮件通知
	NotificationChannelSMS        NotificationChannel = "sms"        // 短信通知
	NotificationChannelWechat     NotificationChannel = "wechat"     // 微信通知
	NotificationChannelWechatWork NotificationChannel = "wechatWork" // 企业微信通知
	NotificationChannelDingTalk   NotificationChannel = "dingtalk"   // 钉钉通知
	NotificationChannelPush       NotificationChannel = "push"       // 推送通知
	NotificationChannelPhone      NotificationChannel = "phone"      // 电话通知
	NotificationChannelWebhook    NotificationChannel = "webhook"    // Webhook通知
	NotificationChannelBrowser    NotificationChannel = "browser"    // 浏览器通知
	NotificationChannelSite       NotificationChannel = "site"       // 站内信
	NotificationChannelWebSocket  NotificationChannel = "websocket"  // WebSocket通知
	NotificationChannelFTP        NotificationChannel = "ftp"        // FTP文件通知
)

// 通知优先级常量
type NotificationPriority string

const (
	NotificationPriorityLow      NotificationPriority = "low"      // 低优先级
	NotificationPriorityNormal   NotificationPriority = "normal"   // 普通优先级
	NotificationPriorityHigh     NotificationPriority = "high"     // 高优先级
	NotificationPriorityUrgent   NotificationPriority = "urgent"   // 紧急
	NotificationPriorityCritical NotificationPriority = "critical" // 严重
)

// 通知状态常量
type NotificationStatus int8

const (
	NotificationStatusAll        NotificationStatus = 0  // 全部
	NotificationStatusPending    NotificationStatus = 10 // 待发送
	NotificationStatusProcessing NotificationStatus = 20 // 发送中
	NotificationStatusSent       NotificationStatus = 30 // 已发送
	NotificationStatusDelivered  NotificationStatus = 40 // 已送达
	NotificationStatusRead       NotificationStatus = 50 // 已读
	NotificationStatusFailed     NotificationStatus = 60 // 发送失败
	NotificationStatusCancelled  NotificationStatus = 70 // 已取消
	NotificationStatusExpired    NotificationStatus = 80 // 已过期
)

// 发送状态常量
type SendStatus int8

const (
	SendStatusAll        SendStatus = 0  // 全部
	SendStatusPending    SendStatus = 10 // 待发送
	SendStatusProcessing SendStatus = 20 // 发送中
	SendStatusFailed     SendStatus = 40 // 发送失败
	SendStatusRetry      SendStatus = 50 // 重试中
	SendStatusAbandoned  SendStatus = 60 // 已放弃
	SendStatusSuccess    SendStatus = 80 // 发送成功
)

// 消息模板类型常量
type MessageTemplateType string

const (
	TemplateTypeText     MessageTemplateType = "text"     // 文本模板
	TemplateTypeHTML     MessageTemplateType = "html"     // HTML模板
	TemplateTypeMarkdown MessageTemplateType = "markdown" // Markdown模板
	TemplateTypeJSON     MessageTemplateType = "json"     // JSON模板
	TemplateTypeXML      MessageTemplateType = "xml"      // XML模板
	TemplateTypeTemplate MessageTemplateType = "template" // 模板引擎
)

// 触发条件常量
type TriggerCondition string

const (
	TriggerConditionImmediate TriggerCondition = "immediate" // 立即触发
	TriggerConditionScheduled TriggerCondition = "scheduled" // 定时触发
	TriggerConditionEvent     TriggerCondition = "event"     // 事件触发
	TriggerConditionCondition TriggerCondition = "condition" // 条件触发
	TriggerConditionManual    TriggerCondition = "manual"    // 手动触发
	TriggerConditionAPICall   TriggerCondition = "apiCall"   // API调用触发
	TriggerConditionBatch     TriggerCondition = "batch"     // 批量触发
	TriggerConditionRecurring TriggerCondition = "recurring" // 循环触发
	TriggerConditionDelay     TriggerCondition = "delay"     // 延迟触发
)

// 接收者类型常量
type RecipientType string

const (
	RecipientTypeUser       RecipientType = "user"       // 用户
	RecipientTypeGroup      RecipientType = "group"      // 用户组
	RecipientTypeRole       RecipientType = "role"       // 角色
	RecipientTypeDepartment RecipientType = "department" // 部门
	RecipientTypeAll        RecipientType = "all"        // 全体用户
	RecipientTypeCustom     RecipientType = "custom"     // 自定义接收者
	RecipientTypeWebhook    RecipientType = "webhook"    // Webhook URL
	RecipientTypeEmail      RecipientType = "email"      // 邮箱地址
	RecipientTypePhone      RecipientType = "phone"      // 手机号码
)

// 阅读状态常量
type ReadStatus int8

const (
	ReadStatusAll     ReadStatus = 0  // 全部
	ReadStatusUnread  ReadStatus = 10 // 未读
	ReadStatusRead    ReadStatus = 20 // 已读
	ReadStatusDeleted ReadStatus = 99 // 已删除
)

// 推送类型常量
type PushType string

const (
	PushTypeNotification PushType = "notification" // 通知消息
	PushTypeMessage      PushType = "message"      // 普通消息
	PushTypeAlert        PushType = "alert"        // 警告消息
	PushTypeSilent       PushType = "silent"       // 静默消息
	PushTypeData         PushType = "data"         // 数据消息
)

// 消息格式常量
type MessageFormat string

const (
	MessageFormatText     MessageFormat = "text"     // 纯文本
	MessageFormatHTML     MessageFormat = "html"     // HTML
	MessageFormatMarkdown MessageFormat = "markdown" // Markdown
	MessageFormatRichText MessageFormat = "richtext" // 富文本
	MessageFormatJSON     MessageFormat = "json"     // JSON
	MessageFormatXML      MessageFormat = "xml"      // XML
)

// 通知策略常量
type NotificationStrategy string

const (
	NotificationStrategyRealtime     NotificationStrategy = "realtime"     // 实时发送
	NotificationStrategyBatch        NotificationStrategy = "batch"        // 批量发送
	NotificationStrategyDigest       NotificationStrategy = "digest"       // 摘要发送
	NotificationStrategySmart        NotificationStrategy = "smart"        // 智能发送
	NotificationStrategyScheduled    NotificationStrategy = "scheduled"    // 定时发送
	NotificationStrategyConditional  NotificationStrategy = "conditional"  // 条件发送
	NotificationStrategyPersonalized NotificationStrategy = "personalized" // 个性化发送
	NotificationStrategyPrioritized  NotificationStrategy = "prioritized"  // 优先级发送
)

// 通知频率限制常量
type NotificationRateLimit string

const (
	RateLimitPerSecond NotificationRateLimit = "perSecond" // 每秒
	RateLimitPerMinute NotificationRateLimit = "perMinute" // 每分钟
	RateLimitPerHour   NotificationRateLimit = "perHour"   // 每小时
	RateLimitPerDay    NotificationRateLimit = "perDay"    // 每天
	RateLimitPerWeek   NotificationRateLimit = "perWeek"   // 每周
	RateLimitPerMonth  NotificationRateLimit = "perMonth"  // 每月
	RateLimitUnlimited NotificationRateLimit = "unlimited" // 无限制
	RateLimitCustom    NotificationRateLimit = "custom"    // 自定义
)

// 模板变量类型常量
type TemplateVariableType string

const (
	TemplateVarTypeString  TemplateVariableType = "string"  // 字符串
	TemplateVarTypeNumber  TemplateVariableType = "number"  // 数字
	TemplateVarTypeBoolean TemplateVariableType = "boolean" // 布尔值
	TemplateVarTypeDate    TemplateVariableType = "date"    // 日期
	TemplateVarTypeArray   TemplateVariableType = "array"   // 数组
	TemplateVarTypeObject  TemplateVariableType = "object"  // 对象
	TemplateVarTypeImage   TemplateVariableType = "image"   // 图片
	TemplateVarTypeURL     TemplateVariableType = "url"     // 链接
	TemplateVarTypeCustom  TemplateVariableType = "custom"  // 自定义
)

// 通知分类常量
type NotificationCategory string

const (
	NotificationCategorySystem    NotificationCategory = "system"    // 系统通知
	NotificationCategoryOrder     NotificationCategory = "order"     // 订单通知
	NotificationCategoryPayment   NotificationCategory = "payment"   // 支付通知
	NotificationCategoryMarketing NotificationCategory = "marketing" // 营销通知
	NotificationCategorySecurity  NotificationCategory = "security"  // 安全通知
	NotificationCategorySocial    NotificationCategory = "social"    // 社交通知
	NotificationCategoryReminder  NotificationCategory = "reminder"  // 提醒通知
	NotificationCategoryNews      NotificationCategory = "news"      // 新闻资讯
	NotificationCategoryPromotion NotificationCategory = "promotion" // 促销通知
	NotificationCategoryService   NotificationCategory = "service"   // 服务通知
	NotificationCategoryFeedback  NotificationCategory = "feedback"  // 反馈通知
)

// 通知发送方式常量
type NotificationSendMethod string

const (
	NotificationSendMethodSingle    NotificationSendMethod = "single"    // 单独发送
	NotificationSendMethodBatch     NotificationSendMethod = "batch"     // 批量发送
	NotificationSendMethodBroadcast NotificationSendMethod = "broadcast" // 广播发送
	NotificationSendMethodMulticast NotificationSendMethod = "multicast" // 组播发送
	NotificationSendMethodQueue     NotificationSendMethod = "queue"     // 队列发送
	NotificationSendMethodStream    NotificationSendMethod = "stream"    // 流式发送
)

// 通知有效期常量
type NotificationValidity string

const (
	ValidityPermanent NotificationValidity = "permanent" // 永久有效
	ValidityTemporary NotificationValidity = "temporary" // 临时有效
	ValidityTimed     NotificationValidity = "timed"     // 定时有效
	ValidityOnce      NotificationValidity = "once"      // 一次性有效
	ValidityRecurring NotificationValidity = "recurring" // 循环有效
)

// 通知动作常量
type NotificationAction string

const (
	NotificationActionView    NotificationAction = "view"    // 查看
	NotificationActionConfirm NotificationAction = "confirm" // 确认
	NotificationActionReject  NotificationAction = "reject"  // 拒绝
	NotificationActionApprove NotificationAction = "approve" // 批准
	NotificationActionIgnore  NotificationAction = "ignore"  // 忽略
	NotificationActionDelete  NotificationAction = "delete"  // 删除
	NotificationActionArchive NotificationAction = "archive" // 归档
	NotificationActionForward NotificationAction = "forward" // 转发
	NotificationActionReply   NotificationAction = "reply"   // 回复
	NotificationActionMark    NotificationAction = "mark"    // 标记
)

// 通知敏感度常量
type NotificationSensitivity string

const (
	SensitivityPublic       NotificationSensitivity = "public"       // 公开
	SensitivityInternal     NotificationSensitivity = "internal"     // 内部
	SensitivityPrivate      NotificationSensitivity = "private"      // 私人
	SensitivityConfidential NotificationSensitivity = "confidential" // 机密
	SensitivitySecret       NotificationSensitivity = "secret"       // 绝密
)

// 通知回复类型常量
type NotificationReplyType string

const (
	ReplyTypeNone     NotificationReplyType = "none"     // 不允许回复
	ReplyTypeSimple   NotificationReplyType = "simple"   // 简单回复
	ReplyTypeOptions  NotificationReplyType = "options"  // 选项回复
	ReplyTypeForm     NotificationReplyType = "form"     // 表单回复
	ReplyTypeSurvey   NotificationReplyType = "survey"   // 调查回复
	ReplyTypeRating   NotificationReplyType = "rating"   // 评分回复
	ReplyTypeFeedback NotificationReplyType = "feedback" // 反馈回复
)

// 通知标签常量
type NotificationTag string

const (
	NotificationTagUrgent    NotificationTag = "urgent"    // 紧急
	NotificationTagImportant NotificationTag = "important" // 重要
	NotificationTagInfo      NotificationTag = "info"      // 信息
	NotificationTagWarning   NotificationTag = "warning"   // 警告
	NotificationTagError     NotificationTag = "error"     // 错误
	NotificationTagSuccess   NotificationTag = "success"   // 成功
	NotificationTagPromotion NotificationTag = "promotion" // 促销
	NotificationTagUpdate    NotificationTag = "update"    // 更新
	NotificationTagReminder  NotificationTag = "reminder"  // 提醒
	NotificationTagSecurity  NotificationTag = "security"  // 安全
)

// 推送平台常量
type PushPlatform string

const (
	PushPlatformAPNs   PushPlatform = "apns"   // Apple推送通知服务
	PushPlatformFCM    PushPlatform = "fcm"    // Firebase云消息
	PushPlatformHuawei PushPlatform = "huawei" // 华为推送
	PushPlatformXiaomi PushPlatform = "xiaomi" // 小米推送
	PushPlatformOPPO   PushPlatform = "oppo"   // OPPO推送
	PushPlatformVIVO   PushPlatform = "vivo"   // VIVO推送
	PushPlatformJPush  PushPlatform = "jpush"  // 极光推送
	PushPlatformGetui  PushPlatform = "getui"  // 个推
	PushPlatformUmeng  PushPlatform = "umeng"  // 友盟推送
	PushPlatformBaidu  PushPlatform = "baidu"  // 百度推送
)

// 消息队列类型常量
type MessageQueueType string

const (
	MessageQueueTypeRedis    MessageQueueType = "redis"    // Redis队列
	MessageQueueTypeRabbitMQ MessageQueueType = "rabbitmq" // RabbitMQ
	MessageQueueTypeKafka    MessageQueueType = "kafka"    // Kafka
	MessageQueueTypeRocketMQ MessageQueueType = "rocketmq" // RocketMQ
	MessageQueueTypeActiveMQ MessageQueueType = "activemq" // ActiveMQ
	MessageQueueTypeSQS      MessageQueueType = "sqs"      // AWS SQS
	MessageQueueTypeNSQ      MessageQueueType = "nsq"      // NSQ
	MessageQueueTypeZeroMQ   MessageQueueType = "zeromq"   // ZeroMQ
	MessageQueueTypeNATS     MessageQueueType = "nats"     // NATS
)

// 模板状态常量
type TemplateStatus int8

const (
	TemplateStatusAll       TemplateStatus = 0  // 全部
	TemplateStatusDraft     TemplateStatus = 10 // 草稿
	TemplateStatusActive    TemplateStatus = 20 // 激活
	TemplateStatusInactive  TemplateStatus = 30 // 停用
	TemplateStatusArchived  TemplateStatus = 40 // 归档
	TemplateStatusTesting   TemplateStatus = 50 // 测试中
	TemplateStatusPending   TemplateStatus = 60 // 待审核
	TemplateStatusRejected  TemplateStatus = 70 // 已拒绝
	TemplateStatusPublished TemplateStatus = 80 // 已发布
)
