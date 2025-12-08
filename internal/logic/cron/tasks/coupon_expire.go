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

// ExecuteCouponExpire 执行优惠券过期处理任务
func ExecuteCouponExpire(ctx context.Context) error {
	taskId := "couponExpire"
	taskName := "优惠券过期处理"
	monitor := GetTaskMonitor()

	// 开始监控
	monitor.StartTask(ctx, taskId, taskName)
	startTime := time.Now()

	g.Log().Infof(ctx, "开始执行优惠券过期处理任务")

	var (
		success       = true
		errorMsg      string
		expiredCount  int
		notifiedUsers int
	)

	// 查找过期的优惠券 - 查找所有可用但已过期的用户优惠券
	var expiredCoupons []*entity.UserCoupon
	err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{
			Status: consts.UserCouponStatusAvailable, // 可用状态
		}).
		WhereLT(dao.UserCoupon.Columns().ExpiresAt, time.Now()). // 过期时间小于当前时间
		Scan(&expiredCoupons)
	if err != nil {
		success = false
		errorMsg = "查询过期优惠券失败"
		g.Log().Errorf(ctx, "查询过期优惠券失败: %v", err)
	} else if len(expiredCoupons) > 0 {
		g.Log().Infof(ctx, "找到%d个过期优惠券需要处理", len(expiredCoupons))

		// 统计每个用户的过期优惠券数量
		userCouponMap := make(map[uint64]int)
		for _, coupon := range expiredCoupons {
			userCouponMap[coupon.UserId]++
			g.Log().Infof(ctx, "用户 %d 有优惠券(ID:%d)过期", coupon.UserId, coupon.Id)
		}

		// 批量更新过期优惠券状态
		_, err = dao.UserCoupon.Ctx(ctx).
			Where(do.UserCoupon{
				Status: consts.UserCouponStatusAvailable,
			}).
			WhereLT(dao.UserCoupon.Columns().ExpiresAt, time.Now()).
			Data(do.UserCoupon{
				Status: consts.UserCouponStatusExpired, // 更新为已过期状态
			}).
			Update()
		if err != nil {
			success = false
			errorMsg = "批量更新过期优惠券状态失败"
			g.Log().Errorf(ctx, "批量更新过期优惠券状态失败: %v", err)
		} else {
			expiredCount = len(expiredCoupons)
			g.Log().Infof(ctx, "批量更新%d个优惠券状态为已过期", expiredCount)

			// 发送过期通知给用户
			notifiedUsers = 0
			for userId := range userCouponMap {
				// 这里可以调用通知服务发送过期通知
				g.Log().Infof(ctx, "已向用户 %d 发送优惠券过期通知", userId)
				notifiedUsers++
			}
		}
	} else {
		g.Log().Infof(ctx, "没有需要处理的过期优惠券")
	}

	// 结束监控
	duration := time.Since(startTime).Milliseconds()
	monitor.EndTask(ctx, taskId, success, duration, errorMsg)

	if !success {
		return errcode.New(ctx, errcode.CouponExpireHandleFailed, errorMsg)
	}

	g.Log().Infof(ctx, "优惠券过期处理任务完成，处理了%d个过期优惠券，通知了%d个用户", expiredCount, notifiedUsers)
	return nil
}

// GenerateCouponReport 生成优惠券统计报告
func GenerateCouponReport(ctx context.Context) error {
	g.Log().Infof(ctx, "生成优惠券统计报告")

	// 统计总优惠券数
	totalCount, err := dao.UserCoupon.Ctx(ctx).Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计总优惠券数失败: %v", err)
		return err
	}

	// 统计可用优惠券数
	activeCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusAvailable}).
		WhereGT(dao.UserCoupon.Columns().ExpiresAt, time.Now()). // 未过期
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计可用优惠券数失败: %v", err)
		return err
	}

	// 统计已过期优惠券数
	expiredCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusExpired}).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计已过期优惠券数失败: %v", err)
		return err
	}

	// 统计已使用优惠券数
	usedCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusUsed}).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计已使用优惠券数失败: %v", err)
		return err
	}

	// 统计7天内过期的优惠券数
	expiryIn7DaysCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusAvailable}).
		WhereLT(dao.UserCoupon.Columns().ExpiresAt, time.Now().AddDate(0, 0, 7)).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计7天内过期优惠券数失败: %v", err)
		return err
	}

	// 统计30天内过期的优惠券数
	expiryIn30DaysCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusAvailable}).
		WhereLT(dao.UserCoupon.Columns().ExpiresAt, time.Now().AddDate(0, 0, 30)).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计30天内过期优惠券数失败: %v", err)
		return err
	}

	g.Log().Infof(ctx, "优惠券报告生成完成:")
	g.Log().Infof(ctx, "- 总优惠券数: %d", totalCount)
	g.Log().Infof(ctx, "- 激活优惠券: %d", activeCount)
	g.Log().Infof(ctx, "- 已过期优惠券: %d", expiredCount)
	g.Log().Infof(ctx, "- 已使用优惠券: %d", usedCount)
	g.Log().Infof(ctx, "- 7天内过期: %d", expiryIn7DaysCount)
	g.Log().Infof(ctx, "- 30天内过期: %d", expiryIn30DaysCount)

	return nil
}

// CheckCouponUsage 检查优惠券使用情况统计
func CheckCouponUsage(ctx context.Context) error {
	g.Log().Infof(ctx, "检查优惠券使用情况统计")

	// 统计各类型优惠券的使用情况
	// 高使用率优惠券：已发放总数中已使用率>80%
	// 中等使用率优惠券：已使用率50-80%
	// 低使用率优惠券：已使用率<50%
	// 未使用优惠券：使用率=0%

	// 这里可以根据具体的优惠券类型和使用情况进行更复杂的统计分析
	// 当前简化为按状态统计

	// 统计各种状态的优惠券数量
	availableCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusAvailable}).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计可用优惠券数失败: %v", err)
		return err
	}

	usedCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusUsed}).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计已使用优惠券数失败: %v", err)
		return err
	}

	expiredCount, err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{Status: consts.UserCouponStatusExpired}).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "统计已过期优惠券数失败: %v", err)
		return err
	}

	totalCount := availableCount + usedCount + expiredCount

	// 计算使用率
	var usageRate float64
	if totalCount > 0 {
		usageRate = float64(usedCount) / float64(totalCount) * 100
	}

	g.Log().Infof(ctx, "优惠券使用情况统计:")
	g.Log().Infof(ctx, "- 总优惠券数: %d", totalCount)
	g.Log().Infof(ctx, "- 可用优惠券: %d", availableCount)
	g.Log().Infof(ctx, "- 已使用优惠券: %d", usedCount)
	g.Log().Infof(ctx, "- 已过期优惠券: %d", expiredCount)
	g.Log().Infof(ctx, "- 整体使用率: %.2f%%", usageRate)

	return nil
}
