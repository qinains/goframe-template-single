package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// AddCartItemReq 添加购物车商品请求
	AddCartItemReq struct {
		g.Meta `method:"post" path:"/cart/item" summary:"添加购物车商品" tags:"购物车系统"`

		UserId       uint64  `json:"userId" dc:"用户ID" v:"required"`
		ProductId    uint64  `json:"productId" dc:"产品ID" v:"required"`
		SkuId        *uint64 `json:"skuId" dc:"SKU ID"`
		Quantity     int     `json:"quantity" dc:"数量" v:"required|min:1"`
		BusinessType string  `json:"businessType" dc:"业务类型" v:"required|in:physical,digital,virtual"`
		Notes        string  `json:"notes" dc:"备注"`
	}

	// AddCartItemRes 添加购物车商品响应
	AddCartItemRes struct {
		CartItemId uint64 `json:"cartItemId" dc:"购物车商品ID"`
		Success    bool   `json:"success" dc:"是否成功"`
		Message    string `json:"message" dc:"响应消息"`
	}

	// GetCartReq 获取购物车请求
	GetCartReq struct {
		g.Meta `method:"get" path:"/cart" summary:"获取购物车" tags:"购物车系统"`

		UserId       uint64 `json:"userId" dc:"用户ID" v:"required"`
		BusinessType string `json:"businessType" dc:"业务类型过滤"`
	}

	// CartItemRes 购物车商品响应
	CartItemRes struct {
		Id             uint64    `json:"id" dc:"购物车商品ID"`
		UserId         uint64    `json:"userId" dc:"用户ID"`
		ProductId      uint64    `json:"productId" dc:"产品ID"`
		SkuId          *uint64   `json:"skuId" dc:"SKU ID"`
		Quantity       int       `json:"quantity" dc:"数量"`
		UnitPrice      float64   `json:"unitPrice" dc:"单价"`
		TotalPrice     float64   `json:"totalPrice" dc:"小计"`
		DiscountAmount float64   `json:"discountAmount" dc:"优惠金额"`
		FinalPrice     float64   `json:"finalPrice" dc:"最终价格"`
		BusinessType   string    `json:"businessType" dc:"业务类型"`
		Notes          string    `json:"notes" dc:"备注"`
		IsValid        bool      `json:"isValid" dc:"是否有效"`
		InvalidReason  string    `json:"invalidReason" dc:"无效原因"`
		Selected       bool      `json:"selected" dc:"是否选中"`
		CreatedAt      time.Time `json:"createdAt" dc:"创建时间"`
		UpdatedAt      time.Time `json:"updatedAt" dc:"更新时间"`

		// 产品信息
		ProductInfo *ProductInfo `json:"productInfo" dc:"产品信息"`
		SkuInfo     *SkuInfo     `json:"skuInfo" dc:"SKU信息"`
	}

	// ProductInfo 产品信息
	ProductInfo struct {
		Id               uint64  `json:"id" dc:"产品ID"`
		Name             string  `json:"name" dc:"产品名称"`
		Description      string  `json:"description" dc:"产品描述"`
		Image            string  `json:"image" dc:"产品图片"`
		BasePrice        float64 `json:"basePrice" dc:"基础价格"`
		OriginalPrice    float64 `json:"originalPrice" dc:"原价"`
		StockQuantity    int     `json:"stockQuantity" dc:"库存数量"`
		Status           string  `json:"status" dc:"产品状态"`
		RequiresShipping bool    `json:"requiresShipping" dc:"是否需要物流"`
		CategoryName     string  `json:"categoryName" dc:"产品分类"`
		Brand            string  `json:"brand" dc:"品牌"`
	}

	// SkuInfo SKU信息
	SkuInfo struct {
		Id            uint64  `json:"id" dc:"SKU ID"`
		SkuCode       string  `json:"skuCode" dc:"SKU编码"`
		SpecSelection string  `json:"specSelection" dc:"规格选择"`
		BasePrice     float64 `json:"basePrice" dc:"基础价格"`
		StockQuantity int     `json:"stockQuantity" dc:"库存数量"`
		Image         string  `json:"image" dc:"SKU图片"`
		Status        string  `json:"status" dc:"SKU状态"`
	}

	// GetCartRes 获取购物车响应
	GetCartRes struct {
		UserId           uint64        `json:"userId" dc:"用户ID"`
		Items            []CartItemRes `json:"items" dc:"购物车商品列表"`
		ItemCount        int           `json:"itemCount" dc:"商品种类数量"`
		TotalQuantity    int           `json:"totalQuantity" dc:"商品总数量"`
		Subtotal         float64       `json:"subtotal" dc:"商品小计"`
		DiscountAmount   float64       `json:"discountAmount" dc:"优惠金额"`
		ShippingFee      float64       `json:"shippingFee" dc:"运费"`
		TotalAmount      float64       `json:"totalAmount" dc:"总金额"`
		ValidItemCount   int           `json:"validItemCount" dc:"有效商品数量"`
		InvalidItemCount int           `json:"invalidItemCount" dc:"无效商品数量"`
		SelectedCount    int           `json:"selectedCount" dc:"选中商品数量"`
		SelectedAmount   float64       `json:"selectedAmount" dc:"选中商品金额"`
		UpdatedAt        time.Time     `json:"updatedAt" dc:"更新时间"`
	}

	// UpdateCartItemReq 更新购物车商品请求
	UpdateCartItemReq struct {
		g.Meta `method:"put" path:"/cart/item/{id}" summary:"更新购物车商品" tags:"购物车系统"`

		Id       uint64 `path:"id" json:"id" dc:"购物车商品ID" v:"required"`
		UserId   uint64 `json:"userId" dc:"用户ID" v:"required"`
		Quantity *int   `json:"quantity" dc:"数量" v:"omitempty|min:1"`
		Notes    string `json:"notes" dc:"备注"`
		Selected *bool  `json:"selected" dc:"是否选中"`
	}

	// UpdateCartItemRes 更新购物车商品响应
	UpdateCartItemRes struct {
		Success bool   `json:"success" dc:"是否成功"`
		Message string `json:"message" dc:"响应消息"`
	}

	// RemoveCartItemReq 移除购物车商品请求
	RemoveCartItemReq struct {
		g.Meta `method:"delete" path:"/cart/item/{id}" summary:"移除购物车商品" tags:"购物车系统"`

		Id     uint64 `path:"id" json:"id" dc:"购物车商品ID" v:"required"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// RemoveCartItemRes 移除购物车商品响应
	RemoveCartItemRes struct {
		Success bool   `json:"success" dc:"是否成功"`
		Message string `json:"message" dc:"响应消息"`
	}

	// BatchUpdateCartReq 批量更新购物车请求
	BatchUpdateCartReq struct {
		g.Meta `method:"put" path:"/cart/batch" summary:"批量更新购物车" tags:"购物车系统"`

		UserId uint64               `json:"userId" dc:"用户ID" v:"required"`
		Items  []BatchUpdateItemReq `json:"items" dc:"更新商品列表" v:"required"`
	}

	// BatchUpdateItemReq 批量更新商品请求
	BatchUpdateItemReq struct {
		Id       uint64 `json:"id" dc:"购物车商品ID" v:"required"`
		Quantity *int   `json:"quantity" dc:"数量" v:"omitempty|min:1"`
		Selected *bool  `json:"selected" dc:"是否选中"`
	}

	// BatchUpdateCartRes 批量更新购物车响应
	BatchUpdateCartRes struct {
		Success      bool                   `json:"success" dc:"是否成功"`
		UpdatedItems []BatchUpdateResultRes `json:"updatedItems" dc:"更新结果"`
		FailedItems  []BatchUpdateResultRes `json:"failedItems" dc:"失败结果"`
		Message      string                 `json:"message" dc:"响应消息"`
	}

	// BatchUpdateResultRes 批量更新结果
	BatchUpdateResultRes struct {
		Id      uint64 `json:"id" dc:"购物车商品ID"`
		Success bool   `json:"success" dc:"是否成功"`
		Message string `json:"message" dc:"消息"`
	}

	// ClearCartReq 清空购物车请求
	ClearCartReq struct {
		g.Meta `method:"delete" path:"/cart" summary:"清空购物车" tags:"购物车系统"`

		UserId       uint64 `json:"userId" dc:"用户ID" v:"required"`
		BusinessType string `json:"businessType" dc:"业务类型过滤"`
	}

	// ClearCartRes 清空购物车响应
	ClearCartRes struct {
		Success      bool   `json:"success" dc:"是否成功"`
		ClearedCount int    `json:"clearedCount" dc:"清空商品数量"`
		Message      string `json:"message" dc:"响应消息"`
	}

	// CartCalculateReq 购物车金额计算请求
	CartCalculateReq struct {
		g.Meta `method:"post" path:"/cart/calculate" summary:"购物车金额计算" tags:"购物车系统"`

		UserId       uint64                `json:"userId" dc:"用户ID" v:"required"`
		ItemIds      []uint64              `json:"itemIds" dc:"指定商品ID列表"`
		CouponCode   string                `json:"couponCode" dc:"优惠券代码"`
		ShippingInfo *CalculateShippingReq `json:"shippingInfo" dc:"配送信息"`
	}

	// CalculateShippingReq 配送信息计算请求
	CalculateShippingReq struct {
		Province string `json:"province" dc:"省份"`
		City     string `json:"city" dc:"城市"`
		District string `json:"district" dc:"区县"`
	}

	// CartCalculateRes 购物车金额计算响应
	CartCalculateRes struct {
		Items              []CalculateItemRes `json:"items" dc:"商品计算结果"`
		Subtotal           float64            `json:"subtotal" dc:"商品小计"`
		DiscountAmount     float64            `json:"discountAmount" dc:"优惠金额"`
		CouponDiscount     float64            `json:"couponDiscount" dc:"优惠券折扣"`
		ShippingFee        float64            `json:"shippingFee" dc:"运费"`
		TotalAmount        float64            `json:"totalAmount" dc:"总金额"`
		SavedAmount        float64            `json:"savedAmount" dc:"节省金额"`
		FreeShipping       bool               `json:"freeShipping" dc:"是否免运费"`
		FreeShippingAmount float64            `json:"freeShippingAmount" dc:"免运费门槛"`
	}

	// CalculateItemRes 商品计算结果
	CalculateItemRes struct {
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

	// CartStatisticsReq 购物车统计请求
	CartStatisticsReq struct {
		g.Meta `method:"get" path:"/cart/statistics" summary:"购物车统计" tags:"购物车系统"`

		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// CartStatisticsRes 购物车统计响应
	CartStatisticsRes struct {
		TotalItems     int        `json:"totalItems" dc:"总商品数"`
		TotalQuantity  int        `json:"totalQuantity" dc:"总数量"`
		TotalAmount    float64    `json:"totalAmount" dc:"总金额"`
		ValidItems     int        `json:"validItems" dc:"有效商品数"`
		ValidAmount    float64    `json:"validAmount" dc:"有效金额"`
		InvalidItems   int        `json:"invalidItems" dc:"无效商品数"`
		SelectedItems  int        `json:"selectedItems" dc:"选中商品数"`
		SelectedAmount float64    `json:"selectedAmount" dc:"选中金额"`
		PhysicalItems  int        `json:"physicalItems" dc:"实物商品数"`
		DigitalItems   int        `json:"digitalItems" dc:"数字商品数"`
		VirtualItems   int        `json:"virtualItems" dc:"虚拟商品数"`
		LastUpdatedAt  *time.Time `json:"lastUpdatedAt" dc:"最后更新时间"`
	}

	// MoveToFavoritesReq 移动到收藏请求
	MoveToFavoritesReq struct {
		g.Meta `method:"post" path:"cart/item/{id}/favorites" summary:"移动到收藏" tags:"购物车系统"`

		Id     uint64 `path:"id" json:"id" dc:"购物车商品ID" v:"required"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// MoveToFavoritesRes 移动到收藏响应
	MoveToFavoritesRes struct {
		Success    bool   `json:"success" dc:"是否成功"`
		FavoriteId uint64 `json:"favoriteId" dc:"收藏ID"`
		Message    string `json:"message" dc:"响应消息"`
	}

	// MergeCartReq 合并购物车请求
	MergeCartReq struct {
		g.Meta `method:"post" path:"cart/merge" summary:"合并购物车" tags:"购物车系统"`

		UserId     uint64             `json:"userId" dc:"用户ID" v:"required"`
		GuestItems []GuestCartItemReq `json:"guestItems" dc:"游客购物车商品" v:"required"`
	}

	// GuestCartItemReq 游客购物车商品
	GuestCartItemReq struct {
		ProductId uint64     `json:"productId" dc:"产品ID" v:"required"`
		SkuId     *uint64    `json:"skuId" dc:"SKU ID"`
		Quantity  int        `json:"quantity" dc:"数量" v:"required|min:1"`
		UnitPrice float64    `json:"unitPrice" dc:"单价" v:"required|min:0"`
		AddedAt   *time.Time `json:"addedAt" dc:"添加时间"`
	}

	// MergeCartRes 合并购物车响应
	MergeCartRes struct {
		Success      bool     `json:"success" dc:"是否成功"`
		AddedItems   []uint64 `json:"addedItems" dc:"新增商品ID"`
		UpdatedItems []uint64 `json:"updatedItems" dc:"更新商品ID"`
		FailedItems  []uint64 `json:"failedItems" dc:"失败商品ID"`
		TotalItems   int      `json:"totalItems" dc:"合并后总商品数"`
		Message      string   `json:"message" dc:"响应消息"`
	}

	// CartSyncReq 同步购物车请求
	CartSyncReq struct {
		g.Meta `method:"post" path:"cart/sync" summary:"同步购物车" tags:"购物车系统"`

		UserId uint64            `json:"userId" dc:"用户ID" v:"required"`
		Items  []CartSyncItemReq `json:"items" dc:"同步商品列表" v:"required"`
	}

	// CartSyncItemReq 同步购物车商品
	CartSyncItemReq struct {
		ProductId uint64  `json:"productId" dc:"产品ID" v:"required"`
		SkuId     *uint64 `json:"skuId" dc:"SKU ID"`
		Quantity  int     `json:"quantity" dc:"数量" v:"required|min:1"`
		Action    string  `json:"action" dc:"操作类型" v:"required|in:add,update,remove"`
	}

	// CartSyncRes 同步购物车响应
	CartSyncRes struct {
		Success       bool       `json:"success" dc:"是否成功"`
		ConflictItems []uint64   `json:"conflictItems" dc:"冲突商品ID"`
		Cart          GetCartRes `json:"cart" dc:"同步后的购物车"`
		Message       string     `json:"message" dc:"响应消息"`
	}
)
