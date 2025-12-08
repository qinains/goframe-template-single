package model

import (
	"goframe-template-single/internal/consts"
)

// PromotionConfig 促销活动配置数据对象
type PromotionConfig struct {
	// 基本信息
	Banner string `json:"banner" dc:"活动横幅"`

	// 适用范围
	Scope           consts.PromotionScope `json:"scope" dc:"适用范围"`
	ApplicableItems []uint64              `json:"applicableItems" dc:"适用商品ID列表"`

	// 用户限制
	UserLimitType  consts.PromotionUserLimit `json:"userLimitType" dc:"用户限制类型"`
	UserLimitValue []string                  `json:"userLimitValue" dc:"用户限制值"`

	// 叠加规则
	StackRule consts.PromotionStackRule `json:"stackRule" dc:"叠加规则"`

	// 展示渠道
	Channels []consts.PromotionChannel `json:"channels" dc:"展示渠道"`

	// 扩展配置字段
	Extra map[string]interface{} `json:"extra" dc:"扩展配置"`
}

// FlashSaleConfigInput 秒杀活动配置
type FlashSaleConfigInput struct {
	PromotionConfig
	OriginalPrice  float64 `json:"originalPrice" dc:"原价"`
	FlashSalePrice float64 `json:"flashSalePrice" dc:"秒杀价"`
	TotalStock     int     `json:"totalStock" dc:"总库存"`
	UserLimit      int     `json:"userLimit" dc:"用户限购数量"`
	PaymentTimeout int     `json:"paymentTimeout" dc:"支付超时时间（分钟）"`
	QueueLimit     int     `json:"queueLimit" dc:"队列限制"`
}

// GroupBuyConfigInput 拼团活动配置
type GroupBuyConfigInput struct {
	PromotionConfig
	OriginalPrice float64 `json:"originalPrice" dc:"原价"`
	GroupBuyPrice float64 `json:"groupBuyPrice" dc:"拼单价"`
	GroupSize     int     `json:"groupSize" dc:"成团人数"`
	UserLimit     int     `json:"userLimit" dc:"用户限购数量"`
	ValidHours    int     `json:"validHours" dc:"拼团有效时长（小时）"`
}

// FullReduceConfigInput 满减活动配置
type FullReduceConfigInput struct {
	PromotionConfig
	ReduceType  consts.FullReduceType `json:"reduceType" dc:"满减类型"`
	Rules       []FullReduceRuleInput `json:"rules" dc:"满减规则列表"`
	MaxDiscount float64               `json:"maxDiscount" dc:"最大优惠金额"`
	UserLimit   int                   `json:"userLimit" dc:"用户使用限制"`
	DailyLimit  int                   `json:"dailyLimit" dc:"每日限制"`
}

// FullReduceRuleInput 满减规则数据对象
type FullReduceRuleInput struct {
	Id            uint64  `json:"id" dc:"规则ID"`
	MinAmount     float64 `json:"minAmount" dc:"最低消费金额"`
	ReduceAmount  float64 `json:"reduceAmount" dc:"减免金额"`
	DiscountRate  float64 `json:"discountRate" dc:"折扣率"`
	GiftProductId uint64  `json:"giftProductId" dc:"赠品ID"`
	GiftQuantity  int     `json:"giftQuantity" dc:"赠品数量"`
	GiftSkuId     uint64  `json:"giftSkuId" dc:"赠品SKU ID"`
	Description   string  `json:"description" dc:"规则描述"`
}

// BargainConfigInput 砍价活动配置
type BargainConfigInput struct {
	PromotionConfig
	OriginalPrice  float64 `json:"originalPrice" dc:"原价"`
	TargetPrice    float64 `json:"targetPrice" dc:"目标价"`
	ValidHours     int     `json:"validHours" dc:"砍价有效时长（小时）"`
	HelpLimit      int     `json:"helpLimit" dc:"助力次数限制"`
	MinHelpAmount  float64 `json:"minHelpAmount" dc:"最小助力金额"`
	MaxHelpAmount  float64 `json:"maxHelpAmount" dc:"最大助力金额"`
	DailyHelpLimit int     `json:"dailyHelpLimit" dc:"每日助力限制"`
}

// DiscountConfigInput 折扣活动配置
type DiscountConfigInput struct {
	PromotionConfig
	DiscountRate float64 `json:"discountRate" dc:"折扣率"`
	MaxDiscount  float64 `json:"maxDiscount" dc:"最大优惠金额"`
	MinAmount    float64 `json:"minAmount" dc:"最低消费金额"`
	UserLimit    int     `json:"userLimit" dc:"用户使用限制"`
}

// GiftConfigInput 赠品活动配置
type GiftConfigInput struct {
	PromotionConfig
	MinAmount float64         `json:"minAmount" dc:"最低消费金额"`
	GiftRules []GiftRuleInput `json:"giftRules" dc:"赠品规则列表"`
	UserLimit int             `json:"userLimit" dc:"用户使用限制"`
	GiftType  consts.GiftType `json:"giftType" dc:"赠品类型"`
}

// GiftRuleInput 赠品规则数据对象
type GiftRuleInput struct {
	Id            uint64  `json:"id" dc:"规则ID"`
	MinAmount     float64 `json:"minAmount" dc:"最低消费金额"`
	GiftProductId uint64  `json:"giftProductId" dc:"赠品ID"`
	GiftQuantity  int     `json:"giftQuantity" dc:"赠品数量"`
	GiftSkuId     uint64  `json:"giftSkuId" dc:"赠品SKU ID"`
	Description   string  `json:"description" dc:"规则描述"`
}

// BundleConfigInput 套餐活动配置
type BundleConfigInput struct {
	PromotionConfig
	BundlePrice   float64              `json:"bundlePrice" dc:"套餐价格"`
	OriginalPrice float64              `json:"originalPrice" dc:"原价总价"`
	Products      []BundleProductInput `json:"products" dc:"套餐商品列表"`
	UserLimit     int                  `json:"userLimit" dc:"用户购买限制"`
}

// BundleProductInput 套餐商品数据对象
type BundleProductInput struct {
	ProductId    uint64  `json:"productId" dc:"商品ID"`
	ProductName  string  `json:"productName" dc:"商品名称"`
	ProductImage string  `json:"productImage" dc:"商品图片"`
	Quantity     int     `json:"quantity" dc:"数量"`
	UnitPrice    float64 `json:"unitPrice" dc:"单价"`
	IsRequired   bool    `json:"isRequired" dc:"是否必选"`
}

// NewUserConfigInput 新用户专享配置
type NewUserConfigInput struct {
	PromotionConfig
	DiscountType  consts.DiscountType `json:"discountType" dc:"优惠类型"`
	DiscountValue float64             `json:"discountValue" dc:"优惠值"`
	MinAmount     float64             `json:"minAmount" dc:"最低消费金额"`
	MaxDiscount   float64             `json:"maxDiscount" dc:"最大优惠金额"`
	ValidDays     int                 `json:"validDays" dc:"有效天数"`
}
