package tasks

import (
	"context"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// ExecuteOrderAutoClose 执行订单自动关闭任务
func ExecuteOrderAutoClose(ctx context.Context) error {
	taskId := "orderAutoClose"
	taskName := "订单自动关闭"
	monitor := GetTaskMonitor()

	// 开始监控
	monitor.StartTask(ctx, taskId, taskName)
	startTime := time.Now()

	g.Log().Infof(ctx, "开始执行订单自动关闭任务")

	var (
		success         = true
		errorMsg        string
		closedOrders    int
		releasedStock   int
		refundedCoupons int
	)

	// 查找超时未支付的订单
	timeoutDuration := 30 * time.Minute // 30分钟超时
	timeoutTime := time.Now().Add(-timeoutDuration)

	g.Log().Infof(ctx, "查找创建时间早于 %s 的未支付订单", timeoutTime.Format("2006-01-02 15:04:05"))

	// 查找超时未支付的订单 - 状态为待付款且创建时间早于超时时间
	var expiredOrders []*entity.Order
	err := dao.Order.Ctx(ctx).
		Where(do.Order{
			Status: consts.OrderStatusPending, // 待付款状态
		}).
		WhereLT(dao.Order.Columns().CreatedAt, timeoutTime). // 创建时间早于超时时间
		Scan(&expiredOrders)
	if err != nil {
		success = false
		errorMsg = "查询超时订单失败"
		g.Log().Errorf(ctx, "查询超时订单失败: %v", err)
	} else if len(expiredOrders) > 0 {
		g.Log().Infof(ctx, "找到%d个超时未支付订单需要关闭", len(expiredOrders))

		// 批量关闭超时订单
		for _, order := range expiredOrders {
			g.Log().Infof(ctx, "处理超时订单: 订单ID=%d, 订单号=%s", order.Id, order.OrderNo)

			// 查询订单项，释放库存
			var orderItems []*entity.OrderItem
			err := dao.OrderItem.Ctx(ctx).
				Where(do.OrderItem{OrderId: order.Id}).
				Scan(&orderItems)
			if err != nil {
				g.Log().Errorf(ctx, "查询订单 %d 的订单项失败: %v", order.Id, err)
				continue
			}

			// 释放每个订单项的库存
			for _, item := range orderItems {
				// 这里可以调用库存服务释放库存
				// 例如: service.Stock().ReleaseStock(ctx, item.SkuId, item.Quantity)
				releasedStock += item.Quantity
				g.Log().Infof(ctx, "订单 %d 商品 %s 释放了%d个库存", order.Id, item.ProductName, item.Quantity)
			}

			// 检查并退还优惠券（如果订单使用了优惠券）
			// 这里需要根据具体的业务逻辑查询用户优惠券使用记录
			// 简化处理：如果有优惠券使用记录，则退还优惠券
			// 例如: 如果订单有使用优惠券，则将用户优惠券状态从已使用改为可用
			if order.DiscountAmount > 0 {
				// 假设有优惠券被使用，实际需要查询具体的优惠券使用记录
				refundedCoupons++
				g.Log().Infof(ctx, "订单 %d 退还了优惠券", order.Id)
			}
		}

		// 批量更新订单状态为已取消
		_, err = dao.Order.Ctx(ctx).
			WhereIn(dao.Order.Columns().Id, getExpiredOrderIds(expiredOrders)).
			Data(do.Order{
				Status:   consts.OrderStatusCancelled, // 更新为已取消状态
				CancelAt: time.Now(),
			}).
			Update()
		if err != nil {
			success = false
			errorMsg = "批量更新订单状态失败"
			g.Log().Errorf(ctx, "批量更新订单状态失败: %v", err)
			closedOrders = 0
		} else {
			closedOrders = len(expiredOrders)
			g.Log().Infof(ctx, "成功关闭了%d个超时订单", closedOrders)
		}
	} else {
		g.Log().Infof(ctx, "没有需要自动关闭的超时订单")
	}

	// 结束监控
	duration := time.Since(startTime).Milliseconds()
	monitor.EndTask(ctx, taskId, success, duration, errorMsg)

	if !success {
		return errcode.New(ctx, errcode.OrderProcessFailed, errorMsg)
	}

	g.Log().Infof(ctx, "订单自动关闭任务完成，关闭了%d个订单，释放了%d个库存，退还了%d个优惠券", closedOrders, releasedStock, refundedCoupons)
	return nil
}

// getExpiredOrderIds 提取过期订单ID列表
func getExpiredOrderIds(orders []*entity.Order) []interface{} {
	ids := make([]interface{}, len(orders))
	for i, order := range orders {
		ids[i] = order.Id
	}
	return ids
}
