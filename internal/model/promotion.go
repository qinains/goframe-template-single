package model

import (
	"goframe-template-single/internal/consts"
	"time"
)

// =====================================================
// 促销活动基础模型
// =====================================================

// CreatePromotionInput 创建促销活动输入
type CreatePromotionInput struct {
	// 基本信息
	Name        string                   `json:"name" dc:"活动名称" v:"required"`
	Type        consts.PromotionType     `json:"type" dc:"活动类型" v:"required|in:flash_sale,group_buy,full_reduce,discount,bargain,gift,bundle,new_user"`
	Description string                   `json:"description" dc:"活动描述"`
	Priority    consts.PromotionPriority `json:"priority" dc:"优先级" v:"required|in:1,2,3,4"`

	// 时间设置
	StartAt *time.Time `json:"startAt" dc:"开始时间" v:"required"`
	EndAt   *time.Time `json:"endAt" dc:"结束时间" v:"required"`

	// 适用范围
	Scope           consts.PromotionScope `json:"scope" dc:"适用范围" v:"required|in:all,category,product,brand,sku"`
	ApplicableItems []uint64              `json:"applicableItems" dc:"适用商品/分类/品牌ID列表"`

	// 用户限制
	UserLimitType  consts.PromotionUserLimit `json:"userLimitType" dc:"用户限制类型"`
	UserLimitValue []string                  `json:"userLimitValue" dc:"用户限制值"`

	// 叠加规则
	StackRule consts.PromotionStackRule `json:"stackRule" dc:"叠加规则" v:"required|in:allow,forbid,priority"`

	// 展示设置
	Channels []consts.PromotionChannel `json:"channels" dc:"展示渠道"`
	Banner   string                    `json:"banner" dc:"活动横幅"`

	// 活动配置（JSON格式，根据活动类型不同）
	Config interface{} `json:"config" dc:"活动配置"`
}

// CreatePromotionOutput 创建促销活动输出
type CreatePromotionOutput struct {
	PromotionId uint64 `json:"promotionId" dc:"促销活动ID"`
	Success     bool   `json:"success" dc:"创建是否成功"`
	Message     string `json:"message" dc:"处理消息"`
}

// UpdatePromotionInput 更新促销活动输入
type UpdatePromotionInput struct {
	Id          uint64                    `json:"id" dc:"促销活动ID" v:"required"`
	Name        *string                   `json:"name" dc:"活动名称"`
	Description *string                   `json:"description" dc:"活动描述"`
	Priority    *consts.PromotionPriority `json:"priority" dc:"优先级"`
	StartAt     *time.Time                `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time                `json:"endAt" dc:"结束时间"`
	Status      *consts.PromotionStatus   `json:"status" dc:"活动状态"`
	Config      interface{}               `json:"config" dc:"活动配置"`
	Banner      *string                   `json:"banner" dc:"活动横幅"`
}

// UpdatePromotionOutput 更新促销活动输出
type UpdatePromotionOutput struct {
	Success bool   `json:"success" dc:"更新是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// DeletePromotionInput 删除促销活动输入
type DeletePromotionInput struct {
	Id uint64 `json:"id" dc:"促销活动ID" v:"required"`
}

// DeletePromotionOutput 删除促销活动输出
type DeletePromotionOutput struct {
	Success bool   `json:"success" dc:"删除是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// GetPromotionInput 获取促销活动输入
type GetPromotionInput struct {
	Id uint64 `json:"id" dc:"促销活动ID" v:"required"`
}

// GetPromotionOutput 获取促销活动输出
type GetPromotionOutput struct {
	Promotion *PromotionDetail `json:"promotion" dc:"促销活动详情"`
}

// GetPromotionListInput 获取促销活动列表输入
type GetPromotionListInput struct {
	Page    int                    `json:"page" dc:"页码" v:"required|gt:0"`
	Size    int                    `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	Type    consts.PromotionType   `json:"type" dc:"活动类型筛选"`
	Status  consts.PromotionStatus `json:"status" dc:"状态筛选"`
	StartAt *time.Time             `json:"startAt" dc:"开始时间筛选"`
	EndAt   *time.Time             `json:"endAt" dc:"结束时间筛选"`
	Keyword string                 `json:"keyword" dc:"关键词搜索"`
}

// GetPromotionListOutput 获取促销活动列表输出
type GetPromotionListOutput struct {
	List  []*PromotionItem `json:"list" dc:"促销活动列表"`
	Total int              `json:"total" dc:"总数"`
	Page  int              `json:"page" dc:"当前页"`
	Size  int              `json:"size" dc:"每页数量"`
}

// PromotionItem 促销活动项
type PromotionItem struct {
	Id          uint64                   `json:"id" dc:"促销活动ID"`
	Name        string                   `json:"name" dc:"活动名称"`
	Type        consts.PromotionType     `json:"type" dc:"活动类型"`
	Status      consts.PromotionStatus   `json:"status" dc:"活动状态"`
	Priority    consts.PromotionPriority `json:"priority" dc:"优先级"`
	StartAt     *time.Time               `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time               `json:"endAt" dc:"结束时间"`
	CreateAt    *time.Time               `json:"createAt" dc:"创建时间"`
	UpdateAt    *time.Time               `json:"updateAt" dc:"更新时间"`
	Description string                   `json:"description" dc:"活动描述"`
	Banner      string                   `json:"banner" dc:"活动横幅"`
}

// PromotionDetail 促销活动详情
type PromotionDetail struct {
	PromotionItem
	Scope              consts.PromotionScope     `json:"scope" dc:"适用范围"`
	ApplicableItems    []uint64                  `json:"applicableItems" dc:"适用商品列表"`
	UserLimitType      consts.PromotionUserLimit `json:"userLimitType" dc:"用户限制类型"`
	UserLimitValue     []string                  `json:"userLimitValue" dc:"用户限制值"`
	StackRule          consts.PromotionStackRule `json:"stackRule" dc:"叠加规则"`
	Channels           []consts.PromotionChannel `json:"channels" dc:"展示渠道"`
	Config             interface{}               `json:"config" dc:"活动配置"`
	ParticipationCount int                       `json:"participationCount" dc:"参与人数"`
	SuccessCount       int                       `json:"successCount" dc:"成功人数"`
	TotalDiscount      float64                   `json:"totalDiscount" dc:"总优惠金额"`
}

// =====================================================
// 秒杀活动相关模型
// =====================================================

// CreateFlashSaleInput 创建秒杀活动输入
type CreateFlashSaleInput struct {
	PromotionId    uint64  `json:"promotionId" dc:"促销活动ID" v:"required"`
	ProductId      uint64  `json:"productId" dc:"商品ID" v:"required"`
	OriginalPrice  float64 `json:"originalPrice" dc:"原价" v:"required|gt:0"`
	FlashSalePrice float64 `json:"flashSalePrice" dc:"秒杀价" v:"required|gt:0"`
	TotalStock     int     `json:"totalStock" dc:"总库存" v:"required|gt:0"`
	UserLimit      int     `json:"userLimit" dc:"用户限购数量"`
	PaymentTimeout int     `json:"paymentTimeout" dc:"支付超时时间（分钟）"`
	QueueLimit     int     `json:"queueLimit" dc:"队列限制"`
}

// CreateFlashSaleOutput 创建秒杀活动输出
type CreateFlashSaleOutput struct {
	FlashSaleId uint64 `json:"flashSaleId" dc:"秒杀活动ID"`
	Success     bool   `json:"success" dc:"创建是否成功"`
	Message     string `json:"message" dc:"处理消息"`
}

// ParticipateFlashSaleInput 参与秒杀输入
type ParticipateFlashSaleInput struct {
	FlashSaleId uint64 `json:"flashSaleId" dc:"秒杀活动ID" v:"required"`
	UserId      uint64 `json:"userId" dc:"用户ID" v:"required"`
	Quantity    int    `json:"quantity" dc:"购买数量" v:"required|gt:0"`
	Token       string `json:"token" dc:"防重令牌"`
}

// ParticipateFlashSaleOutput 参与秒杀输出
type ParticipateFlashSaleOutput struct {
	Success       bool   `json:"success" dc:"参与是否成功"`
	OrderId       uint64 `json:"orderId" dc:"订单ID"`
	FlashSaleId   uint64 `json:"flashSaleId" dc:"秒杀活动ID"`
	StockLeft     int    `json:"stockLeft" dc:"剩余库存"`
	QueuePosition int    `json:"queuePosition" dc:"队列位置"`
	Message       string `json:"message" dc:"处理消息"`
	WaitTime      int    `json:"waitAt" dc:"预计等待时间（秒）"`
}

// FlashSaleItem 秒杀活动项
type FlashSaleItem struct {
	Id             uint64                 `json:"id" dc:"秒杀活动ID"`
	PromotionId    uint64                 `json:"promotionId" dc:"促销活动ID"`
	ProductId      uint64                 `json:"productId" dc:"商品ID"`
	ProductName    string                 `json:"productName" dc:"商品名称"`
	ProductImage   string                 `json:"productImage" dc:"商品图片"`
	OriginalPrice  float64                `json:"originalPrice" dc:"原价"`
	FlashSalePrice float64                `json:"flashSalePrice" dc:"秒杀价"`
	Discount       float64                `json:"discount" dc:"折扣"`
	TotalStock     int                    `json:"totalStock" dc:"总库存"`
	RemainingStock int                    `json:"remainingStock" dc:"剩余库存"`
	SoldStock      int                    `json:"soldStock" dc:"已售库存"`
	UserLimit      int                    `json:"userLimit" dc:"用户限购"`
	Status         consts.FlashSaleStatus `json:"status" dc:"状态"`
	StartAt        *time.Time             `json:"startAt" dc:"开始时间"`
	EndAt          *time.Time             `json:"endAt" dc:"结束时间"`
}

// =====================================================
// 拼团活动相关模型
// =====================================================

// CreateGroupBuyInput 创建拼团活动输入
type CreateGroupBuyInput struct {
	PromotionId   uint64  `json:"promotionId" dc:"促销活动ID" v:"required"`
	ProductId     uint64  `json:"productId" dc:"商品ID" v:"required"`
	OriginalPrice float64 `json:"originalPrice" dc:"原价" v:"required|gt:0"`
	GroupBuyPrice float64 `json:"groupBuyPrice" dc:"拼单价" v:"required|gt:0"`
	GroupSize     int     `json:"groupSize" dc:"成团人数" v:"required|gte:2|lte:50"`
	UserLimit     int     `json:"userLimit" dc:"用户限购数量"`
	ValidHours    int     `json:"validHours" dc:"拼团有效时长（小时）" v:"required|gt:0|lte:168"`
}

// CreateGroupBuyOutput 创建拼团活动输出
type CreateGroupBuyOutput struct {
	GroupBuyId uint64 `json:"groupBuyId" dc:"拼团活动ID"`
	Success    bool   `json:"success" dc:"创建是否成功"`
	Message    string `json:"message" dc:"处理消息"`
}

// CreateGroupInput 创建拼团输入
type CreateGroupInput struct {
	GroupBuyId uint64 `json:"groupBuyId" dc:"拼团活动ID" v:"required"`
	UserId     uint64 `json:"userId" dc:"用户ID" v:"required"`
	Quantity   int    `json:"quantity" dc:"购买数量" v:"required|gt:0"`
}

// CreateGroupOutput 创建拼团输出
type CreateGroupOutput struct {
	GroupId uint64 `json:"groupId" dc:"拼团ID"`
	GroupNo string `json:"groupNo" dc:"拼团号"`
	Success bool   `json:"success" dc:"创建是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// JoinGroupInput 参与拼团输入
type JoinGroupInput struct {
	GroupId  uint64 `json:"groupId" dc:"拼团ID" v:"required"`
	UserId   uint64 `json:"userId" dc:"用户ID" v:"required"`
	Quantity int    `json:"quantity" dc:"购买数量" v:"required|gt:0"`
}

// JoinGroupOutput 参与拼团输出
type JoinGroupOutput struct {
	Success     bool   `json:"success" dc:"参与是否成功"`
	GroupId     uint64 `json:"groupId" dc:"拼团ID"`
	GroupNo     string `json:"groupNo" dc:"拼团号"`
	CurrentSize int    `json:"currentSize" dc:"当前人数"`
	TargetSize  int    `json:"targetSize" dc:"目标人数"`
	Message     string `json:"message" dc:"处理消息"`
}

// GroupBuyItem 拼团活动项
type GroupBuyItem struct {
	Id            uint64     `json:"id" dc:"拼团活动ID"`
	PromotionId   uint64     `json:"promotionId" dc:"促销活动ID"`
	ProductId     uint64     `json:"productId" dc:"商品ID"`
	ProductName   string     `json:"productName" dc:"商品名称"`
	ProductImage  string     `json:"productImage" dc:"商品图片"`
	OriginalPrice float64    `json:"originalPrice" dc:"原价"`
	GroupBuyPrice float64    `json:"groupBuyPrice" dc:"拼单价"`
	Discount      float64    `json:"discount" dc:"折扣"`
	GroupSize     int        `json:"groupSize" dc:"成团人数"`
	UserLimit     int        `json:"userLimit" dc:"用户限购"`
	ValidHours    int        `json:"validHours" dc:"有效时长"`
	StartAt       *time.Time `json:"startAt" dc:"开始时间"`
	EndAt         *time.Time `json:"endAt" dc:"结束时间"`
	TotalGroups   int        `json:"totalGroups" dc:"总拼团数"`
	SuccessGroups int        `json:"successGroups" dc:"成功拼团数"`
	ActiveGroups  int        `json:"activeGroups" dc:"进行中拼团数"`
}

// GroupItem 拼团项
type GroupItem struct {
	Id          uint64                `json:"id" dc:"拼团ID"`
	GroupBuyId  uint64                `json:"groupBuyId" dc:"拼团活动ID"`
	GroupNo     string                `json:"groupNo" dc:"拼团号"`
	LeaderId    uint64                `json:"leaderId" dc:"团长ID"`
	LeaderName  string                `json:"leaderName" dc:"团长昵称"`
	CurrentSize int                   `json:"currentSize" dc:"当前人数"`
	TargetSize  int                   `json:"targetSize" dc:"目标人数"`
	Status      consts.GroupBuyStatus `json:"status" dc:"状态"`
	CreatedAt   time.Time             `json:"createdAt" dc:"创建时间"`
	ExpiresAt   *time.Time            `json:"expiresAt" dc:"过期时间"`
	Members     []*GroupMember        `json:"members" dc:"成员列表"`
}

// GroupMember 拼团成员
type GroupMember struct {
	Id       uint64     `json:"id" dc:"成员ID"`
	UserId   uint64     `json:"userId" dc:"用户ID"`
	Nickname string     `json:"nickname" dc:"用户昵称"`
	Avatar   string     `json:"avatar" dc:"用户头像"`
	JoinAt   *time.Time `json:"joinAt" dc:"加入时间"`
	IsLeader bool       `json:"isLeader" dc:"是否为团长"`
}

// =====================================================
// 满减活动相关模型
// =====================================================

// CreateFullReduceInput 创建满减活动输入
type CreateFullReduceInput struct {
	PromotionId uint64                `json:"promotionId" dc:"促销活动ID" v:"required"`
	ReduceType  consts.FullReduceType `json:"reduceType" dc:"满减类型" v:"required|in:full_reduce,full_gift,full_discount"`
	Rules       []FullReduceRule      `json:"rules" dc:"满减规则列表" v:"required"`
	MaxDiscount float64               `json:"maxDiscount" dc:"最大优惠金额"`
	UserLimit   int                   `json:"userLimit" dc:"用户使用限制"`
	DailyLimit  int                   `json:"dailyLimit" dc:"每日限制"`
}

// CreateFullReduceOutput 创建满减活动输出
type CreateFullReduceOutput struct {
	FullReduceId uint64 `json:"fullReduceId" dc:"满减活动ID"`
	Success      bool   `json:"success" dc:"创建是否成功"`
	Message      string `json:"message" dc:"处理消息"`
}

// FullReduceRule 满减规则
type FullReduceRule struct {
	Id            uint64  `json:"id" dc:"规则ID"`
	MinAmount     float64 `json:"minAmount" dc:"最低消费金额" v:"required|gt:0"`
	ReduceAmount  float64 `json:"reduceAmount" dc:"减免金额"`
	DiscountRate  float64 `json:"discountRate" dc:"折扣率"`
	GiftProductId uint64  `json:"giftProductId" dc:"赠品ID"`
	GiftQuantity  int     `json:"giftQuantity" dc:"赠品数量"`
	GiftSkuId     uint64  `json:"giftSkuId" dc:"赠品SKU ID"`
	Description   string  `json:"description" dc:"规则描述"`
}

// ValidateFullReduceInput 验证满减输入
type ValidateFullReduceInput struct {
	FullReduceId uint64               `json:"fullReduceId" dc:"满减活动ID" v:"required"`
	UserId       uint64               `json:"userId" dc:"用户ID" v:"required"`
	OrderAmount  float64              `json:"orderAmount" dc:"订单金额" v:"required|gte:0"`
	CartItems    []FullReduceCartItem `json:"cartItems" dc:"购物车商品"`
}

// ValidateFullReduceOutput 验证满减输出
type ValidateFullReduceOutput struct {
	IsValid      bool                `json:"isValid" dc:"是否有效"`
	MatchedRule  *FullReduceRule     `json:"matchedRule" dc:"匹配的规则"`
	ReduceAmount float64             `json:"reduceAmount" dc:"减免金额"`
	DiscountRate float64             `json:"discountRate" dc:"折扣率"`
	GiftInfo     *FullReduceGiftInfo `json:"giftInfo" dc:"赠品信息"`
	FinalAmount  float64             `json:"finalAmount" dc:"最终金额"`
	ErrorMessage string              `json:"errorMessage" dc:"错误信息"`
}

// FullReduceCartItem 满减购物车商品
type FullReduceCartItem struct {
	ProductId    uint64  `json:"productId" dc:"商品ID"`
	CategoryId   uint64  `json:"categoryId" dc:"分类ID"`
	Quantity     int     `json:"quantity" dc:"数量"`
	UnitPrice    float64 `json:"unitPrice" dc:"单价"`
	TotalPrice   float64 `json:"totalPrice" dc:"小计"`
	ProductName  string  `json:"productName" dc:"商品名称"`
	CategoryName string  `json:"categoryName" dc:"分类名称"`
}

// FullReduceGiftInfo 满减赠品信息
type FullReduceGiftInfo struct {
	ProductId    uint64 `json:"productId" dc:"赠品商品ID"`
	ProductName  string `json:"productName" dc:"赠品名称"`
	ProductImage string `json:"productImage" dc:"赠品图片"`
	Quantity     int    `json:"quantity" dc:"赠品数量"`
	SkuId        uint64 `json:"skuId" dc:"赠品SKU ID"`
	SkuName      string `json:"skuName" dc:"赠品SKU名称"`
}

// =====================================================
// 砍价活动相关模型
// =====================================================

// CreateBargainInput 创建砍价活动输入
type CreateBargainInput struct {
	PromotionId    uint64  `json:"promotionId" dc:"促销活动ID" v:"required"`
	ProductId      uint64  `json:"productId" dc:"商品ID" v:"required"`
	OriginalPrice  float64 `json:"originalPrice" dc:"原价" v:"required|gt:0"`
	TargetPrice    float64 `json:"targetPrice" dc:"目标价" v:"required|gt:0"`
	ValidHours     int     `json:"validHours" dc:"砍价有效时长（小时）" v:"required|gt:0|lte:168"`
	HelpLimit      int     `json:"helpLimit" dc:"助力次数限制"`
	MinHelpAmount  float64 `json:"minHelpAmount" dc:"最小助力金额"`
	MaxHelpAmount  float64 `json:"maxHelpAmount" dc:"最大助力金额"`
	DailyHelpLimit int     `json:"dailyHelpLimit" dc:"每日助力限制"`
}

// CreateBargainOutput 创建砍价活动输出
type CreateBargainOutput struct {
	BargainId uint64 `json:"bargainId" dc:"砍价活动ID"`
	Success   bool   `json:"success" dc:"创建是否成功"`
	Message   string `json:"message" dc:"处理消息"`
}

// StartBargainInput 发起砍价输入
type StartBargainInput struct {
	BargainId uint64 `json:"bargainId" dc:"砍价活动ID" v:"required"`
	UserId    uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// StartBargainOutput 发起砍价输出
type StartBargainOutput struct {
	UserBargainId uint64  `json:"userBargainId" dc:"用户砍价ID"`
	Success       bool    `json:"success" dc:"发起是否成功"`
	Message       string  `json:"message" dc:"处理消息"`
	CurrentPrice  float64 `json:"currentPrice" dc:"当前价格"`
	Progress      float64 `json:"progress" dc:"砍价进度"`
}

// HelpBargainInput 砍价助力输入
type HelpBargainInput struct {
	UserBargainId uint64 `json:"userBargainId" dc:"用户砍价ID" v:"required"`
	HelperId      uint64 `json:"helperId" dc:"助力者ID" v:"required"`
}

// HelpBargainOutput 砍价助力输出
type HelpBargainOutput struct {
	Success       bool    `json:"success" dc:"助力是否成功"`
	Message       string  `json:"message" dc:"处理消息"`
	HelpAmount    float64 `json:"helpAmount" dc:"助力金额"`
	CurrentPrice  float64 `json:"currentPrice" dc:"当前价格"`
	Progress      float64 `json:"progress" dc:"砍价进度"`
	RemainingHelp int     `json:"remainingHelp" dc:"剩余助力次数"`
	IsCompleted   bool    `json:"isCompleted" dc:"是否已完成"`
}

// BargainItem 砍价活动项
type BargainItem struct {
	Id              uint64     `json:"id" dc:"砍价活动ID"`
	PromotionId     uint64     `json:"promotionId" dc:"促销活动ID"`
	ProductId       uint64     `json:"productId" dc:"商品ID"`
	ProductName     string     `json:"productName" dc:"商品名称"`
	ProductImage    string     `json:"productImage" dc:"商品图片"`
	OriginalPrice   float64    `json:"originalPrice" dc:"原价"`
	TargetPrice     float64    `json:"targetPrice" dc:"目标价"`
	MaxDiscount     float64    `json:"maxDiscount" dc:"最大砍价金额"`
	ValidHours      int        `json:"validHours" dc:"有效时长"`
	HelpLimit       int        `json:"helpLimit" dc:"助力限制"`
	MinHelpAmount   float64    `json:"minHelpAmount" dc:"最小助力金额"`
	MaxHelpAmount   float64    `json:"maxHelpAmount" dc:"最大助力金额"`
	DailyHelpLimit  int        `json:"dailyHelpLimit" dc:"每日助力限制"`
	StartAt         *time.Time `json:"startAt" dc:"开始时间"`
	EndAt           *time.Time `json:"endAt" dc:"结束时间"`
	TotalBargains   int        `json:"totalBargains" dc:"总砍价数"`
	SuccessBargains int        `json:"successBargains" dc:"成功砍价数"`
}

// UserBargainItem 用户砍价项
type UserBargainItem struct {
	Id            uint64               `json:"id" dc:"用户砍价ID"`
	BargainId     uint64               `json:"bargainId" dc:"砍价活动ID"`
	UserId        uint64               `json:"userId" dc:"用户ID"`
	UserName      string               `json:"userName" dc:"用户昵称"`
	UserAvatar    string               `json:"userAvatar" dc:"用户头像"`
	OriginalPrice float64              `json:"originalPrice" dc:"原价"`
	TargetPrice   float64              `json:"targetPrice" dc:"目标价"`
	CurrentPrice  float64              `json:"currentPrice" dc:"当前价格"`
	TotalHelped   float64              `json:"totalHelped" dc:"总砍价金额"`
	Progress      float64              `json:"progress" dc:"砍价进度"`
	Status        consts.BargainStatus `json:"status" dc:"状态"`
	StartAt       *time.Time           `json:"startAt" dc:"开始时间"`
	EndAt         *time.Time           `json:"endAt" dc:"结束时间"`
	HelpCount     int                  `json:"helpCount" dc:"助力次数"`
	RemainingHelp int                  `json:"remainingHelp" dc:"剩余助力次数"`
	Helpers       []*BargainHelper     `json:"helpers" dc:"助力者列表"`
}

// BargainHelper 砍价助力者
type BargainHelper struct {
	Id           uint64     `json:"id" dc:"助力ID"`
	HelperId     uint64     `json:"helperId" dc:"助力者ID"`
	HelperName   string     `json:"helperName" dc:"助力者昵称"`
	HelperAvatar string     `json:"helperAvatar" dc:"助力者头像"`
	HelpAmount   float64    `json:"helpAmount" dc:"助力金额"`
	HelpAt       *time.Time `json:"helpAt" dc:"助力时间"`
	IsFirst      bool       `json:"isFirst" dc:"是否首次助力"`
}

// =====================================================
// 促销活动参与和统计相关模型
// =====================================================

// ParticipatePromotionInput 参与促销活动输入
type ParticipatePromotionInput struct {
	PromotionId uint64               `json:"promotionId" dc:"促销活动ID" v:"required"`
	UserId      uint64               `json:"userId" dc:"用户ID" v:"required"`
	Type        consts.PromotionType `json:"type" dc:"活动类型" v:"required"`
	Config      interface{}          `json:"config" dc:"参与配置"`
}

// ParticipatePromotionOutput 参与促销活动输出
type ParticipatePromotionOutput struct {
	Success         bool        `json:"success" dc:"参与是否成功"`
	ParticipationId uint64      `json:"participationId" dc:"参与记录ID"`
	Message         string      `json:"message" dc:"处理消息"`
	Result          interface{} `json:"result" dc:"参与结果"`
}

// GetParticipationListInput 获取参与记录列表输入
type GetParticipationListInput struct {
	Page        int                        `json:"page" dc:"页码" v:"required|gt:0"`
	Size        int                        `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	PromotionId uint64                     `json:"promotionId" dc:"促销活动ID"`
	UserId      uint64                     `json:"userId" dc:"用户ID"`
	Status      consts.ParticipationStatus `json:"status" dc:"状态筛选"`
	StartAt     *time.Time                 `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time                 `json:"endAt" dc:"结束时间"`
}

// GetParticipationListOutput 获取参与记录列表输出
type GetParticipationListOutput struct {
	List  []*ParticipationItem `json:"list" dc:"参与记录列表"`
	Total int                  `json:"total" dc:"总数"`
	Page  int                  `json:"page" dc:"当前页"`
	Size  int                  `json:"size" dc:"每页数量"`
}

// ParticipationItem 参与记录项
type ParticipationItem struct {
	Id             uint64                     `json:"id" dc:"参与记录ID"`
	PromotionId    uint64                     `json:"promotionId" dc:"促销活动ID"`
	PromotionName  string                     `json:"promotionName" dc:"活动名称"`
	PromotionType  consts.PromotionType       `json:"promotionType" dc:"活动类型"`
	UserId         uint64                     `json:"userId" dc:"用户ID"`
	UserName       string                     `json:"userName" dc:"用户昵称"`
	Status         consts.ParticipationStatus `json:"status" dc:"状态"`
	ParticipatedAt *time.Time                 `json:"participatedAt" dc:"参与时间"`
	CompletedAt    *time.Time                 `json:"completedAt" dc:"完成时间"`
	Result         interface{}                `json:"result" dc:"参与结果"`
	Reward         float64                    `json:"reward" dc:"奖励金额"`
}

// GetPromotionStatisticsInput 获取促销活动统计输入
type GetPromotionStatisticsInput struct {
	PromotionId uint64     `json:"promotionId" dc:"促销活动ID" v:"required"`
	StartAt     *time.Time `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time `json:"endAt" dc:"结束时间"`
}

// GetPromotionStatisticsOutput 获取促销活动统计输出
type GetPromotionStatisticsOutput struct {
	PromotionId         uint64                       `json:"promotionId" dc:"促销活动ID"`
	PromotionName       string                       `json:"promotionName" dc:"活动名称"`
	PromotionType       consts.PromotionType         `json:"promotionType" dc:"活动类型"`
	TotalParticipations int                          `json:"totalParticipations" dc:"总参与次数"`
	SuccessCount        int                          `json:"successCount" dc:"成功次数"`
	SuccessRate         float64                      `json:"successRate" dc:"成功率"`
	TotalUsers          int                          `json:"totalUsers" dc:"参与用户数"`
	NewUsers            int                          `json:"newUsers" dc:"新用户数"`
	TotalOrders         int                          `json:"totalOrders" dc:"订单数"`
	TotalAmount         float64                      `json:"totalAmount" dc:"总金额"`
	TotalDiscount       float64                      `json:"totalDiscount" dc:"总优惠金额"`
	AverageDiscount     float64                      `json:"averageDiscount" dc:"平均优惠金额"`
	ConversionRate      float64                      `json:"conversionRate" dc:"转化率"`
	DailyStatistics     []PromotionDailyStatistics   `json:"dailyStatistics" dc:"每日统计"`
	TopProducts         []PromotionProductStatistics `json:"topProducts" dc:"热门商品"`
	UserDistribution    []PromotionUserDistribution  `json:"userDistribution" dc:"用户分布"`
}

// PromotionDailyStatistics 促销活动每日统计
type PromotionDailyStatistics struct {
	Date           string  `json:"date" dc:"日期"`
	Participations int     `json:"participations" dc:"参与次数"`
	SuccessCount   int     `json:"successCount" dc:"成功次数"`
	NewUsers       int     `json:"newUsers" dc:"新用户数"`
	Orders         int     `json:"orders" dc:"订单数"`
	Amount         float64 `json:"amount" dc:"金额"`
	Discount       float64 `json:"discount" dc:"优惠金额"`
}

// PromotionProductStatistics 促销活动商品统计
type PromotionProductStatistics struct {
	ProductId      uint64  `json:"productId" dc:"商品ID"`
	ProductName    string  `json:"productName" dc:"商品名称"`
	Participations int     `json:"participations" dc:"参与次数"`
	Orders         int     `json:"orders" dc:"订单数"`
	Amount         float64 `json:"amount" dc:"金额"`
	Discount       float64 `json:"discount" dc:"优惠金额"`
}

// PromotionUserDistribution 促销活动用户分布
type PromotionUserDistribution struct {
	UserType   string  `json:"userType" dc:"用户类型"`
	Count      int     `json:"count" dc:"数量"`
	Percentage float64 `json:"percentage" dc:"占比"`
}
