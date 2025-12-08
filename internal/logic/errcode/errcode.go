package errcode

import (
	"context"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// New 创建支持国际化的错误对象
// 该函数根据传入的错误码创建对应的错误，并支持多语言翻译
//
// 参数说明：
//   - ctx: 上下文对象，用于获取当前语言环境
//   - code: gcode.Code 错误码对象，包含错误编号和消息key
//   - params: 可变参数列表，用于错误消息模板中的占位符替换
//
// 返回值：
//   - error: 支持国际化的错误对象
//
// 工作流程：
//  1. 如果传入的是成功状态码(gcode.CodeOK)，直接返回nil
//  2. 提取错误码中的消息内容作为翻译key
//  3. 优先使用错误码的Message作为翻译key进行国际化翻译
//  4. 如果有params参数，使用Tf方法进行带参数的翻译
//  5. 如果没有params参数，使用T方法进行普通翻译
//  6. 如果翻译成功（翻译结果与原文不同），使用翻译后的消息创建错误
//  7. 如果翻译失败或没有找到翻译，使用原始消息创建错误
//
// 使用示例：
//   - 简单错误：errcode.New(ctx, errcode.UserNotFound)
//   - 带参数错误：errcode.New(ctx, errcode.ProductInsufficientStock, "商品A", 5)
func New(ctx context.Context, code gcode.Code, params ...any) error {
	// 如果是成功状态，不需要翻译
	if code == gcode.CodeOK {
		return nil
	}

	msg := code.Message()
	// 优先使用错误码的Message作为翻译key
	if msg != "" {
		var translated string
		if len(params) > 0 {
			// 带参数的翻译
			translated = service.I18N().Tf(ctx, msg, params...)
		} else {
			// 不带参数的翻译
			translated = service.I18N().T(ctx, msg)
		}
		// 如果翻译成功，使用翻译后的消息
		if translated != msg {
			return gerror.NewCode(code, translated)
		}
	}
	// 如果没有翻译或翻译失败，使用原始消息
	return gerror.NewCode(code, msg)
}

// 通用错误码定义 (1001-1999)
var (
	// CommonRequestParamFailed 请求参数错误
	CommonRequestParamFailed = gcode.New(1001, "common.invalidParams", nil)
	// CommonInternalServerError 内部服务器错误
	CommonInternalServerError = gcode.New(1002, "common.internalError", nil)
	// CommonDatabaseError 数据库错误
	CommonDatabaseError = gcode.New(1003, "common.internalError", nil)
	// CommonNotFound 资源未找到
	CommonNotFound = gcode.New(1004, "common.notFound", nil)
	// CommonPermissionDenied 权限被拒绝
	CommonPermissionDenied = gcode.New(1005, "common.permissionDenied", nil)
	// CommonTargetTypeNotSupported 不支持的目标类型
	CommonTargetTypeNotSupported = gcode.New(1006, "common.targetTypeNotSupported", nil)
)

// 系统错误码定义 (2001-2099)
var (
	// SystemError 系统错误
	SystemError = gcode.New(2001, "system.error", nil)
)

// 邮件错误码定义 (2101-2199)
var (
	// EmailSendFailed 邮件发送失败
	EmailSendFailed = gcode.New(2101, "email.sendFailed", nil)
	// EmailSendTooFrequently 邮件发送过于频繁
	EmailSendTooFrequently = gcode.New(2102, "email.sendTooFrequently", nil)
	// EmailTooManyFailures 邮件验证失败次数过多
	EmailTooManyFailures = gcode.New(2103, "email.tooManyFailures", nil)
	// EmailConfigIncomplete 邮件配置不完整
	EmailConfigIncomplete = gcode.New(2104, "email.configIncomplete", nil)
	// EmailConfigNotFound 邮件配置不存在
	EmailConfigNotFound = gcode.New(2105, "email.configNotFound", nil)
	// EmailGetConfigFailed 获取邮件配置失败
	EmailGetConfigFailed = gcode.New(2106, "email.getConfigFailed", nil)
	// EmailCheckConfigFailed 检查邮件配置失败
	EmailCheckConfigFailed = gcode.New(2107, "email.checkConfigFailed", nil)
	// EmailTemplateRenderFailed 邮件模板渲染失败
	EmailTemplateRenderFailed = gcode.New(2108, "email.templateRenderFailed", nil)
	// EmailVerificationCodeExpired 邮件验证码已过期
	EmailVerificationCodeExpired = gcode.New(2109, "email.verificationCodeExpired", nil)
	// EmailVerificationCodeInvalid 邮件验证码无效
	EmailVerificationCodeInvalid = gcode.New(2110, "email.verificationCodeInvalid", nil)
)

// 短信错误码定义 (2201-2299)
var (
	// SmsSendFailed 短信发送失败
	SmsSendFailed = gcode.New(2201, "sms.sendFailed", nil)
	// SmsSendTooFrequently 短信发送过于频繁
	SmsSendTooFrequently = gcode.New(2202, "sms.sendTooFrequently", nil)
	// SmsTooManyFailures 短信验证失败次数过多
	SmsTooManyFailures = gcode.New(2203, "sms.tooManyFailures", nil)
	// SmsConfigIncomplete 短信配置不完整
	SmsConfigIncomplete = gcode.New(2204, "sms.configIncomplete", nil)
	// SmsConfigNotFound 短信配置不存在
	SmsConfigNotFound = gcode.New(2205, "sms.configNotFound", nil)
	// SmsGetConfigFailed 获取短信配置失败
	SmsGetConfigFailed = gcode.New(2206, "sms.getConfigFailed", nil)
	// SmsCheckConfigFailed 检查短信配置失败
	SmsCheckConfigFailed = gcode.New(2207, "sms.checkConfigFailed", nil)
	// SmsVerificationCodeExpired 短信验证码已过期
	SmsVerificationCodeExpired = gcode.New(2208, "sms.verificationCodeExpired", nil)
	// SmsVerificationCodeInvalid 短信验证码无效
	SmsVerificationCodeInvalid = gcode.New(2209, "sms.verificationCodeInvalid", nil)
)

// i18n错误码定义 (2301-2399)
var (
	// I18nTranslationNotFound 翻译未找到
	I18nTranslationNotFound = gcode.New(2301, "i18n.translationNotFound", nil)
	// I18nLanguageNotSupported 语言不支持
	I18nLanguageNotSupported = gcode.New(2302, "i18n.languageNotSupported", nil)
	// I18nTranslationCreateFailed 翻译创建失败
	I18nTranslationCreateFailed = gcode.New(2303, "i18n.translationCreateFailed", nil)
	// I18nTranslationUpdateFailed 翻译更新失败
	I18nTranslationUpdateFailed = gcode.New(2304, "i18n.translationUpdateFailed", nil)
	// I18nTranslationDeleteFailed 翻译删除失败
	I18nTranslationDeleteFailed = gcode.New(2305, "i18n.translationDeleteFailed", nil)
	// I18nImportFailed 翻译导入失败
	I18nImportFailed = gcode.New(2306, "i18n.importFailed", nil)
	// I18nCacheClearFailed 翻译缓存清理失败
	I18nCacheClearFailed = gcode.New(2307, "i18n.cacheClearFailed", nil)
)

// 定时任务错误码定义 (2401-2499)
var (
	// CronTaskNotFound 定时任务不存在
	CronTaskNotFound = gcode.New(2401, "cron.taskNotFound", nil)
	// CronTaskStartFailed 定时任务启动失败
	CronTaskStartFailed = gcode.New(2402, "cron.taskStartFailed", nil)
	// CronTaskStopFailed 定时任务停止失败
	CronTaskStopFailed = gcode.New(2403, "cron.taskStopFailed", nil)
	// CronTaskAlreadyRunning 定时任务已在运行
	CronTaskAlreadyRunning = gcode.New(2404, "cron.taskAlreadyRunning", nil)
	// CronTaskNotRunning 定时任务未运行
	CronTaskNotRunning = gcode.New(2405, "cron.taskNotRunning", nil)
	// CronTaskDisabled 定时任务已禁用
	CronTaskDisabled = gcode.New(2406, "cron.taskDisabled", nil)
	// CronTaskTypeUnknown 未知任务类型
	CronTaskTypeUnknown = gcode.New(2407, "cron.taskTypeUnknown", nil)
	// CronTaskFailed 定时任务执行失败
	CronTaskFailed = gcode.New(2408, "cron.taskFailed", nil)
	// PaymentTimeoutHandleFailed 支付超时处理失败
	PaymentTimeoutHandleFailed = gcode.New(2409, "cron.paymentTimeoutHandleFailed", nil)
	// DataCleanupFailed 数据清理失败
	DataCleanupFailed = gcode.New(2410, "cron.dataCleanupFailed", nil)
	// InventorySyncFailed 库存同步失败
	InventorySyncFailed = gcode.New(2411, "cron.inventorySyncFailed", nil)
	// OrderProcessFailed 订单处理失败
	OrderProcessFailed = gcode.New(2412, "cron.orderProcessFailed", nil)
	// CouponExpireHandleFailed 优惠券过期处理失败
	CouponExpireHandleFailed = gcode.New(2413, "cron.couponExpireHandleFailed", nil)
)

// 配置相关错误码定义 (2501-2599)
var (
	// ConfigKeyEmpty 配置键名不能为空
	ConfigKeyEmpty = gcode.New(2501, "config.keyEmpty", nil)
	// ConfigGroupEmpty 配置组名不能为空
	ConfigGroupEmpty = gcode.New(2502, "config.groupEmpty", nil)
)

// 用户错误码定义 (2601-2699)
var (
	// UserUsernameExists 用户名已存在
	UserUsernameExists = gcode.New(2601, "user.usernameExists", nil)
	// UserEmailExists 邮箱已存在
	UserEmailExists = gcode.New(2602, "auth.emailExists", nil)
	// UserPhoneExists 手机号已存在
	UserPhoneExists = gcode.New(2603, "user.phoneExists", nil)
	// UserInvalidCredentials 无效的登录凭据
	UserInvalidCredentials = gcode.New(2604, "auth.invalidCredentials", nil)
	// UserNotFound 用户不存在
	UserNotFound = gcode.New(2605, "user.notFound", nil)
	// UserAlreadyExists 用户已存在
	UserAlreadyExists = gcode.New(2606, "user.alreadyExists", nil)
)

// 用户认证错误码定义 (2701-2799)
var (
	// UserNotLoggedIn 用户未登录
	UserNotLoggedIn = gcode.New(2701, "user.notLoggedIn", nil)
	// AdminNotLoggedIn 管理员未登录
	AdminNotLoggedIn = gcode.New(2702, "admin.notLoggedIn", nil)
	// AuthVerificationCodeExpired 验证码已过期或不存在
	AuthVerificationCodeExpired = gcode.New(2703, "auth.verificationCodeExpired", nil)
	// AuthVerificationCodeInvalid 验证码错误
	AuthVerificationCodeInvalid = gcode.New(2704, "auth.verificationCodeInvalid", nil)
	// AuthVerificationCodeTooFrequent 验证码发送过于频繁
	AuthVerificationCodeTooFrequent = gcode.New(2705, "auth.verificationCodeTooFrequent", nil)
	// AuthVerificationCodeTooManyFailures 验证失败次数过多
	AuthVerificationCodeTooManyFailures = gcode.New(2706, "auth.verificationCodeTooManyFailures", nil)
)

// OAuth2错误码定义 (2801-2899)
var (
	// OAuth2InvalidClient 无效的客户端凭据
	Oauth2InvalidClient = gcode.New(2801, "oauth2.invalidClient", nil)
	// OAuth2UnsupportedGrantType 不支持的授权类型
	Oauth2UnsupportedGrantType = gcode.New(2802, "oauth2.unsupportedGrantType", nil)
	// OAuth2InvalidRequest 无效的请求
	Oauth2InvalidRequest = gcode.New(2803, "oauth2.invalidRequest", nil)
	// OAuth2InvalidScope 无效的作用域
	Oauth2InvalidScope = gcode.New(2804, "oauth2.invalidScope", nil)
)

// 权限错误码定义 (2901-2920)
var (
	// PermissionNotFound 权限不存在
	PermissionNotFound = gcode.New(2901, "permission.notFound", nil)
)

// 角色错误码定义 (2921-2940)
var (
	// RoleNotFound 角色不存在
	RoleNotFound = gcode.New(2921, "role.notFound", nil)
	// RoleAlreadyExists 角色已存在
	RoleAlreadyExists = gcode.New(2922, "role.alreadyExists", nil)
)

// 策略错误码定义 (2941-2960)
var (
	// PolicyNotFound 策略不存在
	PolicyNotFound = gcode.New(2941, "policy.notFound", nil)
	// PolicyAlreadyExists 策略已存在
	PolicyAlreadyExists = gcode.New(2942, "policy.alreadyExists", nil)
)

// 访问控制错误码定义 (2961-2980)
var (
	// CasbinInitFailed Casbin初始化失败
	CasbinInitFailed = gcode.New(2961, "casbin.initFailed", nil)
)

// 数据质量错误码定义 (2981-3000)
var (
	// DataQualityTypeNotSupported 不支持的数据质量问题类型
	DataQualityTypeNotSupported = gcode.New(2981, "dataQuality.typeNotSupported", nil)
)

// 产品错误码定义 (3001-3099)
var (
	// ProductInsufficientStock 商品库存不足
	ProductInsufficientStock = gcode.New(3001, "product.insufficientStock", nil)
	// ProductNotFound 商品未找到
	ProductNotFound = gcode.New(3002, "product.notFound", nil)
	// ProductDisabled 商品已下架
	ProductDisabled = gcode.New(3003, "product.disabled", nil)
	// ProductSKUNotFound 商品SKU未找到
	ProductSKUNotFound = gcode.New(3004, "product.skuNotFound", nil)
	// ProductCreateFailed 商品创建失败
	ProductCreateFailed = gcode.New(3005, "product.createFailed", nil)
	// ProductUpdateFailed 商品更新失败
	ProductUpdateFailed = gcode.New(3006, "product.updateFailed", nil)
	// InvalidParameter 无效参数
	InvalidParameter = gcode.New(3007, "product.invalidParameter", nil)
	// ProductStatusInvalid 商品状态无效
	ProductStatusInvalid = gcode.New(3008, "product.statusInvalid", nil)
	// ProductOutOfStock 商品缺货
	ProductOutOfStock = gcode.New(3009, "product.outOfStock", nil)
	// ProductCodeExists 商品编码已存在
	ProductCodeExists = gcode.New(3010, "product.codeExists", nil)
	// ProductCategoryNotFound 商品分类未找到
	ProductCategoryNotFound = gcode.New(3011, "product.categoryNotFound", nil)
	// ProductBusinessTypeInvalid 商品业务类型无效
	ProductBusinessTypeInvalid = gcode.New(3012, "product.businessTypeInvalid", nil)
	// ProductDeleteForbidden 商品删除被禁止
	ProductDeleteForbidden = gcode.New(3013, "product.deleteForbidden", nil)
	// ProductNotAvailable 商品不可用
	ProductNotAvailable = gcode.New(3014, "product.notAvailable", nil)
	// ProductCategoryQueryFailed 查询产品分类失败
	ProductCategoryQueryFailed = gcode.New(3015, "product.categoryQueryFailed", nil)
)

// 购物车错误码定义 (3101-3199)
var (
	// CartAddFailed 添加购物车失败
	CartAddFailed = gcode.New(3101, "cart.addFailed", nil)
	// CartItemNotFound 购物车项目未找到
	CartItemNotFound = gcode.New(3102, "cart.itemNotFound", nil)
	// CartPermissionDenied 购物车权限被拒绝
	CartPermissionDenied = gcode.New(3103, "cart.permissionDenied", nil)
	// CartItemAddedFailed 购物车项目添加失败
	CartItemAddedFailed = gcode.New(3104, "cart.itemAddedFailed", nil)
	// CartItemUpdateFailed 购物车项目更新失败
	CartItemUpdateFailed = gcode.New(3105, "cart.itemUpdateFailed", nil)
	// CartItemRemoveFailed 购物车项目移除失败
	CartItemRemoveFailed = gcode.New(3106, "cart.itemRemoveFailed", nil)
	// CartClearFailed 清空购物车失败
	CartClearFailed = gcode.New(3107, "cart.clearFailed", nil)
	// CartListFailed 购物车列表获取失败
	CartListFailed = gcode.New(3108, "cart.listFailed", nil)
	// CartCreateFailed 创建购物车失败
	CartCreateFailed = gcode.New(3109, "cart.createFailed", nil)
	// CartNotFound 购物车未找到
	CartNotFound = gcode.New(3110, "cart.notFound", nil)
	// CartCalculateFailed 购物车计算失败
	CartCalculateFailed = gcode.New(3111, "cart.calculateFailed", nil)
	// CartUpdateFailed 购物车更新失败
	CartUpdateFailed = gcode.New(3112, "cart.updateFailed", nil)
)

// 优惠券错误码定义 (3201-3299)
var (
	// CouponNotFound 优惠券未找到
	CouponNotFound = gcode.New(3201, "coupon.notFound", nil)
	// CouponApplyFailed 优惠券应用失败
	CouponApplyFailed = gcode.New(3202, "coupon.applyFailed", nil)
	// CouponExpired 优惠券已过期
	CouponExpired = gcode.New(3203, "coupon.expired", nil)
	// CouponUsed 优惠券已使用
	CouponUsed = gcode.New(3204, "coupon.alreadyUsed", nil)
	// CouponLimitReached 优惠券使用次数已达上限
	CouponLimitReached = gcode.New(3205, "coupon.usageLimitReached", nil)
	// CouponExhausted 优惠券已发完
	CouponExhausted = gcode.New(3206, "coupon.exhausted", nil)
)

// 支付错误码定义 (3301-3399)
var (
	// PaymentNotFound 支付记录未找到
	PaymentNotFound = gcode.New(3301, "payment.notFound", nil)
	// PaymentOrderNotFound 支付订单未找到
	PaymentOrderNotFound = gcode.New(3302, "payment.orderNotFound", nil)
	// PaymentProcessFailed 支付处理失败
	PaymentProcessFailed = gcode.New(3303, "payment.processFailed", nil)
	// PaymentRefundFailed 退款失败
	PaymentRefundFailed = gcode.New(3304, "payment.refundFailed", nil)
	// PaymentTimeout 支付超时
	PaymentTimeout = gcode.New(3305, "payment.timeout", nil)
	// PaymentCancelFailed 支付取消失败
	PaymentCancelFailed = gcode.New(3306, "payment.cancelFailed", nil)
	// PaymentConfigError 支付配置错误
	PaymentConfigError = gcode.New(3307, "payment.configError", nil)
	// PaymentConfigIncomplete 支付配置不完整
	PaymentConfigIncomplete = gcode.New(3308, "payment.configIncomplete", nil)
	// PaymentRecordNotFound 支付记录不存在
	PaymentRecordNotFound = gcode.New(3309, "payment.recordNotFound", nil)
	// PaymentStatusInvalid 支付状态无效
	PaymentStatusInvalid = gcode.New(3310, "payment.statusInvalid", nil)
	// PaymentRefundAmountInvalid 退款金额无效
	PaymentRefundAmountInvalid = gcode.New(3311, "payment.refundAmountInvalid", nil)
	// PaymentOrderMismatch 订单号不匹配
	PaymentOrderMismatch = gcode.New(3312, "payment.orderMismatch", nil)
	// PaymentMethodNotSupported 不支持的支付方式
	PaymentMethodNotSupported = gcode.New(3313, "payment.methodNotSupported", nil)
	// PaymentProviderNotSupported 不支持的支付提供商
	PaymentProviderNotSupported = gcode.New(3314, "payment.providerNotSupported", nil)
	// PaymentRefundNotSupported 退款功能暂未开放
	PaymentRefundNotSupported = gcode.New(3315, "payment.refundNotSupported", nil)
	// PaymentSignatureInvalid 支付签名验证失败
	PaymentSignatureInvalid = gcode.New(3316, "payment.signatureInvalid", nil)
	// PaymentWebhookFailed Webhook处理失败
	PaymentWebhookFailed = gcode.New(3317, "payment.webhookFailed", nil)
)

// 订单错误码定义 (3401-3499)
var (
	// OrderCreateFailed 订单创建失败
	OrderCreateFailed = gcode.New(3401, "order.createFailed", nil)
	// OrderNotFound 订单未找到
	OrderNotFound = gcode.New(3402, "order.notFound", nil)
)

// 库存预警错误码定义 (3501-3599)
var (
	// InventoryNotFound 库存预警不存在
	InventoryNotFound = gcode.New(3501, "inventory.notFound", nil)
	// InventoryNoAlertSelected 请选择要处理的预警
	InventoryNoAlertSelected = gcode.New(3502, "inventory.noAlertSelected", nil)
)

// 促销活动错误码定义 (3601-3699)
var (
	// PromotionNotFound 促销活动不存在
	PromotionNotFound = gcode.New(3601, "promotion.notFound", nil)
	// PromotionInputEmpty 输入参数不能为空
	PromotionInputEmpty = gcode.New(3602, "promotion.inputEmpty", nil)
	// PromotionProductIdEmpty 商品ID不能为空
	PromotionProductIdEmpty = gcode.New(3603, "promotion.productIdEmpty", nil)
)

// 物流错误码定义 (3701-3720)
var (
	// ShippingCompanyNotSupported 不支持的物流公司
	ShippingCompanyNotSupported = gcode.New(3701, "shipping.companyNotSupported", nil)
	// ShippingNotFound 物流记录不存在
	ShippingNotFound = gcode.New(3702, "shipping.notFound", nil)
)
