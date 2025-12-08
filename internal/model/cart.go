package model

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// CartAddInput 添加商品到购物车输入
type CartAddInput struct {
	g.Meta    `doc:"添加商品到购物车"`
	UserId    uint64  `json:"userId" dc:"用户ID" v:"required"`
	ProductId uint64  `json:"productId" dc:"产品ID" v:"required"`
	SkuId     *uint64 `json:"skuId" dc:"SKU ID，多规格商品时必传"`
	Quantity  int     `json:"quantity" dc:"数量" v:"required|min:1"`
}

// CartUpdateInput 更新购物车商品数量输入
type CartUpdateInput struct {
	g.Meta   `doc:"更新购物车商品数量"`
	Id       uint64 `json:"id" dc:"购物车商品ID" v:"required"`
	UserId   uint64 `json:"userId" dc:"用户ID" v:"required"`
	Quantity *int   `json:"quantity" dc:"数量" v:"omitempty|min:1"`
	Notes    string `json:"notes" dc:"备注"`
	Selected *bool  `json:"selected" dc:"是否选中"`
}

// CartUpdateOutput 更新购物车商品输出
type CartUpdateOutput struct {
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"响应消息"`
}

// CartRemoveInput 移除购物车商品输入
type CartRemoveInput struct {
	g.Meta `doc:"移除购物车商品"`
	Id     uint64 `json:"id" dc:"购物车商品ID" v:"required"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// CartRemoveOutput 移除购物车商品输出
type CartRemoveOutput struct {
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"响应消息"`
}

// CartClearInput 清空购物车输入
type CartClearInput struct {
	g.Meta       `doc:"清空购物车"`
	UserId       uint64 `json:"userId" dc:"用户ID" v:"required"`
	BusinessType string `json:"businessType" dc:"业务类型过滤"`
}

// CartClearOutput 清空购物车输出
type CartClearOutput struct {
	Success      bool   `json:"success" dc:"是否成功"`
	ClearedCount int    `json:"clearedCount" dc:"清空商品数量"`
	Message      string `json:"message" dc:"响应消息"`
}

// CartListInput 获取购物车列表输入
type CartListInput struct {
	g.Meta `doc:"获取购物车列表"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// CartItemOutput 购物车商品输出
type CartItemOutput struct {
	Id         uint64         `json:"id" dc:"购物车商品ID"`
	ProductId  uint64         `json:"productId" dc:"产品ID"`
	SkuId      *uint64        `json:"skuId" dc:"SKU ID"`
	Quantity   int            `json:"quantity" dc:"数量"`
	Product    *ProductOutput `json:"product" dc:"产品信息"`
	Sku        *SkuOutput     `json:"sku" dc:"SKU信息"`
	Subtotal   float64        `json:"subtotal" dc:"小计"`
	IsValid    bool           `json:"isValid" dc:"是否有效"`
	InvalidMsg string         `json:"invalidMsg" dc:"无效原因"`
	CreatedAt  time.Time      `json:"createdAt" dc:"创建时间"`
	UpdatedAt  time.Time      `json:"updatedAt" dc:"更新时间"`
}

// CartListOutput 购物车列表输出
type CartListOutput struct {
	Items         []*CartItemOutput `json:"items" dc:"购物车商品列表"`
	TotalItems    int               `json:"totalItems" dc:"商品种类数"`
	TotalQuantity int               `json:"totalQuantity" dc:"商品总数量"`
	Subtotal      float64           `json:"subtotal" dc:"商品小计"`
	TotalAmount   float64           `json:"totalAmount" dc:"总金额"`
}

// CartCheckInput 检查购物车输入
type CartCheckInput struct {
	g.Meta  `doc:"检查购物车"`
	UserId  uint64   `json:"userId" dc:"用户ID" v:"required"`
	ItemIds []uint64 `json:"itemIds" dc:"选中的购物车商品ID列表"`
}

// CartCheckOutput 检查购物车输出
type CartCheckOutput struct {
	ValidItems   []*CartItemOutput `json:"validItems" dc:"有效商品"`
	InvalidItems []*CartItemOutput `json:"invalidItems" dc:"无效商品"`
	CanCheckout  bool              `json:"canCheckout" dc:"是否可以结算"`
	TotalAmount  float64           `json:"totalAmount" dc:"结算总金额"`
	ErrorMessage string            `json:"errorMessage" dc:"错误信息"`
}

// SkuOutput SKU信息输出
type SkuOutput struct {
	Id             uint64                 `json:"id" dc:"SKU ID"`
	Name           string                 `json:"name" dc:"SKU名称"`
	Price          float64                `json:"price" dc:"价格"`
	OriginalPrice  float64                `json:"originalPrice" dc:"原价"`
	StockQuantity  int                    `json:"stockQuantity" dc:"库存数量"`
	Specifications map[string]interface{} `json:"specifications" dc:"规格信息"`
	ImageUrl       string                 `json:"imageUrl" dc:"图片URL"`
	Weight         *float64               `json:"weight" dc:"重量"`
	Status         int                    `json:"status" dc:"状态"`
	CreatedAt      time.Time              `json:"createdAt" dc:"创建时间"`
	UpdatedAt      time.Time              `json:"updatedAt" dc:"更新时间"`
}

// BatchUpdateCartInput 批量更新购物车输入
type BatchUpdateCartInput struct {
	g.Meta `doc:"批量更新购物车"`
	UserId uint64                     `json:"userId" dc:"用户ID" v:"required"`
	Items  []BatchUpdateCartItemInput `json:"items" dc:"更新商品列表" v:"required"`
}

// BatchUpdateCartItemInput 批量更新商品输入
type BatchUpdateCartItemInput struct {
	Id       uint64 `json:"id" dc:"购物车商品ID" v:"required"`
	Quantity *int   `json:"quantity" dc:"数量" v:"omitempty|min:1"`
	Selected *bool  `json:"selected" dc:"是否选中"`
}

// BatchUpdateCartOutput 批量更新购物车输出
type BatchUpdateCartOutput struct {
	Success      bool                       `json:"success" dc:"是否成功"`
	UpdatedItems []BatchUpdateCartResultRes `json:"updatedItems" dc:"更新结果"`
	FailedItems  []BatchUpdateCartResultRes `json:"failedItems" dc:"失败结果"`
	Message      string                     `json:"message" dc:"响应消息"`
}

// BatchUpdateCartResultRes 批量更新结果
type BatchUpdateCartResultRes struct {
	Id      uint64 `json:"id" dc:"购物车商品ID"`
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"消息"`
}

// CartStatisticsInput 购物车统计输入
type CartStatisticsInput struct {
	g.Meta `doc:"购物车统计"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// CartStatisticsOutput 购物车统计输出
type CartStatisticsOutput struct {
	TotalItems     int     `json:"totalItems" dc:"总商品数"`
	TotalQuantity  int     `json:"totalQuantity" dc:"总数量"`
	TotalAmount    float64 `json:"totalAmount" dc:"总金额"`
	ValidItems     int     `json:"validItems" dc:"有效商品数"`
	ValidAmount    float64 `json:"validAmount" dc:"有效金额"`
	InvalidItems   int     `json:"invalidItems" dc:"无效商品数"`
	SelectedItems  int     `json:"selectedItems" dc:"选中商品数"`
	SelectedAmount float64 `json:"selectedAmount" dc:"选中金额"`
	PhysicalItems  int     `json:"physicalItems" dc:"实物商品数"`
	DigitalItems   int     `json:"digitalItems" dc:"数字商品数"`
	VirtualItems   int     `json:"virtualItems" dc:"虚拟商品数"`
	LastUpdated    string  `json:"lastUpdated" dc:"最后更新时间"`
}

// CartCleanupInput 清理失效购物车商品输入
type CartCleanupInput struct {
	g.Meta   `doc:"清理失效购物车商品"`
	UserId   uint64 `json:"userId" dc:"用户ID" v:"required"`
	ForceAll bool   `json:"forceAll" dc:"是否强制清理所有商品"`
}

// CartCleanupOutput 清理失效购物车商品输出
type CartCleanupOutput struct {
	CleanedCount int     `json:"cleanedCount" dc:"清理的商品数量"`
	RefundAmount float64 `json:"refundAmount" dc:"退款金额"`
	Message      string  `json:"message" dc:"清理结果信息"`
}

// CartSelectInput 选择购物车商品输入
type CartSelectInput struct {
	g.Meta  `doc:"选择购物车商品"`
	UserId  uint64   `json:"userId" dc:"用户ID" v:"required"`
	ItemIds []uint64 `json:"itemIds" dc:"购物车商品ID列表"`
	Select  bool     `json:"select" dc:"是否选中"`
}

// CartSaveToWishlistInput 保存到收藏夹输入
type CartSaveToWishlistInput struct {
	g.Meta `doc:"保存到收藏夹"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	ItemId uint64 `json:"itemId" dc:"购物车商品ID" v:"required"`
}

// CartMergeGuestCartInput 合并游客购物车输入
type CartMergeGuestCartInput struct {
	g.Meta     `doc:"合并游客购物车"`
	UserId     uint64                     `json:"userId" dc:"用户ID" v:"required"`
	SessionId  string                     `json:"sessionId" dc:"会话ID" v:"required"`
	GuestItems []*CartMergeGuestItemInput `json:"guestItems" dc:"游客购物车商品"`
}

// CartMergeGuestCartOutput 合并游客购物车输出
type CartMergeGuestCartOutput struct {
	MergeCount  int             `json:"mergeCount" dc:"合并的商品数量"`
	UpdateCount int             `json:"updateCount" dc:"更新的商品数量"`
	CartList    *CartListOutput `json:"cartList" dc:"合并后的购物车列表"`
	Message     string          `json:"message" dc:"合并结果信息"`
}

// CartItemOutputExtended 扩展的购物车商品输出
type CartItemOutputExtended struct {
	*CartItemOutput
	Selected     bool   `json:"selected" dc:"是否选中"`
	BusinessType string `json:"businessType" dc:"业务类型"`
	CategoryName string `json:"categoryName" dc:"分类名称"`
}

// MoveToFavoritesInput 移动到收藏夹输入
type MoveToFavoritesInput struct {
	g.Meta `doc:"移动到收藏夹"`
	Id     uint64 `json:"id" dc:"购物车商品ID" v:"required"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// MoveToFavoritesOutput 移动到收藏夹输出
type MoveToFavoritesOutput struct {
	Success    bool   `json:"success" dc:"是否成功"`
	FavoriteId uint64 `json:"favoriteId" dc:"收藏ID"`
	Message    string `json:"message" dc:"响应消息"`
}

// CartCalculateInput 购物车金额计算输入
type CartCalculateInput struct {
	g.Meta       `doc:"购物车金额计算"`
	UserId       uint64                  `json:"userId" dc:"用户ID" v:"required"`
	ItemIds      []uint64                `json:"itemIds" dc:"指定商品ID列表"`
	CouponCode   string                  `json:"couponCode" dc:"优惠券代码"`
	ShippingInfo *CalculateShippingInput `json:"shippingInfo" dc:"配送信息"`
}

// CalculateShippingInput 配送信息计算输入
type CalculateShippingInput struct {
	Province string `json:"province" dc:"省份"`
	City     string `json:"city" dc:"城市"`
	District string `json:"district" dc:"区县"`
}

// CartCalculateOutput 购物车金额计算输出
type CartCalculateOutput struct {
	Items              []CalculateItemOutput `json:"items" dc:"商品计算结果"`
	Subtotal           float64               `json:"subtotal" dc:"商品小计"`
	DiscountAmount     float64               `json:"discountAmount" dc:"优惠金额"`
	CouponDiscount     float64               `json:"couponDiscount" dc:"优惠券折扣"`
	ShippingFee        float64               `json:"shippingFee" dc:"运费"`
	TotalAmount        float64               `json:"totalAmount" dc:"总金额"`
	SavedAmount        float64               `json:"savedAmount" dc:"节省金额"`
	FreeShipping       bool                  `json:"freeShipping" dc:"是否免运费"`
	FreeShippingAmount float64               `json:"freeShippingAmount" dc:"免运费门槛"`
}

// CalculateItemOutput 商品计算结果输出
type CalculateItemOutput struct {
	Id             uint64  `json:"id" dc:"购物车商品ID"`
	ProductId      uint64  `json:"productId" dc:"产品ID"`
	ProductName    string  `json:"productName" dc:"产品名称"`
	ProductImage   string  `json:"productImage" dc:"产品图片"`
	Quantity       int     `json:"quantity" dc:"数量"`
	UnitPrice      float64 `json:"unitPrice" dc:"单价"`
	OriginalPrice  float64 `json:"originalPrice" dc:"原价"`
	TotalPrice     float64 `json:"totalPrice" dc:"小计"`
	DiscountAmount float64 `json:"discountAmount" dc:"优惠金额"`
	FinalPrice     float64 `json:"finalPrice" dc:"最终价格"`
	IsValid        bool    `json:"isValid" dc:"是否有效"`
	InvalidReason  string  `json:"invalidReason" dc:"无效原因"`
}

// CartMergeInput 合并购物车输入
type CartMergeInput struct {
	g.Meta     `doc:"合并购物车"`
	UserId     uint64                    `json:"userId" dc:"用户ID" v:"required"`
	GuestItems []CartMergeGuestItemInput `json:"guestItems" dc:"游客购物车商品" v:"required"`
}

// CartMergeGuestItemInput 游客购物车商品输入
type CartMergeGuestItemInput struct {
	ProductId uint64     `json:"productId" dc:"产品ID" v:"required"`
	SkuId     *uint64    `json:"skuId" dc:"SKU ID"`
	Quantity  int        `json:"quantity" dc:"数量" v:"required|min:1"`
	UnitPrice float64    `json:"unitPrice" dc:"单价" v:"required|min:0"`
	AddedAt   *time.Time `json:"addedAt" dc:"添加时间"`
}

// CartMergeOutput 合并购物车输出
type CartMergeOutput struct {
	Success      bool            `json:"success" dc:"是否成功"`
	AddedItems   []uint64        `json:"addedItems" dc:"新增商品ID"`
	UpdatedItems []uint64        `json:"updatedItems" dc:"更新商品ID"`
	FailedItems  []uint64        `json:"failedItems" dc:"失败商品ID"`
	TotalItems   int             `json:"totalItems" dc:"合并后总商品数"`
	Message      string          `json:"message" dc:"响应消息"`
	Cart         *CartListOutput `json:"cart" dc:"合并后的购物车"`
}

// CartSyncInput 同步购物车输入
type CartSyncInput struct {
	g.Meta `doc:"同步购物车"`
	UserId uint64              `json:"userId" dc:"用户ID" v:"required"`
	Items  []CartSyncItemInput `json:"items" dc:"同步商品列表" v:"required"`
}

// CartSyncItemInput 同步购物车商品
type CartSyncItemInput struct {
	ProductId uint64  `json:"productId" dc:"产品ID" v:"required"`
	SkuId     *uint64 `json:"skuId" dc:"SKU ID"`
	Quantity  int     `json:"quantity" dc:"数量" v:"required|min:1"`
	Action    string  `json:"action" dc:"操作类型" v:"required|in:add,update,remove"`
}

// CartSyncOutput 同步购物车输出
type CartSyncOutput struct {
	Success       bool            `json:"success" dc:"是否成功"`
	ConflictItems []uint64        `json:"conflictItems" dc:"冲突商品ID"`
	Cart          *CartListOutput `json:"cart" dc:"同步后的购物车"`
	Message       string          `json:"message" dc:"响应消息"`
}
