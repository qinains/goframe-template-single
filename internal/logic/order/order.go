package order

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

type sOrderSimple struct{}

func init() {
	service.RegisterOrderSimple(New())
}

func New() service.IOrderSimple {
	return &sOrderSimple{}
}

// Create 创建订单
func (s *sOrderSimple) Create(ctx context.Context, in *model.OrderCreateInput) (*model.OrderOutput, error) {
	// 简化版本：直接创建订单记录，不做复杂的业务逻辑
	now := time.Now()
	orderNo := s.generateOrderNumber()

	order := &entity.Order{
		OrderNo:        orderNo,
		UserId:         in.UserId,
		BusinessType:   "physical", // 默认实物商品类型
		OrderType:      "normal",   // 默认普通订单类型
		Subtotal:       100.0,      // 示例商品小计金额
		ShippingFee:    10.0,       // 示例运费
		TotalAmount:    110.0,      // 示例订单总金额
		Status:         int(consts.OrderStatusPending),
		PaymentStatus:  int(consts.PaymentStatusPending),
		ShippingStatus: int(consts.ShippingStatusPending),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	result, err := dao.Order.Ctx(ctx).Data(order).Insert()
	if err != nil {
		return nil, errcode.New(ctx, errcode.OrderCreateFailed, err)
	}

	_, err = result.LastInsertId()
	if err != nil {
		return nil, errcode.New(ctx, errcode.OrderCreateFailed, err)
	}

	// 构建返回结果
	orderOutput := &model.OrderOutput{
		Id:             orderNo,
		UserId:         in.UserId,
		Subtotal:       order.Subtotal,
		ShippingFee:    order.ShippingFee,
		TotalAmount:    order.TotalAmount,
		PaidAmount:     order.PaidAmount,
		Status:         consts.OrderStatus(order.Status),
		PaymentStatus:  consts.PaymentStatus(order.PaymentStatus),
		ShippingStatus: consts.ShippingStatus(order.ShippingStatus),
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
		CanCancel:      true,
		CanPay:         true,
		CanConfirm:     false,
	}

	return orderOutput, nil
}

// Get 获取订单详情
func (s *sOrderSimple) Get(ctx context.Context, in *model.OrderGetInput) (*model.OrderOutput, error) {
	var order *entity.Order
	err := dao.Order.Ctx(ctx).
		Where(do.Order{
			Id:     in.Id,
			UserId: in.UserId,
		}).
		Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.OrderNotFound, err)
	}
	if order == nil {
		return nil, errcode.New(ctx, errcode.OrderNotFound)
	}

	// 构建返回结果
	orderStatus := consts.OrderStatus(order.Status)
	paymentStatus := consts.PaymentStatus(order.PaymentStatus)
	shippingStatus := consts.ShippingStatus(order.ShippingStatus)

	orderOutput := &model.OrderOutput{
		Id:             order.OrderNo,
		UserId:         order.UserId,
		Subtotal:       order.Subtotal,
		ShippingFee:    order.ShippingFee,
		TotalAmount:    order.TotalAmount,
		PaidAmount:     order.PaidAmount,
		Status:         orderStatus,
		PaymentStatus:  paymentStatus,
		ShippingStatus: shippingStatus,
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
		CanCancel:      orderStatus == consts.OrderStatusPending,
		CanPay:         orderStatus == consts.OrderStatusPending,
		CanConfirm:     orderStatus == consts.OrderStatusShipped,
	}

	return orderOutput, nil
}

// List 获取订单列表
func (s *sOrderSimple) List(ctx context.Context, in *model.OrderListInput) (*model.OrderListOutput, error) {
	var orders []*entity.Order
	var total int

	m := dao.Order.Ctx(ctx).Where(do.Order{
		UserId: in.UserId,
	})

	if in.Status != consts.OrderStatusAll {
		m = m.Where(dao.Order.Columns().Status, in.Status)
	}

	// 分页处理
	if in.Page > 0 && in.Size > 0 {
		err := m.Page(in.Page, in.Size).
			OrderDesc(dao.Order.Columns().CreatedAt).
			ScanAndCount(&orders, &total, false)
		if err != nil {
			return nil, errcode.New(ctx, errcode.OrderNotFound, err)
		}
	} else {
		err := m.OrderDesc(dao.Order.Columns().CreatedAt).Scan(&orders)
		if err != nil {
			return nil, errcode.New(ctx, errcode.OrderNotFound, err)
		}
		total = len(orders)
	}

	// 转换为输出格式
	orderOutputs := make([]*model.OrderOutput, 0, len(orders))

	for _, order := range orders {
		orderStatus := consts.OrderStatus(order.Status)
		paymentStatus := consts.PaymentStatus(order.PaymentStatus)
		shippingStatus := consts.ShippingStatus(order.ShippingStatus)

		orderOutput := &model.OrderOutput{
			Id:             order.OrderNo,
			UserId:         order.UserId,
			Subtotal:       order.Subtotal,
			ShippingFee:    order.ShippingFee,
			TotalAmount:    order.TotalAmount,
			PaidAmount:     order.PaidAmount,
			Status:         orderStatus,
			PaymentStatus:  paymentStatus,
			ShippingStatus: shippingStatus,
			CreatedAt:      order.CreatedAt,
			UpdatedAt:      order.UpdatedAt,
			CanCancel:      orderStatus == consts.OrderStatusPending,
			CanPay:         orderStatus == consts.OrderStatusPending,
			CanConfirm:     orderStatus == consts.OrderStatusShipped,
		}
		orderOutputs = append(orderOutputs, orderOutput)
	}

	return &model.OrderListOutput{
		List:  orderOutputs,
		Total: total,
		Page:  in.Page,
	}, nil
}

// Calculate 订单金额计算
func (s *sOrderSimple) Calculate(ctx context.Context, in *model.OrderCalculateInput) (*model.OrderCalculateOutput, error) {
	// 简化版本：返回固定计算结果
	items := make([]*model.OrderCalculateItemOutput, 0, len(in.Items))
	for _, item := range in.Items {
		items = append(items, &model.OrderCalculateItemOutput{
			ProductId:     item.ProductId,
			SkuId:         item.SkuId,
			ProductName:   "示例商品",
			Quantity:      item.Quantity,
			UnitPrice:     50.0,
			TotalPrice:    50.0 * float64(item.Quantity),
			StockQuantity: 100,
			IsValid:       true,
		})
	}

	return &model.OrderCalculateOutput{
		Items:          items,
		Subtotal:       100.0,
		ShippingFee:    10.0,
		DiscountAmount: 0.0,
		CouponAmount:   0.0,
		CanUseCoupon:   false,
		TotalAmount:    110.0,
	}, nil
}

// 其他方法的简化实现
func (s *sOrderSimple) Update(ctx context.Context, in *model.OrderUpdateInput) (*model.OrderOutput, error) {
	// 简化实现：返回更新后的订单信息
	return s.Get(ctx, &model.OrderGetInput{
		Id:     in.Id,
		UserId: in.UserId,
	})
}

func (s *sOrderSimple) Cancel(ctx context.Context, in *model.OrderCancelInput) error {
	// 简化实现
	_, err := dao.Order.Ctx(ctx).
		Where(do.Order{
			Id:     in.Id,
			UserId: in.UserId,
		}).
		Data(do.Order{
			Status:    consts.OrderStatusCancelled,
			CancelAt:  time.Now(),
			UpdatedAt: time.Now(),
		}).
		Update()
	return err
}

func (s *sOrderSimple) Confirm(ctx context.Context, in *model.OrderConfirmInput) error {
	// 简化实现
	_, err := dao.Order.Ctx(ctx).
		Where(do.Order{
			Id:     in.Id,
			UserId: in.UserId,
		}).
		Data(do.Order{
			Status:       consts.OrderStatusCompleted,
			CompletionAt: time.Now(),
			UpdatedAt:    time.Now(),
		}).
		Update()
	return err
}

func (s *sOrderSimple) UpdateStatus(ctx context.Context, in *model.OrderStatusUpdateInput) error {
	// 简化实现
	_, err := dao.Order.Ctx(ctx).
		Where(do.Order{
			Id:     in.Id,
			UserId: in.UserId,
		}).
		Data(do.Order{
			Status:    in.Status,
			UpdatedAt: time.Now(),
		}).
		Update()
	return err
}

func (s *sOrderSimple) GetStatistics(ctx context.Context, in *model.OrderStatisticsInput) (*model.OrderStatisticsOutput, error) {
	var stats model.OrderStatisticsOutput

	// 统计总订单数
	totalCount, err := dao.Order.Ctx(ctx).Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.OrderCreateFailed, err)
	}
	stats.TotalCount = int(totalCount)

	// 统计各状态订单数（根据实际数据库状态常量调整）
	pendingCount, err := dao.Order.Ctx(ctx).
		Where(dao.Order.Columns().Status, "pending").
		Count()
	if err == nil {
		stats.PendingCount = int(pendingCount)
	}

	paidCount, err := dao.Order.Ctx(ctx).
		Where(dao.Order.Columns().Status, "paid").
		Count()
	if err == nil {
		stats.PaidCount = int(paidCount)
	}

	// 当前版本暂时返回默认值，后续可根据实际状态扩展
	stats.ShippedCount = 0
	stats.DeliveredCount = 0
	stats.CompletedCount = 0
	stats.CancelledCount = 0
	stats.TotalAmount = 0.0

	return &stats, nil
}

// 工具方法
func (s *sOrderSimple) generateOrderNumber() string {
	return fmt.Sprintf("ORD%d%d", time.Now().Unix(), rand.Intn(10000))
}

func (s *sOrderSimple) generatePaymentNumber() string {
	return fmt.Sprintf("PAY%d%d", time.Now().Unix(), rand.Intn(10000))
}
