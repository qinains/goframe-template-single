package consts

// =====================================================
// 系统配置键常量 - 所有配置键必须使用camelCase格式
// =====================================================

// 基础系统配置键常量
const (
	// 通用配置
	ConfigKeyDefaultCurrency           = "defaultCurrency"           // 默认货币
	ConfigKeySupportedCurrencies       = "supportedCurrencies"       // 支持的货币列表
	ConfigKeyOrderExpireMinutes        = "orderExpireMinutes"        // 订单过期时间(分钟)
	ConfigKeyEnablePaymentNotification = "enablePaymentNotification" // 是否启用支付通知
	ConfigKeyMaxRefundDays             = "maxRefundDays"             // 最大退款天数
	ConfigKeyDefaultShippingFee        = "defaultShippingFee"        // 默认运费
	ConfigKeyFreeShippingAmount        = "freeShippingAmount"        // 免运费金额
	ConfigKeyEnableShippingTracking    = "enableShippingTracking"    // 是否启用物流跟踪
)

// 缓存相关配置键常量
const (
	ConfigKeyPaymentCacheMinutes       = "paymentCacheMinutes"       // 支付记录缓存时间(分钟)
	ConfigKeyOrderCacheMinutes         = "orderCacheMinutes"         // 订单记录缓存时间(分钟)
	ConfigKeyPaymentMethodCacheMinutes = "paymentMethodCacheMinutes" // 支付方式缓存时间(分钟)
	ConfigKeyPaymentExpireHours        = "paymentExpireHours"        // 支付过期时间(小时)
)

// 邮箱配置键常量
const (
	ConfigKeyNeedSendEmailCode      = "needSendEmailCode"      // 是否需要发送邮箱验证码
	ConfigKeySmtpHost               = "smtpHost"               // SMTP服务器地址
	ConfigKeySmtpPort               = "smtpPort"               // SMTP服务器端口
	ConfigKeySmtpUsername           = "smtpUsername"           // SMTP用户名
	ConfigKeySmtpPassword           = "smtpPassword"           // SMTP密码
	ConfigKeySendgridApiKey         = "sendgridApiKey"         // SendGrid API密钥
	ConfigKeySendgridFromEmail      = "sendgridFromEmail"      // SendGrid发件人邮箱
	ConfigKeySendgridFromName       = "sendgridFromName"       // SendGrid发件人姓名
	ConfigKeyEmailFromName          = "emailFromName"          // 邮件发件人姓名
	ConfigKeyVerificationCodeExpiry = "verificationCodeExpiry" // 验证码过期时间
	ConfigKeyVerificationCodeLength = "verificationCodeLength" // 验证码长度
)

// 短信配置键常量
const (
	ConfigKeyNeedSendSmsCode        = "needSendSmsCode"        // 是否需要发送短信验证码
	ConfigKeySmsProvider            = "provider"               // 短信服务提供商
	ConfigKeyAliyunAccessKey        = "aliyunAccessKey"        // 阿里云AccessKey
	ConfigKeyAliyunAccessSecret     = "aliyunAccessSecret"     // 阿里云AccessSecret
	ConfigKeyAliyunSignName         = "aliyunSignName"         // 阿里云短信签名
	ConfigKeyAliyunTemplateCode     = "aliyunTemplateCode"     // 阿里云短信模板代码
	ConfigKeyAliyunIntlAccessKey    = "aliyunIntlAccessKey"    // 阿里云国际版AccessKey
	ConfigKeyAliyunIntlAccessSecret = "aliyunIntlAccessSecret" // 阿里云国际版AccessSecret
	ConfigKeyAliyunIntlSignName     = "aliyunIntlSignName"     // 阿里云国际版短信签名
	ConfigKeyAliyunIntlTemplateCode = "aliyunIntlTemplateCode" // 阿里云国际版短信模板代码
	ConfigKeyTencentSecretId        = "tencentSecretId"        // 腾讯云SecretId
	ConfigKeyTencentSecretKey       = "tencentSecretKey"       // 腾讯云SecretKey
	ConfigKeyTencentSignName        = "tencentSignName"        // 腾讯云短信签名
	ConfigKeyTencentTemplateId      = "tencentTemplateId"      // 腾讯云短信模板ID
	ConfigKeyTwilioAccountSid       = "twilioAccountSid"       // Twilio账户SID
	ConfigKeyTwilioAuthToken        = "twilioAuthToken"        // Twilio授权令牌
	ConfigKeyTwilioFromNumber       = "twilioFromNumber"       // Twilio发件人号码
	ConfigKeySmsCodeExpiry          = "smsCodeExpiry"          // 短信验证码过期时间
	ConfigKeySmsCodeLength          = "smsCodeLength"          // 短信验证码长度
)

// Casbin权限控制配置键常量
const (
	ConfigKeyCasbinEnableLog        = "enableLog"        // 是否启用Casbin日志
	ConfigKeyCasbinEnableEnforce    = "enableEnforce"    // 是否启用权限强制检查
	ConfigKeyCasbinAutoLoad         = "autoLoad"         // 是否自动加载策略
	ConfigKeyCasbinAutoLoadInterval = "autoLoadInterval" // 自动加载策略间隔(秒)
	ConfigKeyCasbinPolicyTable      = "policyTable"      // 策略表名
	ConfigKeyCasbinModelConfig      = "modelConfig"      // Casbin模型配置
)

// 微信支付配置键常量
const (
	ConfigKeyWechatAppId      = "wechatAppId"      // 微信AppID
	ConfigKeyWechatMchId      = "wechatMchId"      // 微信商户号
	ConfigKeyWechatApiV3Key   = "wechatApiV3Key"   // 微信APIv3密钥
	ConfigKeyWechatPrivateKey = "wechatPrivateKey" // 微信私钥
	ConfigKeyWechatCertSerial = "wechatCertSerial" // 微信证书序列号
	ConfigKeyWechatEnv        = "wechatEnv"        // 微信环境(dev/prod)
	ConfigKeyWechatNotifyUrl  = "wechatNotifyUrl"  // 微信回调地址
	ConfigKeyWechatApiBaseUrl = "wechatApiBaseUrl" // 微信API基础URL
)

// 支付服务提供商URL配置键常量
const (
	ConfigKeySendgridApiUrl          = "sendgridApiUrl"          // SendGrid API地址
	ConfigKeyStripeApiUrl            = "stripeApiUrl"            // Stripe API地址
	ConfigKeyAlipayGatewayUrl        = "alipayGatewayUrl"        // 支付宝网关地址
	ConfigKeyWechatQrCodeUrl         = "wechatQrCodeUrl"         // 微信二维码支付地址
	ConfigKeyDefaultPaymentUrl       = "defaultPaymentUrl"       // 默认支付地址
	ConfigKeyWechatCallbackUrl       = "wechatCallbackUrl"       // 微信支付回调地址
	ConfigKeyWechatRefundCallbackUrl = "wechatRefundCallbackUrl" // 微信退款回调地址
)
