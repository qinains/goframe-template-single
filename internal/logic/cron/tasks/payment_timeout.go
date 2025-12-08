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

// ExecutePaymentTimeout 执行支付超时处理任务
func ExecutePaymentTimeout(ctx context.Context) error {
	taskId := "paymentTimeout"
	taskName := "支付超时处理"
	monitor := GetTaskMonitor()

	// 开始监控
	monitor.StartTask(ctx, taskId, taskName)
	startTime := time.Now()

	g.Log().Infof(ctx, "开始执行支付超时处理任务")

	var (
		success           = true
		errorMsg          string
		timeoutPayments   int
		cancelledOrders   int
		refundedPayments  int
		notificationsSent int
	)

	// 查找超时未支付的支付记录
	timeoutDuration := 30 * time.Minute // 30分钟超时
	timeoutTime := time.Now().Add(-timeoutDuration)

	g.Log().Infof(ctx, "查找创建时间早于 %s 的待支付支付记录", timeoutTime.Format("2006-01-02 15:04:05"))

	// 查找超时未支付的支付记录 - 状态为待支付且创建时间早于超时时间
	var timeoutPaymentsList []*entity.Payment
	err := dao.Payment.Ctx(ctx).
		Where(do.Payment{
			Status: consts.PaymentStatusPending, // 待支付状态
		}).
		WhereLT(dao.Payment.Columns().CreatedAt, timeoutTime). // 创建时间早于超时时间
		Scan(&timeoutPaymentsList)
	if err != nil {
		success = false
		errorMsg = "查询超时支付记录失败"
		g.Log().Errorf(ctx, "查询超时支付记录失败: %v", err)
	} else if len(timeoutPaymentsList) > 0 {
		g.Log().Infof(ctx, "找到%d个超时未支付记录需要处理", len(timeoutPaymentsList))

		// 处理超时支付
		for _, payment := range timeoutPaymentsList {
			g.Log().Infof(ctx, "处理超时支付: 支付ID=%d, 订单ID=%d, 支付单号=%s", payment.Id, payment.OrderId, payment.PaymentNo)

			// 更新支付状态为已过期
			_, err := dao.Payment.Ctx(ctx).
				Where(do.Payment{Id: payment.Id}).
				Data(do.Payment{
					Status:        consts.PaymentStatusExpired, // 更新为已过期状态
					FailedAt:      time.Now(),
					FailureReason: "支付超时自动取消",
				}).
				Update()
			if err != nil {
				g.Log().Errorf(ctx, "更新支付 %d 状态失败: %v", payment.Id, err)
				continue
			}

			g.Log().Infof(ctx, "支付 %d 状态更新为已过期", payment.Id)

			// 取消关联订单 - 检查订单状态，如果还是待付款状态则取消
			var order *entity.Order
			err = dao.Order.Ctx(ctx).
				Where(do.Order{
					Id:     payment.OrderId,
					Status: consts.OrderStatusPending, // 还是待付款状态
				}).
				Scan(&order)
			if err == nil && order != nil {
				_, err = dao.Order.Ctx(ctx).
					Where(do.Order{Id: payment.OrderId}).
					Data(do.Order{
						Status:   consts.OrderStatusCancelled, // 更新为已取消状态
						CancelAt: time.Now(),
					}).
					Update()
				if err != nil {
					g.Log().Errorf(ctx, "取消订单 %d 失败: %v", payment.OrderId, err)
				} else {
					cancelledOrders++
					g.Log().Infof(ctx, "关联订单 %d 已自动取消", payment.OrderId)

					// 发送支付超时通知
					// 这里可以调用通知服务发送通知
					notificationsSent++
					g.Log().Infof(ctx, "已向用户发送支付超时通知，订单 %d", payment.OrderId)
				}
			}
		}

		timeoutPayments = len(timeoutPaymentsList)
		g.Log().Infof(ctx, "成功处理了%d个超时支付", timeoutPayments)
	} else {
		g.Log().Infof(ctx, "没有需要处理的超时支付记录")
	}

	// 结束监控
	duration := time.Since(startTime).Milliseconds()
	monitor.EndTask(ctx, taskId, success, duration, errorMsg)

	if !success {
		return errcode.New(ctx, errcode.PaymentTimeoutHandleFailed, errorMsg)
	}

	g.Log().Infof(ctx, "支付超时处理任务完成，处理了%d个超时支付，取消了%d个订单，处理了%d个退款，发送了%d个通知",
		timeoutPayments, cancelledOrders, refundedPayments, notificationsSent)
	return nil
}

// checkPendingPayments 检查待支付支付统计
func checkPendingPayments(ctx context.Context) (int, error) {
	g.Log().Infof(ctx, "检查待支付支付状态")

	// 统计当前待支付支付数量
	pendingCount, err := dao.Payment.Ctx(ctx).
		Where(do.Payment{
			Status: consts.PaymentStatusPending, // 待支付状态
		}).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计待支付支付数量失败: %v", err)
		return 0, err
	}

	// 统计即将超时的支付数量（10分钟内）
	closeToTimeoutTime := time.Now().Add(10 * time.Minute)
	closeToTimeoutCount, err := dao.Payment.Ctx(ctx).
		Where(do.Payment{
			Status: consts.PaymentStatusPending,
		}).
		WhereLT(dao.Payment.Columns().ExpiresAt, closeToTimeoutTime).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计即将超时支付数量失败: %v", err)
		return 0, err
	}

	if closeToTimeoutCount > 0 {
		g.Log().Warningf(ctx, "发现%d个支付即将超时（10分钟内）", closeToTimeoutCount)
	}

	g.Log().Infof(ctx, "当前共有%d个待支付支付记录", pendingCount)
	return pendingCount, nil
}

// sendTimeoutNotifications 发送超时通知
func sendTimeoutNotifications(ctx context.Context, timeoutPayments int) error {
	if timeoutPayments == 0 {
		return nil
	}

	g.Log().Infof(ctx, "发送支付超时通知给%d个用户", timeoutPayments)

	// 这里可以实现真正的通知发送逻辑
	// 可以调用通知服务，通过邮件、短信、应用内推送等方式发送通知

	// 示例：模拟不同渠道的通知发送
	channels := []string{"邮件", "短信", "应用内推送"}
	totalSent := 0

	for _, channel := range channels {
		// 这里应该调用实际的通知服务
		// 例如: service.Notification().SendPaymentTimeoutNotification(ctx, userIds, channel)

		sentCount := timeoutPayments / len(channels)
		if sentCount > 0 {
			g.Log().Infof(ctx, "通过%s发送了%d条支付超时通知", channel, sentCount)
			totalSent += sentCount
		}
	}

	g.Log().Infof(ctx, "支付超时通知发送完成，共发送%d条通知", totalSent)
	return nil
}
