package v1

import (
	"goframe-template-single/internal/consts"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// CreateOrderReq 创建订单请求
	CreateOrderReq struct {
		g.Meta `method:"post" path:"/order" summary:"创建订单" tags:"订单系统" doc:"创建订单"`

		UserId        uint64                  `json:"userId" dc:"用户ID" v:"required"`
		Items         []*CreateOrderItemReq   `json:"items" dc:"订单商品列表" v:"required"`
		ShippingInfo  *CreateOrderShippingReq `json:"shippingInfo" dc:"收货信息"`
		PaymentMethod string                  `json:"paymentMethod" dc:"支付方式" v:"required|in:wechat,alipay,stripe"`
		CouponCode    string                  `json:"couponCode" dc:"优惠券代码"`
		Remark        string                  `json:"remark" dc:"订单备注"`
	}

	// CreateOrderItemReq 创建订单商品请求
	CreateOrderItemReq struct {
		ProductId uint64  `json:"productId" dc:"产品ID" v:"required"`
		SkuId     *uint64 `json:"skuId" dc:"SKU ID"`
		Quantity  int     `json:"quantity" dc:"数量" v:"required|min:1"`
	}

	// CreateOrderShippingReq 创建订单收货信息请求
	CreateOrderShippingReq struct {
		ReceiverName  string `json:"receiverName" dc:"收货人姓名" v:"required"`
		ReceiverPhone string `json:"receiverPhone" dc:"收货人电话" v:"required"`
		Province      string `json:"province" dc:"省份" v:"required"`
		City          string `json:"city" dc:"城市" v:"required"`
		District      string `json:"district" dc:"区县" v:"required"`
		Address       string `json:"address" dc:"详细地址" v:"required"`
		ZipCode       string `json:"zipCode" dc:"邮政编码"`
	}

	// CreateOrderRes 创建订单响应
	CreateOrderRes struct {
		OrderId string `json:"orderId" dc:"订单ID"`
	}

	// GetOrderReq 获取订单请求
	GetOrderReq struct {
		g.Meta `method:"get" path:"/order/{id}" summary:"获取订单详情" tags:"订单系统" doc:"获取订单详情"`

		Id     uint64 `json:"id" dc:"订单ID" v:"required"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// GetOrderRes 获取订单响应
	GetOrderRes struct {
		Order *OrderDetailRes `json:"order" dc:"订单详情"`
	}

	// OrderDetailRes 订单详情响应
	OrderDetailRes struct {
		Id           string                  `json:"id" dc:"订单号"`
		UserId       uint64                  `json:"userId" dc:"用户ID"`
		Items        []*OrderItemRes         `json:"items" dc:"订单商品列表"`
		ShippingInfo *CreateOrderShippingReq `json:"shippingInfo" dc:"收货信息"`
		PaymentInfo  *OrderPaymentRes        `json:"paymentInfo" dc:"支付信息"`
		Shipping     *OrderShippingRes       `json:"shipping" dc:"物流信息"`

		// 金额信息
		Subtotal       float64 `json:"subtotal" dc:"商品小计"`
		ShippingFee    float64 `json:"shippingFee" dc:"运费"`
		DiscountAmount float64 `json:"discountAmount" dc:"优惠金额"`
		CouponAmount   float64 `json:"couponAmount" dc:"优惠券金额"`
		TotalAmount    float64 `json:"totalAmount" dc:"订单总金额"`
		PaidAmount     float64 `json:"paidAmount" dc:"已付金额"`

		// 状态信息
		Status         consts.OrderStatus    `json:"status" dc:"订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,60=已退款"`
		PaymentStatus  consts.PaymentStatus  `json:"paymentStatus" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
		ShippingStatus consts.ShippingStatus `json:"shippingStatus" dc:"物流状态:10=待发货,20=已发货,30=运输中,40=派送中,50=已送达,60=配送失败,99=已退回"`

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

	// OrderItemRes 订单商品响应
	OrderItemRes struct {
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

	// OrderPaymentRes 订单支付信息响应
	OrderPaymentRes struct {
		Id            uint64               `json:"id" dc:"支付ID"`
		OrderId       uint64               `json:"orderId" dc:"订单ID"`
		PaymentMethod string               `json:"paymentMethod" dc:"支付方式"`
		PaymentNo     string               `json:"paymentNo" dc:"支付单号"`
		Amount        float64              `json:"amount" dc:"支付金额"`
		Status        consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,80=支付成功,60=已过期,70=部分退款,75=已退款,99=支付失败/已取消"`
		PayAt         *time.Time           `json:"payAt" dc:"支付时间"`
	}

	// OrderShippingRes 订单物流信息响应
	OrderShippingRes struct {
		Id          uint64                `json:"id" dc:"物流ID"`
		OrderId     uint64                `json:"orderId" dc:"订单ID"`
		CompanyId   uint64                `json:"companyId" dc:"物流公司ID"`
		CompanyName string                `json:"companyName" dc:"物流公司名称"`
		TrackingNo  string                `json:"trackingNo" dc:"物流单号"`
		Status      consts.ShippingStatus `json:"status" dc:"物流状态:10=待发货,20=已发货,30=运输中,40=派送中,50=已送达,60=配送失败,99=已退回"`
		LastUpdate  string                `json:"lastUpdate" dc:"最后更新时间"`
	}

	// ListOrderReq 获取订单列表请求
	ListOrderReq struct {
		g.Meta `method:"get" path:"/orders" summary:"获取订单列表" tags:"订单系统" doc:"获取订单列表"`

		UserId uint64             `json:"userId" dc:"用户ID" v:"required"`
		Page   int                `json:"page" dc:"页码" v:"min:1"`
		Size   int                `json:"size" dc:"每页数量" v:"min:1|max:100"`
		Status consts.OrderStatus `json:"status" dc:"订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,60=已退款"`
	}

	// ListOrderRes 获取订单列表响应
	ListOrderRes struct {
		List  []*OrderDetailRes `json:"list" dc:"订单列表"`
		Total int               `json:"total" dc:"总数量"`
		Page  int               `json:"page" dc:"当前页码"`
	}

	// UpdateOrderReq 更新订单请求
	UpdateOrderReq struct {
		g.Meta `method:"put" path:"/order/{id}" summary:"更新订单" tags:"订单系统" doc:"更新订单"`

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

	// UpdateOrderRes 更新订单响应
	UpdateOrderRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// CancelOrderReq 取消订单请求
	CancelOrderReq struct {
		g.Meta `method:"post" path:"/order/{id}/cancel" summary:"取消订单" tags:"订单系统" doc:"取消订单"`

		Id     uint64 `json:"id" dc:"订单ID" v:"required"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
		Reason string `json:"reason" dc:"取消原因"`
	}

	// CancelOrderRes 取消订单响应
	CancelOrderRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// ConfirmOrderReq 确认收货请求
	ConfirmOrderReq struct {
		g.Meta `method:"post" path:"/order/{id}/confirm" summary:"确认收货" tags:"订单系统" doc:"确认收货"`

		Id     uint64 `json:"id" dc:"订单ID" v:"required"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// ConfirmOrderRes 确认收货响应
	ConfirmOrderRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// CalculateOrderReq 订单金额计算请求
	CalculateOrderReq struct {
		g.Meta `method:"post" path:"/order/calculate" summary:"订单金额计算" tags:"订单系统" doc:"订单金额计算"`

		UserId       uint64                  `json:"userId" dc:"用户ID" v:"required"`
		Items        []*CreateOrderItemReq   `json:"items" dc:"订单商品列表" v:"required"`
		ShippingInfo *CreateOrderShippingReq `json:"shippingInfo" dc:"收货信息"`
		CouponCode   string                  `json:"couponCode" dc:"优惠券代码"`
	}

	// CalculateOrderRes 订单金额计算响应
	CalculateOrderRes struct {
		Items          []*CalculateOrderItemRes `json:"items" dc:"商品信息"`
		Subtotal       float64                  `json:"subtotal" dc:"商品小计"`
		ShippingFee    float64                  `json:"shippingFee" dc:"运费"`
		DiscountAmount float64                  `json:"discountAmount" dc:"优惠金额"`
		CouponAmount   float64                  `json:"couponAmount" dc:"优惠券金额"`
		CanUseCoupon   bool                     `json:"canUseCoupon" dc:"是否可以使用优惠券"`
		TotalAmount    float64                  `json:"totalAmount" dc:"订单总金额"`
	}

	// CalculateOrderItemRes 订单金额计算商品响应
	CalculateOrderItemRes struct {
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

	// UpdateOrderStatusReq 订单状态更新请求
	UpdateOrderStatusReq struct {
		g.Meta `method:"put" path:"/order/{id}/status" summary:"订单状态更新" tags:"订单系统" doc:"订单状态更新"`

		Id         uint64             `json:"id" dc:"订单ID" v:"required"`
		UserId     uint64             `json:"userId" dc:"用户ID" v:"required"`
		Status     consts.OrderStatus `json:"status" dc:"订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,60=已退款" v:"required"`
		PaymentNo  string             `json:"paymentNo" dc:"支付单号"`
		TrackingNo string             `json:"trackingNo" dc:"物流单号"`
		CompanyId  uint64             `json:"companyId" dc:"物流公司ID"`
		Remark     string             `json:"remark" dc:"备注"`
	}

	// UpdateOrderStatusRes 订单状态更新响应
	UpdateOrderStatusRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// OrderStatisticsReq 订单统计请求
	OrderStatisticsReq struct {
		g.Meta `method:"get" path:"/order/statistics" summary:"订单统计" tags:"订单系统" doc:"订单统计"`

		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// OrderStatisticsRes 订单统计响应
	OrderStatisticsRes struct {
		TotalCount     int     `json:"totalCount" dc:"总订单数"`
		PendingCount   int     `json:"pendingCount" dc:"待支付订单数"`
		PaidCount      int     `json:"paidCount" dc:"已支付订单数"`
		ShippedCount   int     `json:"shippedCount" dc:"已发货订单数"`
		DeliveredCount int     `json:"deliveredCount" dc:"已收货订单数"`
		CompletedCount int     `json:"completedCount" dc:"已完成订单数"`
		CancelledCount int     `json:"cancelledCount" dc:"已取消订单数"`
		TotalAmount    float64 `json:"totalAmount" dc:"总消费金额"`
	}
)
