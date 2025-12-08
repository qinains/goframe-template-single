package consts

// =====================================================
// 营销相关常量
// =====================================================

// 促销活动类型常量
type PromotionType string

const (
	PromotionTypeFlashSale  PromotionType = "flashSale"  // 秒杀活动
	PromotionTypeGroupBuy   PromotionType = "groupBuy"   // 拼团活动
	PromotionTypeFullReduce PromotionType = "fullReduce" // 满减活动
	PromotionTypeDiscount   PromotionType = "discount"   // 折扣活动
	PromotionTypeBargain    PromotionType = "bargain"    // 砍价活动
	PromotionTypeGift       PromotionType = "gift"       // 赠品活动
	PromotionTypeBundle     PromotionType = "bundle"     // 套餐活动
	PromotionTypeNewUser    PromotionType = "newUser"    // 新用户专享
)

// =====================================================
// 营销优惠券相关常量
// =====================================================

// 优惠券状态常量
type CouponStatus int8

const (
	CouponStatusAll      CouponStatus = 0  // 全部
	CouponStatusActive   CouponStatus = 10 // 激活
	CouponStatusExpired  CouponStatus = 20 // 已过期
	CouponStatusDisabled CouponStatus = 99 // 禁用
)

// 用户优惠券状态常量
type UserCouponStatus int8

const (
	UserCouponStatusAll       UserCouponStatus = 0  // 全部
	UserCouponStatusAvailable UserCouponStatus = 10 // 可用
	UserCouponStatusUsed      UserCouponStatus = 20 // 已使用
	UserCouponStatusExpired   UserCouponStatus = 99 // 已过期
)

// 优惠券类型常量
type CouponType string

const (
	CouponTypeDiscount CouponType = "discount" // 折扣券
	CouponTypeCash     CouponType = "cash"     // 现金券
	CouponTypeShipping CouponType = "shipping" // 运费券
)

// 优惠券折扣类型常量
type CouponDiscountType string

const (
	CouponDiscountTypePercentage CouponDiscountType = "percentage" // 百分比
	CouponDiscountTypeFixed      CouponDiscountType = "fixed"      // 固定金额
)

// 优惠券发放类型常量
type CouponDistributeType string

const (
	CouponDistributeTypeAll      CouponDistributeType = "all"      // 全用户发放
	CouponDistributeTypeUsers    CouponDistributeType = "users"    // 指定用户发放
	CouponDistributeTypeRegister CouponDistributeType = "register" // 注册发放
	CouponDistributeTypeActivity CouponDistributeType = "activity" // 活动发放
)

// 促销活动状态常量
type PromotionStatus int8

const (
	PromotionStatusAll       PromotionStatus = 0  // 全部
	PromotionStatusDraft     PromotionStatus = 10 // 草稿
	PromotionStatusPending   PromotionStatus = 20 // 待开始
	PromotionStatusActive    PromotionStatus = 30 // 进行中
	PromotionStatusPaused    PromotionStatus = 40 // 已暂停
	PromotionStatusCompleted PromotionStatus = 50 // 已完成
	PromotionStatusCancelled PromotionStatus = 60 // 已取消
)

// 促销优先级常量
type PromotionPriority int

const (
	PromotionPriorityLow    PromotionPriority = 1 // 低优先级
	PromotionPriorityNormal PromotionPriority = 2 // 普通优先级
	PromotionPriorityHigh   PromotionPriority = 3 // 高优先级
	PromotionPriorityUrgent PromotionPriority = 4 // 紧急优先级
)

// 秒杀活动状态常量
type FlashSaleStatus int8

const (
	FlashSaleStatusAll       FlashSaleStatus = 0  // 全部
	FlashSaleStatusPending   FlashSaleStatus = 10 // 即将开始
	FlashSaleStatusActive    FlashSaleStatus = 20 // 进行中
	FlashSaleStatusSoldOut   FlashSaleStatus = 30 // 已售罄
	FlashSaleStatusCompleted FlashSaleStatus = 40 // 已结束
	FlashSaleStatusCancelled FlashSaleStatus = 50 // 已取消
)

// 拼团活动状态常量
type GroupBuyStatus int8

const (
	GroupBuyStatusAll        GroupBuyStatus = 0  // 全部
	GroupBuyStatusRecruiting GroupBuyStatus = 10 // 拼团中
	GroupBuyStatusFull       GroupBuyStatus = 20 // 人数已满
	GroupBuyStatusSuccess    GroupBuyStatus = 30 // 拼团成功
	GroupBuyStatusFailed     GroupBuyStatus = 40 // 拼团失败
	GroupBuyStatusExpired    GroupBuyStatus = 50 // 已过期
)

// 砍价活动状态常量
type BargainStatus int8

const (
	BargainStatusAll     BargainStatus = 0  // 全部
	BargainStatusActive  BargainStatus = 10 // 进行中
	BargainStatusSuccess BargainStatus = 20 // 砍价成功
	BargainStatusFailed  BargainStatus = 30 // 砍价失败
	BargainStatusExpired BargainStatus = 40 // 已过期
)

// 参与记录状态常量
type ParticipationStatus int8

const (
	ParticipationStatusAll       ParticipationStatus = 0  // 全部
	ParticipationStatusPending   ParticipationStatus = 10 // 待处理
	ParticipationStatusActive    ParticipationStatus = 20 // 参与中
	ParticipationStatusSuccess   ParticipationStatus = 30 // 成功
	ParticipationStatusFailed    ParticipationStatus = 40 // 失败
	ParticipationStatusCancelled ParticipationStatus = 50 // 已取消
)

// 满减规则类型常量
type FullReduceType string

const (
	FullReduceTypeFullReduce   FullReduceType = "fullReduce"   // 满减
	FullReduceTypeFullGift     FullReduceType = "fullGift"     // 满赠
	FullReduceTypeFullDiscount FullReduceType = "fullDiscount" // 满折
)

// 赠品类型常量
type GiftType string

const (
	GiftTypeProduct GiftType = "product" // 商品赠品
	GiftTypeService GiftType = "service" // 服务赠品
	GiftTypeCoupon  GiftType = "coupon"  // 优惠券赠品
	GiftTypePoints  GiftType = "points"  // 积分赠品
)

// 折扣类型常量
type DiscountType string

const (
	DiscountTypePercentage DiscountType = "percentage" // 百分比折扣
	DiscountTypeFixed      DiscountType = "fixed"      // 固定金额折扣
	DiscountTypeBogo       DiscountType = "bogo"       // 买一送一
)

// 优惠叠加规则常量
type PromotionStackRule string

const (
	PromotionStackRuleAllow    PromotionStackRule = "allow"    // 允许叠加
	PromotionStackRuleForbid   PromotionStackRule = "forbid"   // 禁止叠加
	PromotionStackRulePriority PromotionStackRule = "priority" // 按优先级叠加
)

// 促销活动适用范围常量
type PromotionScope string

const (
	PromotionScopeAll      PromotionScope = "all"      // 全部商品
	PromotionScopeCategory PromotionScope = "category" // 指定分类
	PromotionScopeProduct  PromotionScope = "product"  // 指定商品
	PromotionScopeBrand    PromotionScope = "brand"    // 指定品牌
	PromotionScopeSku      PromotionScope = "sku"      // 指定SKU
)

// 用户限制类型常量
type PromotionUserLimit string

const (
	PromotionUserLimitAll     PromotionUserLimit = "all"     // 所有人
	PromotionUserLimitNewUser PromotionUserLimit = "newUser" // 新用户
	PromotionUserLimitVip     PromotionUserLimit = "vip"     // VIP用户
	PromotionUserLimitLevel   PromotionUserLimit = "level"   // 指定等级
	PromotionUserLimitTags    PromotionUserLimit = "tags"    // 指定标签
)

// 促销活动展示渠道常量
type PromotionChannel string

const (
	PromotionChannelWeb     PromotionChannel = "web"     // 网页端
	PromotionChannelMobile  PromotionChannel = "mobile"  // 移动端
	PromotionChannelApp     PromotionChannel = "app"     // APP端
	PromotionChannelMiniApp PromotionChannel = "miniApp" // 小程序端
	PromotionChannelAll     PromotionChannel = "all"     // 全渠道
)

// 等级提升方式常量
type LevelUpgradeType string

const (
	LevelUpgradeTypePoints    LevelUpgradeType = "points"    // 积分升级
	LevelUpgradeTypeAmount    LevelUpgradeType = "amount"    // 消费金额升级
	LevelUpgradeTypeFrequency LevelUpgradeType = "frequency" // 消费频次升级
	LevelUpgradeTypeHybrid    LevelUpgradeType = "hybrid"    // 综合升级
)

// 权益类型常量
type BenefitType string

const (
	BenefitTypeDiscount  BenefitType = "discount"  // 折扣权益
	BenefitTypePoints    BenefitType = "points"    // 积分权益
	BenefitTypeShipping  BenefitType = "shipping"  // 运费权益
	BenefitTypeService   BenefitType = "service"   // 服务权益
	BenefitTypeProduct   BenefitType = "product"   // 商品权益
	BenefitTypeActivity  BenefitType = "activity"  // 活动权益
	BenefitTypeBirthday  BenefitType = "birthday"  // 生日权益
	BenefitTypeExclusive BenefitType = "exclusive" // 专享权益
)

// 权益使用限制常量
type BenefitLimitType string

const (
	BenefitLimitTypeDaily   BenefitLimitType = "daily"   // 每日限制
	BenefitLimitTypeWeekly  BenefitLimitType = "weekly"  // 每周限制
	BenefitLimitTypeMonthly BenefitLimitType = "monthly" // 每月限制
	BenefitLimitTypeYearly  BenefitLimitType = "yearly"  // 每年限制
	BenefitLimitTypeTotal   BenefitLimitType = "total"   // 总次数限制
	BenefitLimitTypeUnlimit BenefitLimitType = "unlimit" // 无限制
)

// 成长值类型常量
type GrowthType string

const (
	GrowthTypePurchase GrowthType = "purchase" // 购买成长值
	GrowthTypeReview   GrowthType = "review"   // 评价成长值
	GrowthTypeShare    GrowthType = "share"    // 分享成长值
	GrowthTypeSign     GrowthType = "sign"     // 签到成长值
	GrowthTypeInvite   GrowthType = "invite"   // 邀请成长值
	GrowthTypeActivity GrowthType = "activity" // 活动成长值
	GrowthTypeBirthday GrowthType = "birthday" // 生日成长值
	GrowthTypeLevel    GrowthType = "level"    // 等级成长值
)

// 积分类型常量
type PointsType string

const (
	PointsTypeEarn    PointsType = "earn"    // 获得积分
	PointsTypeConsume PointsType = "consume" // 消费积分
	PointsTypeExpire  PointsType = "expire"  // 积分过期
	PointsTypeRefund  PointsType = "refund"  // 积分退还
	PointsTypeAdjust  PointsType = "adjust"  // 积分调整
	PointsTypeGift    PointsType = "gift"    // 积分赠送
	PointsTypeDeduct  PointsType = "deduct"  // 积分扣除
)

// 积分来源常量
type PointsSource string

const (
	PointsSourceOrder    PointsSource = "order"    // 订单消费
	PointsSourceRegister PointsSource = "register" // 注册奖励
	PointsSourceSign     PointsSource = "sign"     // 签到奖励
	PointsSourceReview   PointsSource = "review"   // 评价奖励
	PointsSourceShare    PointsSource = "share"    // 分享奖励
	PointsSourceInvite   PointsSource = "invite"   // 邀请奖励
	PointsSourceBirthday PointsSource = "birthday" // 生日奖励
	PointsSourceActivity PointsSource = "activity" // 活动奖励
	PointsSourceRefund   PointsSource = "refund"   // 退款返还
	PointsSourceManual   PointsSource = "manual"   // 手动调整
	PointsSourceLevel    PointsSource = "level"    // 等级奖励
	PointsSourceConsume  PointsSource = "consume"  // 积分消费
	PointsSourceExpired  PointsSource = "expired"  // 积分过期
)

// 积分兑换类型常量
type ExchangeType string

const (
	ExchangeTypeCoupon     ExchangeType = "coupon"     // 优惠券兑换
	ExchangeTypeProduct    ExchangeType = "product"    // 商品兑换
	ExchangeTypeService    ExchangeType = "service"    // 服务兑换
	ExchangeTypePoints     ExchangeType = "points"     // 积分兑换
	ExchangeTypeExperience ExchangeType = "experience" // 体验兑换
)

// 等级降级规则常量
type LevelDowngradeRule string

const (
	LevelDowngradeRuleNever    LevelDowngradeRule = "never"    // 永不降级
	LevelDowngradeRuleTime     LevelDowngradeRule = "time"     // 时间降级
	LevelDowngradeRuleActivity LevelDowngradeRule = "activity" // 活跃度降级
	LevelDowngradeRuleHybrid   LevelDowngradeRule = "hybrid"   // 综合降级
)

// 成长值衰减规则常量
type GrowthDecayRule string

const (
	GrowthDecayRuleNone    GrowthDecayRule = "none"    // 不衰减
	GrowthDecayRuleDaily   GrowthDecayRule = "daily"   // 每日衰减
	GrowthDecayRuleMonthly GrowthDecayRule = "monthly" // 每月衰减
	GrowthDecayRuleYearly  GrowthDecayRule = "yearly"  // 每年衰减
)

// =====================================================
// 状态转换函数
// =====================================================

// CouponStatusConvert 优惠券状态转换器
type CouponStatusConvert struct{}

func NewCouponStatusConvert() *CouponStatusConvert {
	return &CouponStatusConvert{}
}

// StringToInt 将状态字符串转换为整数
func (c *CouponStatusConvert) StringToInt(status string) int {
	switch status {
	case "active":
		return int(CouponStatusActive)
	case "expired":
		return int(CouponStatusExpired)
	case "disabled":
		return int(CouponStatusDisabled)
	default:
		return int(CouponStatusAll)
	}
}

// IntToString 将状态整数转换为字符串
func (c *CouponStatusConvert) IntToString(status int) string {
	switch CouponStatus(status) {
	case CouponStatusActive:
		return "active"
	case CouponStatusExpired:
		return "expired"
	case CouponStatusDisabled:
		return "disabled"
	default:
		return "all"
	}
}

// ConstToInt 将状态常量转换为整数
func (c *CouponStatusConvert) ConstToInt(status CouponStatus) int {
	return int(status)
}

// IntToConst 将状态整数转换为常量
func (c *CouponStatusConvert) IntToConst(status int) CouponStatus {
	return CouponStatus(status)
}

// ConstToString 将状态常量转换为字符串
func (c *CouponStatusConvert) ConstToString(status CouponStatus) string {
	return c.IntToString(int(status))
}

// UserCouponStatusConvert 用户优惠券状态转换器
type UserCouponStatusConvert struct{}

func NewUserCouponStatusConvert() *UserCouponStatusConvert {
	return &UserCouponStatusConvert{}
}

// StringToInt 将状态字符串转换为整数
func (u *UserCouponStatusConvert) StringToInt(status string) int {
	switch status {
	case "available":
		return int(UserCouponStatusAvailable)
	case "used":
		return int(UserCouponStatusUsed)
	case "expired":
		return int(UserCouponStatusExpired)
	default:
		return int(UserCouponStatusAll)
	}
}

// IntToString 将状态整数转换为字符串
func (u *UserCouponStatusConvert) IntToString(status int) string {
	switch UserCouponStatus(status) {
	case UserCouponStatusAvailable:
		return "available"
	case UserCouponStatusUsed:
		return "used"
	case UserCouponStatusExpired:
		return "expired"
	default:
		return "all"
	}
}

// ConstToInt 将状态常量转换为整数
func (u *UserCouponStatusConvert) ConstToInt(status UserCouponStatus) int {
	return int(status)
}

// IntToConst 将状态整数转换为常量
func (u *UserCouponStatusConvert) IntToConst(status int) UserCouponStatus {
	return UserCouponStatus(status)
}

// ConstToString 将状态常量转换为字符串
func (u *UserCouponStatusConvert) ConstToString(status UserCouponStatus) string {
	return u.IntToString(int(status))
}
