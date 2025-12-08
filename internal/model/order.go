package model

import (
	"goframe-template-single/internal/consts"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// OrderCreateInput 创建订单输入
type OrderCreateInput struct {
	g.Meta        `doc:"创建订单"`
	UserId        uint64              `json:"userId" dc:"用户ID" v:"required"`
	ItemIds       []uint64            `json:"itemIds" dc:"购物车商品ID列表" v:"required"`
	ShippingInfo  *OrderShippingInput `json:"shippingInfo" dc:"收货信息"`
	PaymentMethod string              `json:"paymentMethod" dc:"支付方式" v:"required|in:wechat,alipay,stripe"`
	CouponCode    string              `json:"couponCode" dc:"优惠券代码"`
	Remark        string              `json:"remark" dc:"订单备注"`
}

// OrderCreateItemInput 创建订单商品输入
type OrderCreateItemInput struct {
	ProductId uint64  `json:"productId" dc:"产品ID" v:"required"`
	SkuId     *uint64 `json:"skuId" dc:"SKU ID"`
	Quantity  int     `json:"quantity" dc:"数量" v:"required|min:1"`
}

// OrderShippingInput 订单收货信息输入
type OrderShippingInput struct {
	ReceiverName  string `json:"receiverName" dc:"收货人姓名" v:"required"`
	ReceiverPhone string `json:"receiverPhone" dc:"收货人电话" v:"required"`
	Province      string `json:"province" dc:"省份" v:"required"`
	City          string `json:"city" dc:"城市" v:"required"`
	District      string `json:"district" dc:"区县" v:"required"`
	Address       string `json:"address" dc:"详细地址" v:"required"`
	ZipCode       string `json:"zipCode" dc:"邮政编码"`
}

// OrderGetInput 获取订单输入
type OrderGetInput struct {
	g.Meta `doc:"获取订单"`
	Id     uint64 `json:"id" dc:"订单ID" v:"required"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// OrderListInput 获取订单列表输入
type OrderListInput struct {
	g.Meta `doc:"获取订单列表"`
	UserId uint64             `json:"userId" dc:"用户ID" v:"required"`
	Page   int                `json:"page" dc:"页码" v:"min:1"`
	Size   int                `json:"size" dc:"每页数量" v:"min:1|max:100"`
	Status consts.OrderStatus `json:"status" dc:"订单状态"`
}

// OrderUpdateInput 更新订单输入
type OrderUpdateInput struct {
	g.Meta        `doc:"更新订单"`
	Id            uint64 `json:"id" dc:"订单ID" v:"required"`
	UserId        uint64 `json:"userId" dc:"用户ID" v:"required"`
	ReceiverName  string `json:"receiverName" dc:"收货人姓名"`
	ReceiverPhone string `json:"receiverPhone" dc:"收货人电话"`
	Province      string `json:"province" dc:"省份"`
	City          string `json:"city" dc:"城市"`
	District      string `json:"district" dc:"区县"`
	Address       string `json:"address" dc:"详细地址"`
	ZipCode       string `json:"zipCode" dc:"邮政编码"`
	Remark        string `json:"remark" dc:"订单备注"`
}

// OrderCancelInput 取消订单输入
type OrderCancelInput struct {
	g.Meta `doc:"取消订单"`
	Id     uint64 `json:"id" dc:"订单ID" v:"required"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	Reason string `json:"reason" dc:"取消原因"`
}

// OrderConfirmInput 确认收货输入
type OrderConfirmInput struct {
	g.Meta `doc:"确认收货"`
	Id     uint64 `json:"id" dc:"订单ID" v:"required"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// OrderCalculateInput 订单金额计算输入
type OrderCalculateInput struct {
	g.Meta       `doc:"订单金额计算"`
	UserId       uint64                  `json:"userId" dc:"用户ID" v:"required"`
	Items        []*OrderCreateItemInput `json:"items" dc:"订单商品列表" v:"required"`
	ShippingInfo *OrderShippingInput     `json:"shippingInfo" dc:"收货信息"`
	CouponCode   string                  `json:"couponCode" dc:"优惠券代码"`
}

// OrderItemOutput 订单商品输出
type OrderItemOutput struct {
	Id               uint64  `json:"id" dc:"订单商品ID"`
	OrderId          uint64  `json:"orderId" dc:"订单ID"`
	ProductId        uint64  `json:"productId" dc:"产品ID"`
	SkuId            *uint64 `json:"skuId" dc:"SKU ID"`
	ProductName      string  `json:"productName" dc:"产品名称"`
	SkuName          string  `json:"skuName" dc:"SKU名称"`
	ProductImage     string  `json:"productImage" dc:"产品图片"`
	SpecSelection    string  `json:"specSelection" dc:"选择的规格"`
	Quantity         int     `json:"quantity" dc:"数量"`
	UnitPrice        float64 `json:"unitPrice" dc:"单价"`
	TotalPrice       float64 `json:"totalPrice" dc:"小计"`
	BusinessType     string  `json:"businessType" dc:"业务类型"`
	RequiresShipping bool    `json:"requiresShipping" dc:"是否需要物流"`
}

// OrderShippingOutput 订单物流信息输出
type OrderShippingOutput struct {
	Id          uint64                `json:"id" dc:"物流ID"`
	OrderId     uint64                `json:"orderId" dc:"订单ID"`
	CompanyId   uint64                `json:"companyId" dc:"物流公司ID"`
	CompanyName string                `json:"companyName" dc:"物流公司名称"`
	TrackingNo  string                `json:"trackingNo" dc:"物流单号"`
	Status      consts.ShippingStatus `json:"status" dc:"物流状态"`
	LastUpdate  string                `json:"lastUpdate" dc:"最后更新时间"`
}

// OrderPaymentOutput 订单支付信息输出
type OrderPaymentOutput struct {
	Id            uint64               `json:"id" dc:"支付ID"`
	OrderId       uint64               `json:"orderId" dc:"订单ID"`
	PaymentMethod string               `json:"paymentMethod" dc:"支付方式"`
	PaymentNo     string               `json:"paymentNo" dc:"支付单号"`
	Amount        float64              `json:"amount" dc:"支付金额"`
	Status        consts.PaymentStatus `json:"status" dc:"支付状态"`
	PayAt         *time.Time           `json:"payAt" dc:"支付时间"`
}

// OrderOutput 订单输出
type OrderOutput struct {
	Id           string               `json:"id" dc:"订单号"`
	UserId       uint64               `json:"userId" dc:"用户ID"`
	Items        []*OrderItemOutput   `json:"items" dc:"订单商品列表"`
	ShippingInfo *OrderShippingInput  `json:"shippingInfo" dc:"收货信息"`
	PaymentInfo  *OrderPaymentOutput  `json:"paymentInfo" dc:"支付信息"`
	Shipping     *OrderShippingOutput `json:"shipping" dc:"物流信息"`

	// 金额信息
	Subtotal       float64 `json:"subtotal" dc:"商品小计"`
	ShippingFee    float64 `json:"shippingFee" dc:"运费"`
	DiscountAmount float64 `json:"discountAmount" dc:"优惠金额"`
	CouponAmount   float64 `json:"couponAmount" dc:"优惠券金额"`
	TotalAmount    float64 `json:"totalAmount" dc:"订单总金额"`
	PaidAmount     float64 `json:"paidAmount" dc:"已付金额"`

	// 状态信息
	Status         consts.OrderStatus    `json:"status" dc:"订单状态"`
	PaymentStatus  consts.PaymentStatus  `json:"paymentStatus" dc:"支付状态"`
	ShippingStatus consts.ShippingStatus `json:"shippingStatus" dc:"物流状态"`

	// 时间信息
	CreatedAt   time.Time  `json:"createdAt" dc:"创建时间"`
	UpdatedAt   time.Time  `json:"updatedAt" dc:"更新时间"`
	PaidAt      *time.Time `json:"paidAt" dc:"支付时间"`
	ShippedAt   *time.Time `json:"shippedAt" dc:"发货时间"`
	DeliveredAt *time.Time `json:"deliveredAt" dc:"收货时间"`
	CompletedAt *time.Time `json:"completedAt" dc:"完成时间"`
	CancelledAt *time.Time `json:"cancelledAt" dc:"取消时间"`

	// 其他信息
	Remark       string `json:"remark" dc:"订单备注"`
	CancelReason string `json:"cancelReason" dc:"取消原因"`
	CanCancel    bool   `json:"canCancel" dc:"是否可以取消"`
	CanPay       bool   `json:"canPay" dc:"是否可以支付"`
	CanConfirm   bool   `json:"canConfirm" dc:"是否可以确认收货"`
}

// OrderListOutput 订单列表输出
type OrderListOutput struct {
	List  []*OrderOutput `json:"list" dc:"订单列表"`
	Total int            `json:"total" dc:"总数量"`
	Page  int            `json:"page" dc:"当前页码"`
}

// OrderCalculateOutput 订单金额计算输出
type OrderCalculateOutput struct {
	Items          []*OrderCalculateItemOutput `json:"items" dc:"商品信息"`
	Subtotal       float64                     `json:"subtotal" dc:"商品小计"`
	ShippingFee    float64                     `json:"shippingFee" dc:"运费"`
	DiscountAmount float64                     `json:"discountAmount" dc:"优惠金额"`
	CouponAmount   float64                     `json:"couponAmount" dc:"优惠券金额"`
	CanUseCoupon   bool                        `json:"canUseCoupon" dc:"是否可以使用优惠券"`
	TotalAmount    float64                     `json:"totalAmount" dc:"订单总金额"`
}

// OrderCalculateItemOutput 订单金额计算商品输出
type OrderCalculateItemOutput struct {
	ProductId     uint64  `json:"productId" dc:"产品ID"`
	SkuId         *uint64 `json:"skuId" dc:"SKU ID"`
	ProductName   string  `json:"productName" dc:"产品名称"`
	SkuName       string  `json:"skuName" dc:"SKU名称"`
	ProductImage  string  `json:"productImage" dc:"产品图片"`
	SpecSelection string  `json:"specSelection" dc:"选择的规格"`
	Quantity      int     `json:"quantity" dc:"数量"`
	UnitPrice     float64 `json:"unitPrice" dc:"单价"`
	TotalPrice    float64 `json:"totalPrice" dc:"小计"`
	StockQuantity int     `json:"stockQuantity" dc:"库存数量"`
	IsValid       bool    `json:"isValid" dc:"是否有效"`
	InvalidReason string  `json:"invalidReason" dc:"无效原因"`
}

// OrderStatusUpdateInput 订单状态更新输入
type OrderStatusUpdateInput struct {
	g.Meta     `doc:"订单状态更新"`
	Id         uint64             `json:"id" dc:"订单ID" v:"required"`
	UserId     uint64             `json:"userId" dc:"用户ID" v:"required"`
	Status     consts.OrderStatus `json:"status" dc:"订单状态" v:"required"`
	PaymentNo  string             `json:"paymentNo" dc:"支付单号"`
	TrackingNo string             `json:"trackingNo" dc:"物流单号"`
	CompanyId  uint64             `json:"companyId" dc:"物流公司ID"`
	Remark     string             `json:"remark" dc:"备注"`
}

// OrderStatisticsInput 订单统计输入
type OrderStatisticsInput struct {
	g.Meta `doc:"订单统计"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
}

// OrderStatisticsOutput 订单统计输出
type OrderStatisticsOutput struct {
	TotalCount     int     `json:"totalCount" dc:"总订单数"`
	PendingCount   int     `json:"pendingCount" dc:"待支付订单数"`
	PaidCount      int     `json:"paidCount" dc:"已支付订单数"`
	ShippedCount   int     `json:"shippedCount" dc:"已发货订单数"`
	DeliveredCount int     `json:"deliveredCount" dc:"已收货订单数"`
	CompletedCount int     `json:"completedCount" dc:"已完成订单数"`
	CancelledCount int     `json:"cancelledCount" dc:"已取消订单数"`
	TotalAmount    float64 `json:"totalAmount" dc:"总消费金额"`
}

// OrderPayInput 订单支付输入
type OrderPayInput struct {
	g.Meta        `doc:"订单支付"`
	OrderId       uint64  `json:"orderId" dc:"订单ID" v:"required"`
	UserId        uint64  `json:"userId" dc:"用户ID" v:"required"`
	PaymentMethod string  `json:"paymentMethod" dc:"支付方式" v:"required"`
	Amount        float64 `json:"amount" dc:"支付金额" v:"required|min:0.01"`
}

// OrderPayOutput 订单支付输出
type OrderPayOutput struct {
	PaymentNo string     `json:"paymentNo" dc:"支付单号"`
	OrderNo   string     `json:"orderNo" dc:"订单号"`
	Amount    float64    `json:"amount" dc:"支付金额"`
	Status    string     `json:"status" dc:"支付状态"`
	PaymentAt *time.Time `json:"paymentAt" dc:"支付时间"`
}

// OrderDetailsOutput 订单详情输出
type OrderDetailsOutput struct {
	Id             string             `json:"id" dc:"订单号"`
	UserId         uint64             `json:"userId" dc:"用户ID"`
	Subtotal       float64            `json:"subtotal" dc:"商品小计"`
	ShippingFee    float64            `json:"shippingFee" dc:"运费"`
	DiscountAmount float64            `json:"discountAmount" dc:"优惠金额"`
	CouponAmount   float64            `json:"couponAmount" dc:"优惠券金额"`
	TotalAmount    float64            `json:"totalAmount" dc:"订单总金额"`
	PaidAmount     float64            `json:"paidAmount" dc:"已付金额"`
	Status         string             `json:"status" dc:"订单状态"`
	PaymentStatus  string             `json:"paymentStatus" dc:"支付状态"`
	ShippingStatus string             `json:"shippingStatus" dc:"物流状态"`
	CreatedAt      time.Time          `json:"createdAt" dc:"创建时间"`
	UpdatedAt      time.Time          `json:"updatedAt" dc:"更新时间"`
	Items          []*OrderItemOutput `json:"items" dc:"订单商品列表"`
	Payment        *PaymentOutput     `json:"payment" dc:"支付信息"`
	Shipping       *ShippingOutput    `json:"shipping" dc:"物流信息"`
	CanCancel      bool               `json:"canCancel" dc:"是否可以取消"`
	CanPay         bool               `json:"canPay" dc:"是否可以支付"`
	CanConfirm     bool               `json:"canConfirm" dc:"是否可以确认收货"`
}

// PaymentOutput 支付信息输出
type PaymentOutput struct {
	PaymentNo     string               `json:"paymentNo" dc:"支付单号"`
	PaymentMethod string               `json:"paymentMethod" dc:"支付方式"`
	Amount        float64              `json:"amount" dc:"支付金额"`
	Status        consts.PaymentStatus `json:"status" dc:"支付状态"`
	CreatedAt     time.Time            `json:"createdAt" dc:"创建时间"`
	PaidAt        *time.Time           `json:"paidAt" dc:"支付时间"`
}

// ShippingOutput 物流信息输出
type ShippingOutput struct {
	ShippingNo      string     `json:"shippingNo" dc:"物流单号"`
	ShippingCompany string     `json:"shippingCompany" dc:"物流公司"`
	Status          string     `json:"status" dc:"物流状态"`
	CreatedAt       time.Time  `json:"createdAt" dc:"创建时间"`
	ShippedAt       *time.Time `json:"shippedAt" dc:"发货时间"`
}
