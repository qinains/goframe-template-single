package consts

// =====================================================
// 产品相关状态常量
// =====================================================

// 产品状态常量
type ProductStatus int8

const (
	ProductStatusAll      ProductStatus = 0  // 全部
	ProductStatusOnline   ProductStatus = 10 // 上架
	ProductStatusOffline  ProductStatus = 20 // 下架
	ProductStatusDraft    ProductStatus = 30 // 草稿
	ProductStatusDisabled ProductStatus = 40 // 禁用
	ProductStatusActive   ProductStatus = 80 // 启用
	ProductStatusDeleted  ProductStatus = 99 // 删除
)

// SKU状态常量
type SkuStatus int8

const (
	SkuStatusAll      SkuStatus = 0
	SkuStatusInactive SkuStatus = 20 // 禁用
	SkuStatusActive   SkuStatus = 80 // 启用
	SkuStatusDeleted  SkuStatus = 99 // 删除
)

// 通用规格类型常量
type SpecType string

const (
	SpecTypeOption SpecType = "option" // 选项
	SpecTypeText   SpecType = "text"   // 文本
	SpecTypeNumber SpecType = "number" // 数字
	SpecTypeImage  SpecType = "image"  // 图片
)

// 业务类型常量
type BusinessType string

const (
	BusinessTypePhysical     BusinessType = "physical"     // 实体商品
	BusinessTypeVirtual      BusinessType = "virtual"      // 虚拟商品
	BusinessTypeSubscription BusinessType = "subscription" // 订阅服务
	BusinessTypeGaming       BusinessType = "gaming"       // 游戏道具
)

// 产品业务类型常量
type ProductBusinessType string

const (
	ProductBusinessTypePhysical     ProductBusinessType = "physical"     // 实体商品
	ProductBusinessTypeVirtual      ProductBusinessType = "virtual"      // 虚拟商品
	ProductBusinessTypeSubscription ProductBusinessType = "subscription" // 订阅服务
	ProductBusinessTypeGaming       ProductBusinessType = "gaming"       // 游戏道具
)

// 产品类型常量
type ProductType string

const (
	ProductTypeStandard ProductType = "standard" // 标准产品
	ProductTypeCustom   ProductType = "custom"   // 定制产品
	ProductTypeBundle   ProductType = "bundle"   // 套餐产品
)

// 价格类型常量
type PriceType string

const (
	PriceTypeFixed  PriceType = "fixed"  // 固定价格
	PriceTypeRange  PriceType = "range"  // 价格区间
	PriceTypeCustom PriceType = "custom" // 自定义价格
)

// 库存类型常量
type StockType string

const (
	StockTypeLimited   StockType = "limited"   // 有限库存
	StockTypeUnlimited StockType = "unlimited" // 无限库存
)

// 产品库存类型常量
type ProductStockType string

const (
	ProductStockTypeLimited   ProductStockType = "limited"   // 有限库存
	ProductStockTypeUnlimited ProductStockType = "unlimited" // 无限库存
)

// 订阅周期常量
type SubscriptionPeriod string

const (
	SubscriptionPeriodDay     SubscriptionPeriod = "day"     // 按天
	SubscriptionPeriodWeek    SubscriptionPeriod = "week"    // 按周
	SubscriptionPeriodMonth   SubscriptionPeriod = "month"   // 按月
	SubscriptionPeriodQuarter SubscriptionPeriod = "quarter" // 按季
	SubscriptionPeriodYear    SubscriptionPeriod = "year"    // 按年
)

// 虚拟商品类型常量
type VirtualType string

const (
	VirtualTypeSoftware VirtualType = "software" // 软件
	VirtualTypeCourse   VirtualType = "course"   // 课程
	VirtualTypeEbook    VirtualType = "ebook"    // 电子书
	VirtualTypeMusic    VirtualType = "music"    // 音乐
	VirtualTypeVideo    VirtualType = "video"    // 视频
)

// 游戏道具类型常量
type GameItemType string

const (
	GameItemTypeWeapon   GameItemType = "weapon"   // 武器
	GameItemTypeSkin     GameItemType = "skin"     // 皮肤
	GameItemTypeCurrency GameItemType = "currency" // 游戏币
	GameItemTypeProp     GameItemType = "prop"     // 道具
)

// 游戏道具稀有度常量
type GameItemRarity string

const (
	GameItemRarityCommon    GameItemRarity = "common"    // 普通
	GameItemRarityRare      GameItemRarity = "rare"      // 稀有
	GameItemRarityEpic      GameItemRarity = "epic"      // 史诗
	GameItemRarityLegendary GameItemRarity = "legendary" // 传说
)
