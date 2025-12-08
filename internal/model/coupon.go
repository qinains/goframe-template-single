package model

import (
	"goframe-template-single/internal/consts"
	"time"
)

// =====================================================
// 优惠券实体相关模型
// =====================================================

// UserCouponWithInfo 包含用户优惠券和优惠券信息的完整结构体
type UserCouponWithInfo struct {
	// 用户优惠券字段
	Id        uint64                  `json:"id" dc:"用户优惠券ID"`
	UserId    uint64                  `json:"userId" dc:"用户ID"`
	CouponId  uint64                  `json:"couponId" dc:"优惠券ID"`
	OrderId   uint64                  `json:"orderId" dc:"使用的订单ID"`
	Status    consts.UserCouponStatus `json:"status" dc:"状态:10=可用,20=已使用,99=已过期"`
	UsedAt    *time.Time              `json:"usedAt" dc:"使用时间"`
	ExpiresAt *time.Time              `json:"expiresAt" dc:"过期时间"`
	CreatedAt time.Time               `json:"createdAt" dc:"创建时间"`
	UpdatedAt time.Time               `json:"updatedAt" dc:"更新时间"`

	// 优惠券字段
	Code                 string              `json:"code" dc:"优惠券代码"`
	Name                 string              `json:"name" dc:"优惠券名称"`
	Description          string              `json:"description" dc:"优惠券描述"`
	Type                 string              `json:"type" dc:"优惠券类型"`
	DiscountType         string              `json:"discountType" dc:"折扣类型"`
	DiscountValue        float64             `json:"discountValue" dc:"折扣值"`
	MinAmount            float64             `json:"minAmount" dc:"最低消费金额"`
	MaxDiscount          float64             `json:"maxDiscount" dc:"最大折扣金额"`
	UsageLimit           int                 `json:"usageLimit" dc:"使用次数限制"`
	UserLimit            int                 `json:"userLimit" dc:"每用户使用次数限制"`
	ApplicableProducts   string              `json:"applicableProducts" dc:"适用商品ID列表(JSON数组)"`
	ApplicableCategories string              `json:"applicableCategories" dc:"适用分类ID列表(JSON数组)"`
	ExcludeProducts      string              `json:"excludeProducts" dc:"排除商品ID列表(JSON数组)"`
	ValidFrom            *time.Time          `json:"validFrom" dc:"有效期开始"`
	ValidTo              *time.Time          `json:"validTo" dc:"有效期结束"`
	CouponStatus         consts.CouponStatus `json:"couponStatus" dc:"优惠券状态:10=激活,20=过期,99=禁用"`
	UsedCount            int                 `json:"usedCount" dc:"已使用次数"`
}

// =====================================================
// 优惠券发放相关模型
// =====================================================

// CouponDistributeInput 发放优惠券输入
type CouponDistributeInput struct {
	CouponId       uint64                      `json:"couponId" dc:"优惠券ID" v:"required"`
	DistributeType consts.CouponDistributeType `json:"distributeType" dc:"发放类型" v:"required|in:all,users,register,activity"`
	UserIds        []uint64                    `json:"userIds" dc:"指定用户ID列表"`
	Quantity       int                         `json:"quantity" dc:"发放数量（针对全用户发放时的总数量）" v:"required|gt:0"`
	UserLimit      int                         `json:"userLimit" dc:"每个用户限制数量"`
	Description    string                      `json:"description" dc:"发放说明"`
	StartAt        *time.Time                  `json:"startAt" dc:"发放开始时间"`
	EndAt          *time.Time                  `json:"endAt" dc:"发放结束时间"`
}

// CouponDistributeOutput 发放优惠券输出
type CouponDistributeOutput struct {
	DistributeId     string `json:"distributeId" dc:"发放批次ID"`
	SuccessCount     int    `json:"successCount" dc:"成功发放数量"`
	FailedCount      int    `json:"failedCount" dc:"失败数量"`
	SkippedCount     int    `json:"skippedCount" dc:"跳过数量（已拥有、达到限制等）"`
	TotalDistributed int    `json:"totalDistributed" dc:"总发放数量"`
}

// CouponDistributeDetail 发放详情
type CouponDistributeDetail struct {
	UserId       uint64                      `json:"userId" dc:"用户ID"`
	UserCouponId uint64                      `json:"userCouponId" dc:"用户优惠券ID"`
	Status       consts.CouponDistributeType `json:"status" dc:"发放状态:10=待发放,20=已发放,99=发放失败"`
	Message      string                      `json:"message" dc:"状态说明"`
}

// =====================================================
// 优惠券验证相关模型
// =====================================================

// CouponValidateInput 验证优惠券输入
type CouponValidateInput struct {
	UserCouponId uint64           `json:"userCouponId" dc:"用户优惠券ID" v:"required"`
	UserId       uint64           `json:"userId" dc:"用户ID" v:"required"`
	CartItems    []CouponCartItem `json:"cartItems" dc:"购物车商品列表"`
	OrderAmount  float64          `json:"orderAmount" dc:"订单总金额" v:"required|gte:0"`
	ProductCount int              `json:"productCount" dc:"商品总数量" v:"required|gt:0"`
	CategoryIds  []uint64         `json:"categoryIds" dc:"商品分类ID列表"`
}

// CouponCartItem 购物车商品项
type CouponCartItem struct {
	ProductId    uint64  `json:"productId" dc:"商品ID" v:"required"`
	CategoryId   uint64  `json:"categoryId" dc:"分类ID"`
	SkuId        *uint64 `json:"skuId" dc:"SKU ID"`
	Quantity     int     `json:"quantity" dc:"数量" v:"required|gt:0"`
	UnitPrice    float64 `json:"unitPrice" dc:"单价" v:"required|gte:0"`
	TotalPrice   float64 `json:"totalPrice" dc:"小计金额" v:"required|gte:0"`
	ProductName  string  `json:"productName" dc:"商品名称"`
	CategoryName string  `json:"categoryName" dc:"分类名称"`
}

// CouponValidateOutput 验证优惠券输出
type CouponValidateOutput struct {
	IsValid         bool                   `json:"isValid" dc:"是否有效"`
	CouponInfo      *CouponValidationInfo  `json:"couponInfo" dc:"优惠券信息"`
	DiscountAmount  float64                `json:"discountAmount" dc:"优惠金额"`
	ErrorMessage    string                 `json:"errorMessage" dc:"错误信息"`
	ApplicableItems []CouponApplicableItem `json:"applicableItems" dc:"适用商品列表"`
}

// CouponValidationInfo 优惠券验证信息
type CouponValidationInfo struct {
	Id               uint64                    `json:"id" dc:"优惠券ID"`
	Name             string                    `json:"name" dc:"优惠券名称"`
	Type             consts.CouponType         `json:"type" dc:"优惠券类型"`
	DiscountType     consts.CouponDiscountType `json:"discountType" dc:"折扣类型"`
	DiscountValue    float64                   `json:"discountValue" dc:"折扣值"`
	MinAmount        float64                   `json:"minAmount" dc:"最低消费金额"`
	MaxDiscount      float64                   `json:"maxDiscount" dc:"最大优惠金额"`
	UserCouponId     uint64                    `json:"userCouponId" dc:"用户优惠券ID"`
	UserCouponStatus consts.UserCouponStatus   `json:"userCouponStatus" dc:"用户优惠券状态"`
	ExpiresAt        *time.Time                `json:"expiresAt" dc:"过期时间"`
}

// CouponApplicableItem 适用商品项
type CouponApplicableItem struct {
	ProductId      uint64  `json:"productId" dc:"商品ID"`
	ProductName    string  `json:"productName" dc:"商品名称"`
	CategoryId     uint64  `json:"categoryId" dc:"分类ID"`
	CategoryName   string  `json:"categoryName" dc:"分类名称"`
	SkuId          *uint64 `json:"skuId" dc:"SKU ID"`
	SkuName        string  `json:"skuName" dc:"SKU名称"`
	Price          float64 `json:"price" dc:"价格"`
	UnitPrice      float64 `json:"unitPrice" dc:"单价"`
	TotalPrice     float64 `json:"totalPrice" dc:"小计金额"`
	Quantity       int     `json:"quantity" dc:"数量"`
	DiscountAmount float64 `json:"discountAmount" dc:"优惠金额"`
	FinalPrice     float64 `json:"finalPrice" dc:"优惠后价格"`
}

// =====================================================
// 优惠券使用相关模型
// =====================================================

// CouponUseInput 使用优惠券输入
type CouponUseInput struct {
	UserCouponId uint64  `json:"userCouponId" dc:"用户优惠券ID" v:"required"`
	UserId       uint64  `json:"userId" dc:"用户ID" v:"required"`
	OrderId      uint64  `json:"orderId" dc:"订单ID" v:"required"`
	OrderAmount  float64 `json:"orderAmount" dc:"订单金额" v:"required|gte:0"`
	UsedAmount   float64 `json:"usedAmount" dc:"使用金额" v:"required|gte:0"`
}

// CouponUseOutput 使用优惠券输出
type CouponUseOutput struct {
	Success        bool    `json:"success" dc:"使用是否成功"`
	UserCouponId   uint64  `json:"userCouponId" dc:"用户优惠券ID"`
	OrderId        uint64  `json:"orderId" dc:"订单ID"`
	DiscountAmount float64 `json:"discountAmount" dc:"优惠金额"`
	OrderAmount    float64 `json:"orderAmount" dc:"订单金额"`
	FinalAmount    float64 `json:"finalAmount" dc:"最终金额"`
	Message        string  `json:"message" dc:"处理消息"`
}

// =====================================================
// 优惠券统计相关模型
// =====================================================

// CouponUsageStatisticsOutput 优惠券使用统计输出
type CouponUsageStatisticsOutput struct {
	CouponId              uint64     `json:"couponId" dc:"优惠券ID"`
	CouponName            string     `json:"couponName" dc:"优惠券名称"`
	Type                  string     `json:"type" dc:"优惠券类型"`
	TotalDistributed      int        `json:"totalDistributed" dc:"总发放数量"`
	TotalUsed             int        `json:"totalUsed" dc:"总使用数量"`
	TotalExpired          int        `json:"totalExpired" dc:"总过期数量"`
	UsageRate             float64    `json:"usageRate" dc:"使用率"`
	ExpireRate            float64    `json:"expireRate" dc:"过期率"`
	TotalDiscountAmount   float64    `json:"totalDiscountAmount" dc:"总优惠金额"`
	AverageDiscountAmount float64    `json:"averageDiscountAmount" dc:"平均优惠金额"`
	FirstUsedAt           *time.Time `json:"firstUsedAt" dc:"首次使用时间"`
	LastUsedAt            *time.Time `json:"lastUsedAt" dc:"最后使用时间"`
}

// =====================================================
// 优惠券查询相关模型
// =====================================================

// GetUserCouponsInput 获取用户优惠券列表输入
type GetUserCouponsInput struct {
	UserId    uint64                  `json:"userId" dc:"用户ID" v:"required"`
	Status    consts.UserCouponStatus `json:"status" dc:"状态筛选"`
	Type      consts.CouponType       `json:"type" dc:"类型筛选"`
	Page      int                     `json:"page" dc:"页码" v:"required|gt:0"`
	Size      int                     `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	MinAmount float64                 `json:"minAmount" dc:"最低订单金额筛选"`
	Expired   bool                    `json:"expired" dc:"是否包含过期"`
}

// GetUserCouponsOutput 获取用户优惠券列表输出
type GetUserCouponsOutput struct {
	List  []*UserCouponItem `json:"list" dc:"用户优惠券列表"`
	Total int               `json:"total" dc:"总数"`
	Page  int               `json:"page" dc:"当前页"`
	Size  int               `json:"size" dc:"每页数量"`
}

// UserCouponItem 用户优惠券项
type UserCouponItem struct {
	Id                   uint64                    `json:"id" dc:"用户优惠券ID"`
	CouponId             uint64                    `json:"couponId" dc:"优惠券ID"`
	Name                 string                    `json:"name" dc:"优惠券名称"`
	Type                 consts.CouponType         `json:"type" dc:"优惠券类型"`
	DiscountType         consts.CouponDiscountType `json:"discountType" dc:"折扣类型"`
	DiscountValue        float64                   `json:"discountValue" dc:"折扣值"`
	MinAmount            float64                   `json:"minAmount" dc:"最低消费金额"`
	MaxDiscount          float64                   `json:"maxDiscount" dc:"最大优惠金额"`
	Status               consts.UserCouponStatus   `json:"status" dc:"状态"`
	ExpiresAt            *time.Time                `json:"expiresAt" dc:"过期时间"`
	UsedAt               *time.Time                `json:"usedAt" dc:"使用时间"`
	OrderId              *uint64                   `json:"orderId" dc:"使用的订单ID"`
	Description          string                    `json:"description" dc:"优惠券描述"`
	ApplicableProducts   string                    `json:"applicableProducts" dc:"适用商品"`
	ApplicableCategories string                    `json:"applicableCategories" dc:"适用分类"`
	DaysUntilExpiry      int                       `json:"daysUntilExpiry" dc:"距离过期天数"`
	CanUse               bool                      `json:"canUse" dc:"是否可以使用"`
	UsageReason          string                    `json:"usageReason" dc:"不可使用原因"`
}

// =====================================================
// 优惠券分析相关模型
// =====================================================

// CartItemInput 购物车商品项输入
type CartItemInput struct {
	ProductId    uint64  `json:"productId" dc:"商品ID" v:"required"`
	CategoryId   uint64  `json:"categoryId" dc:"分类ID"`
	SkuId        *uint64 `json:"skuId" dc:"SKU ID"`
	Quantity     int     `json:"quantity" dc:"数量" v:"required|gt:0"`
	UnitPrice    float64 `json:"unitPrice" dc:"单价" v:"required|gte:0"`
	Price        float64 `json:"price" dc:"价格" v:"required|gte:0"`
	TotalPrice   float64 `json:"totalPrice" dc:"小计金额" v:"required|gte:0"`
	ProductName  string  `json:"productName" dc:"商品名称"`
	SkuName      string  `json:"skuName" dc:"SKU名称"`
	CategoryName string  `json:"categoryName" dc:"分类名称"`
}

// CouponUsageTrendItem 优惠券使用趋势项
type CouponUsageTrendItem struct {
	Date        string  `json:"date" dc:"日期"`
	UsedCount   int     `json:"usedCount" dc:"使用数量"`
	UsedAmount  float64 `json:"usedAmount" dc:"使用金额"`
	NewUsers    int     `json:"newUsers" dc:"新增用户"`
	ActiveUsers int     `json:"activeUsers" dc:"活跃用户"`
}

// CouponTrendItem 优惠券趋势项
type CouponTrendItem struct {
	Date            string  `json:"date" dc:"日期"`
	DistributeCount int     `json:"distributeCount" dc:"发放数量"`
	UseCount        int     `json:"useCount" dc:"使用数量"`
	ExpireCount     int     `json:"expireCount" dc:"过期数量"`
	UsageRate       float64 `json:"usageRate" dc:"使用率"`
}

// CouponUsageRule 优惠券使用规则
type CouponUsageRule struct {
	MinAmount   float64 `json:"minAmount" dc:"最低消费金额"`
	MaxDiscount float64 `json:"maxDiscount" dc:"最大优惠金额"`
}

// =====================================================
// 优惠券创建相关模型
// =====================================================

// CreateCouponInput 创建优惠券输入
type CreateCouponInput struct {
	Name                 string                    `json:"name" dc:"优惠券名称" v:"required"`
	Type                 consts.CouponType         `json:"type" dc:"优惠券类型" v:"required|in:discount,cash,shipping"`
	DiscountType         consts.CouponDiscountType `json:"discountType" dc:"折扣类型" v:"required|in:percentage,fixed"`
	DiscountValue        float64                   `json:"discountValue" dc:"折扣值" v:"required|gt:0"`
	MinAmount            float64                   `json:"minAmount" dc:"最低消费金额"`
	MaxDiscount          float64                   `json:"maxDiscount" dc:"最大优惠金额"`
	UsageLimit           int                       `json:"usageLimit" dc:"总使用次数限制"`
	UserLimit            int                       `json:"userLimit" dc:"每用户使用次数限制"`
	Description          string                    `json:"description" dc:"优惠券描述"`
	ApplicableProducts   []uint64                  `json:"applicableProducts" dc:"适用商品ID列表"`
	ApplicableCategories []uint64                  `json:"applicableCategories" dc:"适用分类ID列表"`
	ValidFrom            *time.Time                `json:"validFrom" dc:"有效开始时间"`
	ValidTo              *time.Time                `json:"validTo" dc:"有效结束时间"`
	ValidDays            int                       `json:"validDays" dc:"有效天数（发放后计算）"`
	IsPublic             bool                      `json:"isPublic" dc:"是否公开发放"`
	AutoDistribute       bool                      `json:"autoDistribute" dc:"是否自动发放"`
}

// CreateCouponOutput 创建优惠券输出
type CreateCouponOutput struct {
	CouponId uint64 `json:"couponId" dc:"优惠券ID"`
	Success  bool   `json:"success" dc:"创建是否成功"`
	Message  string `json:"message" dc:"处理消息"`
}

// =====================================================
// 优惠券更新相关模型
// =====================================================

// UpdateCouponInput 更新优惠券输入
type UpdateCouponInput struct {
	Id                   uint64               `json:"id" dc:"优惠券ID" v:"required"`
	Name                 *string              `json:"name" dc:"优惠券名称"`
	Description          *string              `json:"description" dc:"优惠券描述"`
	DiscountValue        *float64             `json:"discountValue" dc:"折扣值"`
	MinAmount            *float64             `json:"minAmount" dc:"最低消费金额"`
	MaxDiscount          *float64             `json:"maxDiscount" dc:"最大优惠金额"`
	UsageLimit           *int                 `json:"usageLimit" dc:"总使用次数限制"`
	UserLimit            *int                 `json:"userLimit" dc:"每用户使用次数限制"`
	ApplicableProducts   []uint64             `json:"applicableProducts" dc:"适用商品ID列表"`
	ApplicableCategories []uint64             `json:"applicableCategories" dc:"适用分类ID列表"`
	ValidFrom            *time.Time           `json:"validFrom" dc:"有效开始时间"`
	ValidTo              *time.Time           `json:"validTo" dc:"有效结束时间"`
	Status               *consts.CouponStatus `json:"status" dc:"状态"`
}

// UpdateCouponOutput 更新优惠券输出
type UpdateCouponOutput struct {
	Success bool   `json:"success" dc:"更新是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// =====================================================
// 优惠券删除相关模型
// =====================================================

// DeleteCouponInput 删除优惠券输入
type DeleteCouponInput struct {
	Id uint64 `json:"id" dc:"优惠券ID" v:"required"`
}

// DeleteCouponOutput 删除优惠券输出
type DeleteCouponOutput struct {
	Success bool   `json:"success" dc:"删除是否成功"`
	Message string `json:"message" dc:"处理消息"`
}
