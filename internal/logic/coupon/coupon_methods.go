package coupon

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
)

// 注意: sCoupon类型已在coupon.go中定义

// CouponDistributionInfo 优惠券发放信息
type CouponDistributionInfo struct {
	Strategy     string                 `json:"strategy"`     // 发放策略
	TargetType   string                 `json:"targetType"`   // 目标类型
	TargetUsers  []uint64               `json:"targetUsers"`  // 目标用户ID列表
	TargetGroups []string               `json:"targetGroups"` // 目标用户组
	Quantity     int                    `json:"quantity"`     // 发放数量
	Conditions   map[string]interface{} `json:"conditions"`   // 发放条件
	Schedule     *CouponSchedule        `json:"schedule"`     // 定时发放计划
}

// CouponSchedule 优惠券发放计划
type CouponSchedule struct {
	Type         string     `json:"type"`       // 发放类型:immediate=立即,scheduled=定时
	ScheduleTime string     `json:"scheduleAt"` // 定时时间(cron表达式)
	Frequency    string     `json:"frequency"`  // 发放频率
	EndAt        *time.Time `json:"endAt"`      // 结束时间
	Duration     string     `json:"duration"`   // 持续时间
}

// CouponUsageRule 优惠券使用规则
type CouponUsageRule struct {
	MinOrderAmount        float64  `json:"minOrderAmount"`        // 最低订单金额
	MaxDiscountAmount     float64  `json:"maxDiscountAmount"`     // 最大折扣金额
	ApplicableProducts    []uint64 `json:"applicableProducts"`    // 适用商品ID
	ApplicableCategories  []uint64 `json:"applicableCategories"`  // 适用分类ID
	ExcludeProducts       []uint64 `json:"excludeProducts"`       // 排除商品ID
	RequiredProductCount  int      `json:"requiredProductCount"`  // 必需商品数量
	TimeRestrictions      []string `json:"timeRestrictions"`      // 时间限制
	UserLevelRestrictions []string `json:"userLevelRestrictions"` // 用户等级限制
	ChannelRestrictions   []string `json:"channelRestrictions"`   // 渠道限制
}

// CouponUsageValidation 优惠券使用验证结果
type CouponUsageValidation struct {
	IsValid         bool                         `json:"isValid"`         // 是否有效
	CanUse          bool                         `json:"canUse"`          // 是否可以使用
	Reasons         []string                     `json:"reasons"`         // 验证失败原因
	DiscountAmount  float64                      `json:"discountAmount"`  // 实际折扣金额
	ApplicableItems []model.CouponApplicableItem `json:"applicableItems"` // 适用商品项
}

// DistributeCoupon 发放优惠券
func (s *sCoupon) DistributeCoupon(ctx context.Context, in *model.CouponDistributeInput) (*model.CouponDistributeOutput, error) {
	// 1. 验证优惠券配置
	coupon, err := s.validateCouponConfig(ctx, in.CouponId)
	if err != nil {
		return nil, err
	}

	// 2. 获取目标用户列表
	var targetUsers []uint64
	switch in.DistributeType {
	case consts.CouponDistributeTypeAll:
		// 获取所有用户
		err = dao.User.Ctx(ctx).Fields(dao.User.Columns().Id).Scan(&targetUsers)
	case consts.CouponDistributeTypeUsers:
		targetUsers = in.UserIds
	case consts.CouponDistributeTypeRegister, consts.CouponDistributeTypeActivity:
		// 注册奖励和活动发放类型：使用传入的用户ID列表
		targetUsers = in.UserIds
	}

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 3. 批量发放优惠券
	var successCount, failedCount, skippedCount int
	distributeId := fmt.Sprintf("DIST_%d_%d", in.CouponId, time.Now().Unix())

	err = dao.UserCoupon.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, userId := range targetUsers {
			// 检查用户限制
			if in.UserLimit > 0 {
				existingCount := s.getUserCouponCount(ctx, userId, in.CouponId)
				if existingCount >= in.UserLimit {
					skippedCount++
					continue
				}
			}

			// 计算过期时间
			var expiresAt *time.Time
			if in.EndAt != nil {
				expiresAt = in.EndAt
			} else if !coupon.ValidTo.IsZero() {
				expiresAt = &coupon.ValidTo
			} else {
				// 如果没有指定过期时间，设置为30天后
				expiryTime := time.Now().AddDate(0, 0, 30)
				expiresAt = &expiryTime
			}

			// 创建用户优惠券
			_, err := dao.UserCoupon.Ctx(ctx).Data(do.UserCoupon{
				UserId:    userId,
				CouponId:  in.CouponId,
				Status:    consts.UserCouponStatusAvailable,
				ExpiresAt: expiresAt,
			}).Insert()

			if err != nil {
				failedCount++
				g.Log().Errorf(ctx, "发放优惠券失败 - 用户ID: %d, 优惠券ID: %d, 错误: %v", userId, in.CouponId, err)
			} else {
				successCount++
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// 4. 发送通知
	if successCount > 0 {
		go s.sendCouponNotification(ctx, coupon, targetUsers[:successCount], "distributed")
	}

	return &model.CouponDistributeOutput{
		DistributeId:     distributeId,
		SuccessCount:     successCount,
		FailedCount:      failedCount,
		SkippedCount:     skippedCount,
		TotalDistributed: successCount,
	}, nil
}

// ValidateCouponUsage 验证优惠券使用
func (s *sCoupon) ValidateCouponUsage(ctx context.Context, in *model.CouponValidateInput) (*model.CouponValidateOutput, error) {
	// 1. 获取用户优惠券记录和优惠券信息
	var userCoupon *model.UserCouponWithInfo
	err := dao.UserCoupon.Ctx(ctx).
		As("uc").
		LeftJoin(dao.Coupon.Table(), "c", "uc."+dao.UserCoupon.Columns().CouponId+"="+"c."+dao.Coupon.Columns().Id).
		FieldsPrefix("uc", "id,userId,couponId,orderId,status,usedAt,expiresAt,createdAt,updatedAt").
		FieldsPrefix("c", "name,type,discountType,discountValue,minAmount,maxDiscount,description").
		WherePrefix("uc", do.UserCoupon{Id: in.UserCouponId, UserId: in.UserId}).
		Scan(&userCoupon)

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if userCoupon == nil {
		return &model.CouponValidateOutput{
			IsValid:      false,
			ErrorMessage: "用户优惠券不存在",
		}, nil
	}

	// 2. 验证用户优惠券状态
	if consts.UserCouponStatus(userCoupon.Status) != consts.UserCouponStatusAvailable {
		var message string
		switch consts.UserCouponStatus(userCoupon.Status) {
		case consts.UserCouponStatusUsed:
			message = "优惠券已使用"
		case consts.UserCouponStatusExpired:
			message = "优惠券已过期"
		default:
			message = "优惠券状态异常"
		}
		return &model.CouponValidateOutput{
			IsValid:      false,
			ErrorMessage: message,
		}, nil
	}

	// 3. 验证过期时间
	if userCoupon.ExpiresAt != nil && userCoupon.ExpiresAt.Before(time.Now()) {
		return &model.CouponValidateOutput{
			IsValid:      false,
			ErrorMessage: "优惠券已过期",
		}, nil
	}

	// 4. 验证最低消费金额
	if userCoupon.MinAmount > 0 && in.OrderAmount < userCoupon.MinAmount {
		return &model.CouponValidateOutput{
			IsValid:      false,
			ErrorMessage: fmt.Sprintf("订单金额不足，最低消费: %.2f, 当前: %.2f", userCoupon.MinAmount, in.OrderAmount),
		}, nil
	}

	// 5. 计算优惠金额
	discountAmount := s.calculateDiscountAmount(userCoupon, in.OrderAmount, in.CartItems)

	// 6. 构建验证信息
	couponInfo := &model.CouponValidationInfo{
		Id:               userCoupon.CouponId,
		Name:             userCoupon.Name,
		Type:             consts.CouponType(userCoupon.Type),
		DiscountType:     consts.CouponDiscountType(userCoupon.DiscountType),
		DiscountValue:    userCoupon.DiscountValue,
		MinAmount:        userCoupon.MinAmount,
		MaxDiscount:      userCoupon.MaxDiscount,
		UserCouponId:     userCoupon.Id,
		UserCouponStatus: consts.UserCouponStatus(userCoupon.Status),
		ExpiresAt:        userCoupon.ExpiresAt,
	}

	// 7. 检查商品适用性
	var applicableItems []model.CouponApplicableItem
	if len(in.CartItems) > 0 {
		applicableItems = s.getApplicableItems(userCoupon, in.CartItems)
	}

	return &model.CouponValidateOutput{
		IsValid:         true,
		CouponInfo:      couponInfo,
		DiscountAmount:  discountAmount,
		ApplicableItems: applicableItems,
	}, nil
}

// UseCoupon 使用优惠券
func (s *sCoupon) UseCoupon(ctx context.Context, in *model.CouponUseInput) (*model.CouponUseOutput, error) {
	// 1. 获取用户优惠券记录和优惠券信息
	var userCoupon *model.UserCouponWithInfo
	err := dao.UserCoupon.Ctx(ctx).
		As("uc").
		LeftJoin(dao.Coupon.Table(), "c", "uc."+dao.UserCoupon.Columns().CouponId+"="+"c."+dao.Coupon.Columns().Id).
		FieldsPrefix("uc", "id,userId,couponId,orderId,status,usedAt,expiresAt,createdAt,updatedAt").
		FieldsPrefix("c", "name,type,discountType,discountValue,minAmount,maxDiscount,description").
		WherePrefix("uc", do.UserCoupon{Id: in.UserCouponId, UserId: in.UserId}).
		Scan(&userCoupon)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if userCoupon == nil {
		return &model.CouponUseOutput{
			Success: false,
			Message: "用户优惠券不存在",
		}, nil
	}

	// 2. 验证用户优惠券状态
	if consts.UserCouponStatus(userCoupon.Status) != consts.UserCouponStatusAvailable {
		message := "优惠券状态异常"
		switch consts.UserCouponStatus(userCoupon.Status) {
		case consts.UserCouponStatusUsed:
			message = "优惠券已使用"
		case consts.UserCouponStatusExpired:
			message = "优惠券已过期"
		}
		return &model.CouponUseOutput{
			Success: false,
			Message: message,
		}, nil
	}

	// 3. 验证过期时间
	if userCoupon.ExpiresAt != nil && userCoupon.ExpiresAt.Before(time.Now()) {
		return &model.CouponUseOutput{
			Success: false,
			Message: "优惠券已过期",
		}, nil
	}

	// 4. 计算优惠金额
	discountAmount := s.calculateDiscountAmount(userCoupon, in.OrderAmount, nil)

	// 5. 使用事务更新优惠券状态
	err = dao.UserCoupon.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新用户优惠券状态
		_, err := dao.UserCoupon.Ctx(ctx).
			Where(do.UserCoupon{Id: in.UserCouponId}).
			Data(do.UserCoupon{
				Status:  consts.UserCouponStatusUsed,
				OrderId: in.OrderId,
				UsedAt:  time.Now(),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 更新优惠券使用统计
		_, err = dao.Coupon.Ctx(ctx).
			Where(dao.Coupon.Columns().Id, userCoupon.CouponId).
			Data(do.Coupon{
				UsedCount: gdb.Raw("used_count + 1"),
			}).
			Update()
		if err != nil {
			g.Log().Warningf(ctx, "更新优惠券使用统计失败: %v", err)
		}

		return nil
	})

	if err != nil {
		return &model.CouponUseOutput{
			Success: false,
			Message: "使用优惠券失败: " + err.Error(),
		}, nil
	}

	return &model.CouponUseOutput{
		Success:        true,
		UserCouponId:   in.UserCouponId,
		OrderId:        in.OrderId,
		DiscountAmount: discountAmount,
		OrderAmount:    in.OrderAmount,
		FinalAmount:    in.OrderAmount - discountAmount,
		Message:        "优惠券使用成功",
	}, nil
}

// BatchExpireCoupons 批量处理过期优惠券
func (s *sCoupon) BatchExpireCoupons(ctx context.Context) error {
	// 1. 查询所有过期的用户优惠券
	now := time.Now()
	var expiredCoupons []*entity.UserCoupon
	err := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{
			Status: consts.UserCouponStatusAvailable,
		}).
		Where(dao.UserCoupon.Columns().ExpiresAt+" < ?", now).
		Scan(&expiredCoupons)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if len(expiredCoupons) == 0 {
		return nil // 没有过期优惠券
	}

	// 2. 批量更新状态为已过期
	err = dao.UserCoupon.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, userCoupon := range expiredCoupons {
			_, err := dao.UserCoupon.Ctx(ctx).
				Where(do.UserCoupon{Id: userCoupon.Id}).
				Data(do.UserCoupon{
					Status:    consts.UserCouponStatusExpired,
					UpdatedAt: time.Now(),
				}).
				Update()
			if err != nil {
				return errcode.New(ctx, errcode.CommonInternalServerError, err)
			}
		}
		return nil
	})

	if err != nil {
		return err
	}

	// 3. 统计过期的优惠券ID并更新主优惠券状态
	expiredCouponIds := make([]uint64, 0, len(expiredCoupons))
	for _, userCoupon := range expiredCoupons {
		expiredCouponIds = append(expiredCouponIds, userCoupon.CouponId)
	}

	// 更新主优惠券表
	err = s.updateCouponExpiredCount(ctx, expiredCouponIds)
	if err != nil {
		g.Log().Errorf(ctx, "更新优惠券过期数量失败: %v", err)
	}

	return nil
}

// GetCouponUsageStatistics 获取优惠券使用统计
func (s *sCoupon) GetCouponUsageStatistics(ctx context.Context, couponId uint64) (*model.CouponUsageStatisticsOutput, error) {
	// 1. 获取优惠券信息
	var coupon *entity.Coupon
	err := dao.Coupon.Ctx(ctx).
		Where(do.Coupon{Id: couponId}).
		Scan(&coupon)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound, err)
	}
	if coupon == nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound)
	}

	// 2. 统计用户优惠券使用情况
	var totalUsed, totalExpired int
	var totalDiscountAmount float64
	var firstUsedAt, lastUsedAt *time.Time

	// 统计各种状态的数量
	availableCount, _ := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{CouponId: couponId, Status: consts.UserCouponStatusAvailable}).
		Count()

	usedCount, _ := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{CouponId: couponId, Status: consts.UserCouponStatusUsed}).
		Count()

	expiredCount, _ := dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{CouponId: couponId, Status: consts.UserCouponStatusExpired}).
		Count()

	// 获取首次和最后使用时间
	var firstUsed, lastUsed entity.UserCoupon
	err = dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{CouponId: couponId, Status: consts.UserCouponStatusUsed}).
		OrderAsc(dao.UserCoupon.Columns().UsedAt).
		Scan(&firstUsed)
	if err != nil {
		return nil, err
	}
	err = dao.UserCoupon.Ctx(ctx).
		Where(do.UserCoupon{CouponId: couponId, Status: consts.UserCouponStatusUsed}).
		OrderDesc(dao.UserCoupon.Columns().UsedAt).
		Scan(&lastUsed)
	if err != nil {
		return nil, err
	}

	if !firstUsed.UsedAt.IsZero() {
		firstUsedAt = &firstUsed.UsedAt
	}
	if !lastUsed.UsedAt.IsZero() {
		lastUsedAt = &lastUsed.UsedAt
	}

	totalUsed = int(usedCount)
	totalExpired = int(expiredCount)
	totalDistributed := totalUsed + int(availableCount) + totalExpired

	// 计算使用率和过期率
	usageRate := 0.0
	if totalDistributed > 0 {
		usageRate = float64(totalUsed) / float64(totalDistributed) * 100
	}

	expireRate := 0.0
	if totalDistributed > 0 {
		expireRate = float64(totalExpired) / float64(totalDistributed) * 100
	}

	// 计算平均优惠金额
	averageDiscountAmount := 0.0
	if totalUsed > 0 {
		averageDiscountAmount = totalDiscountAmount / float64(totalUsed)
	}

	return &model.CouponUsageStatisticsOutput{
		CouponId:              couponId,
		CouponName:            coupon.Name,
		Type:                  coupon.Type,
		TotalDistributed:      totalDistributed,
		TotalUsed:             totalUsed,
		TotalExpired:          totalExpired,
		UsageRate:             usageRate,
		ExpireRate:            expireRate,
		TotalDiscountAmount:   totalDiscountAmount,
		AverageDiscountAmount: averageDiscountAmount,
		FirstUsedAt:           firstUsedAt,
		LastUsedAt:            lastUsedAt,
	}, nil
}

// 辅助方法

// calculateDiscountAmount 计算优惠金额
func (s *sCoupon) calculateDiscountAmount(userCoupon *model.UserCouponWithInfo, orderAmount float64, cartItems []model.CouponCartItem) float64 {
	if userCoupon == nil {
		return 0
	}

	var discountAmount float64

	switch userCoupon.DiscountType {
	case string(consts.CouponDiscountTypePercentage):
		// 百分比折扣
		discountAmount = orderAmount * userCoupon.DiscountValue / 100
	case string(consts.CouponDiscountTypeFixed):
		// 固定金额折扣
		discountAmount = userCoupon.DiscountValue
	}

	// 限制最大优惠金额
	if userCoupon.MaxDiscount > 0 && discountAmount > userCoupon.MaxDiscount {
		discountAmount = userCoupon.MaxDiscount
	}

	// 不能超过订单金额
	if discountAmount > orderAmount {
		discountAmount = orderAmount
	}

	return discountAmount
}

// getApplicableItems 获取适用商品项
func (s *sCoupon) getApplicableItems(userCoupon *model.UserCouponWithInfo, cartItems []model.CouponCartItem) []model.CouponApplicableItem {
	var applicableItems []model.CouponApplicableItem

	// 解析适用商品和分类
	applicableProducts := s.parseJSONToArray(userCoupon.ApplicableProducts)
	applicableCategories := s.parseJSONToArray(userCoupon.ApplicableCategories)

	for _, item := range cartItems {
		isApplicable := false

		// 如果没有指定适用商品或分类，则全部适用
		if len(applicableProducts) == 0 && len(applicableCategories) == 0 {
			isApplicable = true
		} else {
			// 检查商品是否在适用列表中
			for _, productId := range applicableProducts {
				if productId == item.ProductId {
					isApplicable = true
					break
				}
			}

			// 检查分类是否在适用列表中
			if !isApplicable {
				for _, categoryId := range applicableCategories {
					if categoryId == item.CategoryId {
						isApplicable = true
						break
					}
				}
			}
		}

		if isApplicable {
			// 计算单项优惠金额
			var itemDiscountAmount float64
			switch userCoupon.DiscountType {
			case string(consts.CouponDiscountTypePercentage):
				itemDiscountAmount = item.TotalPrice * userCoupon.DiscountValue / 100
			case string(consts.CouponDiscountTypeFixed):
				// 固定金额在适用商品间平均分配
				itemDiscountAmount = userCoupon.DiscountValue / float64(len(cartItems))
			}

			applicableItems = append(applicableItems, model.CouponApplicableItem{
				ProductId:      item.ProductId,
				ProductName:    item.ProductName,
				CategoryId:     item.CategoryId,
				CategoryName:   item.CategoryName,
				Quantity:       item.Quantity,
				UnitPrice:      item.UnitPrice,
				TotalPrice:     item.TotalPrice,
				DiscountAmount: itemDiscountAmount,
				FinalPrice:     item.TotalPrice - itemDiscountAmount,
			})
		}
	}

	return applicableItems
}

// CreateCoupon 创建优惠券
func (s *sCoupon) CreateCoupon(ctx context.Context, in *model.CreateCouponInput) (*model.CreateCouponOutput, error) {
	// 验证优惠券配置
	if in.Type == consts.CouponTypeDiscount && in.DiscountType == consts.CouponDiscountTypePercentage {
		if in.DiscountValue <= 0 || in.DiscountValue > 100 {
			return nil, errcode.New(ctx, errcode.CouponApplyFailed)
		}
	}

	if in.Type == consts.CouponTypeCash || (in.Type == consts.CouponTypeDiscount && in.DiscountType == consts.CouponDiscountTypeFixed) {
		if in.DiscountValue <= 0 {
			return nil, errcode.New(ctx, errcode.CouponApplyFailed)
		}
	}

	// 构建优惠券数据
	var validFrom, validTo *time.Time
	if in.ValidFrom != nil {
		validFrom = in.ValidFrom
	}
	if in.ValidTo != nil {
		validTo = in.ValidTo
	}

	couponData := do.Coupon{
		Name:          in.Name,
		Type:          string(in.Type),
		DiscountType:  string(in.DiscountType),
		DiscountValue: in.DiscountValue,
		MinAmount:     in.MinAmount,
		MaxDiscount:   in.MaxDiscount,
		UsageLimit:    in.UsageLimit,
		UserLimit:     in.UserLimit,
		Description:   in.Description,
		ValidFrom:     validFrom,
		ValidTo:       validTo,
		Status:        consts.CouponStatusActive,
	}

	// 处理适用商品和分类
	if len(in.ApplicableProducts) > 0 {
		productsJSON, err := json.Marshal(in.ApplicableProducts)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		couponData.ApplicableProducts = string(productsJSON)
	}

	if len(in.ApplicableCategories) > 0 {
		categoriesJSON, err := json.Marshal(in.ApplicableCategories)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		couponData.ApplicableCategories = string(categoriesJSON)
	}

	// 创建优惠券
	result, err := dao.Coupon.Ctx(ctx).Data(couponData).Insert()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	couponId, _ := result.LastInsertId()

	return &model.CreateCouponOutput{
		CouponId: uint64(couponId),
		Success:  true,
		Message:  "优惠券创建成功",
	}, nil
}

// UpdateCoupon 更新优惠券
func (s *sCoupon) UpdateCoupon(ctx context.Context, in *model.UpdateCouponInput) (*model.UpdateCouponOutput, error) {
	// 检查优惠券是否存在
	var coupon *entity.Coupon
	err := dao.Coupon.Ctx(ctx).Where(do.Coupon{Id: in.Id}).Scan(&coupon)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound, err)
	}
	if coupon == nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound)
	}

	// 构建更新数据
	updateData := do.Coupon{}
	if in.Name != nil {
		updateData.Name = *in.Name
	}
	if in.Description != nil {
		updateData.Description = *in.Description
	}
	if in.DiscountValue != nil {
		updateData.DiscountValue = *in.DiscountValue
	}
	if in.MinAmount != nil {
		updateData.MinAmount = *in.MinAmount
	}
	if in.MaxDiscount != nil {
		updateData.MaxDiscount = *in.MaxDiscount
	}
	if in.UsageLimit != nil {
		updateData.UsageLimit = *in.UsageLimit
	}
	if in.UserLimit != nil {
		updateData.UserLimit = *in.UserLimit
	}
	if in.ValidFrom != nil {
		updateData.ValidFrom = in.ValidFrom
	}
	if in.ValidTo != nil {
		updateData.ValidTo = in.ValidTo
	}
	if in.Status != nil {
		updateData.Status = *in.Status
	}

	// 处理适用商品和分类
	if len(in.ApplicableProducts) > 0 {
		productsJSON, err := json.Marshal(in.ApplicableProducts)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		updateData.ApplicableProducts = string(productsJSON)
	}

	if len(in.ApplicableCategories) > 0 {
		categoriesJSON, err := json.Marshal(in.ApplicableCategories)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		updateData.ApplicableCategories = string(categoriesJSON)
	}

	// 更新优惠券
	_, err = dao.Coupon.Ctx(ctx).Where(do.Coupon{Id: in.Id}).Data(updateData).Update()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &model.UpdateCouponOutput{
		Success: true,
		Message: "优惠券更新成功",
	}, nil
}

// DeleteCoupon 删除优惠券
func (s *sCoupon) DeleteCoupon(ctx context.Context, in *model.DeleteCouponInput) (*model.DeleteCouponOutput, error) {
	// 检查优惠券是否存在
	var coupon *entity.Coupon
	err := dao.Coupon.Ctx(ctx).Where(do.Coupon{Id: in.Id}).Scan(&coupon)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound, err)
	}
	if coupon == nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound)
	}

	// 检查是否有用户已经领取该优惠券
	count, err := dao.UserCoupon.Ctx(ctx).Where(do.UserCoupon{CouponId: in.Id}).Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if count > 0 {
		// 不物理删除，只是禁用
		_, err = dao.Coupon.Ctx(ctx).Where(do.Coupon{Id: in.Id}).Data(do.Coupon{
			Status: consts.CouponStatusDisabled,
		}).Update()
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
	} else {
		// 物理删除
		_, err = dao.Coupon.Ctx(ctx).Where(do.Coupon{Id: in.Id}).Delete()
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
	}

	return &model.DeleteCouponOutput{
		Success: true,
		Message: "优惠券删除成功",
	}, nil
}

// validateCouponConfig 验证优惠券配置
func (s *sCoupon) validateCouponConfig(ctx context.Context, couponId uint64) (*entity.Coupon, error) {
	var coupon *entity.Coupon
	err := dao.Coupon.Ctx(ctx).
		Where(do.Coupon{Id: couponId}).
		Scan(&coupon)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound, err)
	}
	if coupon == nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound)
	}

	// 验证优惠券状态
	if consts.CouponStatus(coupon.Status) != consts.CouponStatusActive {
		return nil, errcode.New(ctx, errcode.CouponApplyFailed)
	}

	return coupon, nil
}

// parseDistributionInfo 解析发放信息
func (s *sCoupon) parseDistributionInfo(distributionInfo interface{}) *CouponDistributionInfo {
	// 解析发放信息：当前版本支持基础发放策略
	// 后续版本可扩展支持更多策略类型和复杂配置
	return &CouponDistributionInfo{
		Strategy:    "immediate",
		TargetType:  "all",
		TargetUsers: []uint64{},
		Quantity:    100,
		Conditions:  make(map[string]interface{}),
		Schedule:    nil,
	}
}

// validateDistributionConditions 验证发放条件
func (s *sCoupon) validateDistributionConditions(ctx context.Context, coupon *entity.Coupon, info *CouponDistributionInfo) error {
	// 验证库存
	if coupon.UsageLimit > 0 && coupon.UsedCount >= coupon.UsageLimit {
		return errcode.New(ctx, errcode.CouponExhausted)
	}

	// 验证有效期
	if !coupon.ValidTo.IsZero() && coupon.ValidTo.Before(time.Now()) {
		return errcode.New(ctx, errcode.CouponExpired)
	}

	return nil
}

// getTargetUsers 获取目标用户列表
func (s *sCoupon) getTargetUsers(ctx context.Context, info *CouponDistributionInfo) ([]uint64, error) {
	switch info.TargetType {
	case "all":
		// 获取所有活跃用户
		var userIds []uint64
		err := dao.User.Ctx(ctx).
			Fields(dao.User.Columns().Id).
			Where(dao.User.Columns().Status, int(consts.UserStatusEnabled)).
			Scan(&userIds)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		return userIds, nil
	case "specific":
		return info.TargetUsers, nil
	case "group":
		// 根据用户组获取用户ID列表
		var userIds []uint64
		for _, group := range info.TargetGroups {
			// 简化处理：根据用户组查询用户
			// 实际项目中需要查询用户组关联表
			if group == "vip" {
				// 简化处理：假设所有启用的用户都可以参与
				// 实际项目中需要查询用户组关联表或VIP等级表
				err := dao.User.Ctx(ctx).
					Fields(dao.User.Columns().Id).
					Where(dao.User.Columns().Status, int(consts.UserStatusEnabled)).
					Scan(&userIds)
				if err != nil {
					return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
				}
			} else if group == "new" {
				// 查询新注册用户（最近30天）
				thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
				err := dao.User.Ctx(ctx).
					Fields(dao.User.Columns().Id).
					Where(dao.User.Columns().Status, int(consts.UserStatusEnabled)).
					WhereGTE(dao.User.Columns().CreatedAt, thirtyDaysAgo).
					Scan(&userIds)
				if err != nil {
					return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
				}
			}
		}
		return userIds, nil
	default:
		return []uint64{}, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}
}

// getCouponByCode 根据代码获取优惠券
func (s *sCoupon) getCouponByCode(ctx context.Context, couponCode string) (*entity.Coupon, error) {
	var coupon *entity.Coupon
	err := dao.Coupon.Ctx(ctx).
		Where(do.Coupon{Code: couponCode}).
		Scan(&coupon)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound, err)
	}
	if coupon == nil {
		return nil, errcode.New(ctx, errcode.CouponNotFound)
	}
	return coupon, nil
}

// validateCouponBasicStatus 验证优惠券基本状态
func (s *sCoupon) validateCouponBasicStatus(ctx context.Context, coupon *entity.Coupon) *CouponUsageValidation {
	validation := &CouponUsageValidation{
		IsValid: true,
		CanUse:  true,
		Reasons: []string{},
	}

	// 检查优惠券状态
	switch consts.CouponStatus(coupon.Status) {
	case consts.CouponStatusActive:
		// 激活状态，继续验证
	case consts.CouponStatusExpired:
		validation.IsValid = false
		validation.CanUse = false
		validation.Reasons = append(validation.Reasons, "优惠券已过期")
	case consts.CouponStatusDisabled:
		validation.IsValid = false
		validation.CanUse = false
		validation.Reasons = append(validation.Reasons, "优惠券已禁用")
	}

	// 检查有效期
	if !coupon.ValidTo.IsZero() && coupon.ValidTo.Before(time.Now()) {
		validation.IsValid = false
		validation.CanUse = false
		validation.Reasons = append(validation.Reasons, "优惠券已过期")
	}

	// 检查使用次数限制
	if coupon.UsageLimit > 0 && coupon.UsedCount >= coupon.UsageLimit {
		validation.IsValid = false
		validation.CanUse = false
		validation.Reasons = append(validation.Reasons, "优惠券已用完")
	}

	return validation
}

// validateUserLimit 验证用户限制
func (s *sCoupon) validateUserLimit(ctx context.Context, userId uint64, coupon *entity.Coupon) *CouponUsageValidation {
	validation := &CouponUsageValidation{
		IsValid: true,
		CanUse:  true,
		Reasons: []string{},
	}

	// 检查用户使用次数限制
	if coupon.UserLimit > 0 {
		userCouponCount := s.getUserCouponCount(ctx, userId, coupon.Id)
		if userCouponCount >= coupon.UserLimit {
			validation.IsValid = false
			validation.CanUse = false
			validation.Reasons = append(validation.Reasons, fmt.Sprintf("用户已使用该优惠券%d次，超过限制%d次", userCouponCount, coupon.UserLimit))
		}
	}

	return validation
}

// parseCouponUsageRule 解析优惠券使用规则
func (s *sCoupon) parseCouponUsageRule(coupon *entity.Coupon) *CouponUsageRule {
	usageRule := &CouponUsageRule{
		MinOrderAmount:       coupon.MinAmount,
		MaxDiscountAmount:    coupon.MaxDiscount,
		ApplicableProducts:   s.parseJSONToArray(coupon.ApplicableProducts),
		ApplicableCategories: s.parseJSONToArray(coupon.ApplicableCategories),
		ExcludeProducts:      s.parseJSONToArray(coupon.ExcludeProducts),
	}

	return usageRule
}

// parseJSONToArray 解析JSON数组
func (s *sCoupon) parseJSONToArray(jsonStr string) []uint64 {
	if jsonStr == "" {
		return []uint64{}
	}

	var ids []uint64
	err := json.Unmarshal([]byte(jsonStr), &ids)
	if err != nil {
		return []uint64{}
	}
	return ids
}

// getCartItems 获取购物车商品信息
func (s *sCoupon) getCartItems(ctx context.Context, cartItems []model.CartItemInput) ([]model.CartItemInput, error) {
	// 这里简化处理，实际项目中应该从购物车服务获取完整的商品信息
	return cartItems, nil
}

// validateCouponUsageForCart 验证优惠券对购物车的适用性
func (s *sCoupon) validateCouponUsageForCart(ctx context.Context, coupon *entity.Coupon, cartItems []model.CartItemInput, usageRule *CouponUsageRule) *CouponUsageValidation {
	validation := &CouponUsageValidation{
		IsValid:         true,
		CanUse:          true,
		Reasons:         []string{},
		ApplicableItems: []model.CouponApplicableItem{},
	}

	// 计算订单总金额
	totalAmount := 0.0
	for _, item := range cartItems {
		totalAmount += item.Price * float64(item.Quantity)
	}

	// 验证最低消费金额
	if usageRule.MinOrderAmount > 0 && totalAmount < usageRule.MinOrderAmount {
		validation.IsValid = false
		validation.CanUse = false
		validation.Reasons = append(validation.Reasons, fmt.Sprintf("订单金额不足，最低消费: %.2f, 当前: %.2f", usageRule.MinOrderAmount, totalAmount))
	}

	// 验证适用商品和分类
	applicableCount := 0
	var applicableItems []model.CouponApplicableItem
	for _, item := range cartItems {
		if s.isProductApplicable(ctx, usageRule, item) {
			applicableCount += item.Quantity
			applicableItems = append(applicableItems, model.CouponApplicableItem{
				ProductId:      item.ProductId,
				ProductName:    item.ProductName,
				SkuId:          item.SkuId,
				SkuName:        item.SkuName,
				Price:          item.Price,
				Quantity:       item.Quantity,
				DiscountAmount: 0,          // 稍后计算
				FinalPrice:     item.Price, // 稍后计算
			})
		}
	}

	// 计算折扣金额
	var discountAmount float64
	switch coupon.DiscountType {
	case "percentage":
		// 百分比折扣
		for _, item := range applicableItems {
			itemDiscountAmount := item.Price * coupon.DiscountValue / 100 * float64(item.Quantity)
			if usageRule.MaxDiscountAmount > 0 && itemDiscountAmount > usageRule.MaxDiscountAmount {
				itemDiscountAmount = usageRule.MaxDiscountAmount
			}
			discountAmount += itemDiscountAmount
			// 更新最终价格
			for i := range applicableItems {
				if applicableItems[i].ProductId == item.ProductId {
					applicableItems[i].DiscountAmount = itemDiscountAmount
					applicableItems[i].FinalPrice = applicableItems[i].Price - itemDiscountAmount
				}
			}
		}
	case "fixed":
		// 固定金额折扣
		discountAmount = coupon.DiscountValue
		if usageRule.MaxDiscountAmount > 0 && discountAmount > usageRule.MaxDiscountAmount {
			discountAmount = usageRule.MaxDiscountAmount
		}
		// 在所有适用商品上平均分配折扣
		if len(applicableItems) > 0 {
			avgDiscount := discountAmount / float64(len(applicableItems))
			for i := range applicableItems {
				applicableItems[i].DiscountAmount = avgDiscount
				applicableItems[i].FinalPrice = applicableItems[i].Price - avgDiscount
			}
		}
	}

	validation.DiscountAmount = discountAmount
	validation.ApplicableItems = applicableItems

	// 如果没有适用商品，则不能使用
	if len(applicableItems) == 0 {
		validation.IsValid = false
		validation.CanUse = false
		validation.Reasons = append(validation.Reasons, "优惠券不适用于当前购物车商品")
	}

	return validation
}

// isProductApplicable 检查商品是否适用优惠券
func (s *sCoupon) isProductApplicable(ctx context.Context, rule *CouponUsageRule, item model.CartItemInput) bool {
	// 检查是否在适用商品列表中
	for _, productId := range rule.ApplicableProducts {
		if productId == item.ProductId {
			return true
		}
	}

	// 检查是否在排除商品列表中
	for _, productId := range rule.ExcludeProducts {
		if productId == item.ProductId {
			return false
		}
	}

	// 检查分类适用性
	if len(rule.ApplicableCategories) > 0 {
		// 查询商品分类信息
		var productEntity *entity.Product
		err := dao.Product.Ctx(ctx).
			Fields(dao.Product.Columns().CategoryId).
			Where(dao.Product.Columns().Id, item.ProductId).
			Scan(&productEntity)
		if err != nil {
			return false
		}
		if productEntity == nil {
			return false
		}

		// 检查商品分类是否在适用分类列表中
		categoryFound := false
		for _, categoryId := range rule.ApplicableCategories {
			if productEntity.CategoryId == categoryId {
				categoryFound = true
				break
			}
		}
		if !categoryFound {
			return false
		}
	}

	// 如果没有适用分类限制，则默认适用
	return true
}

// getUserCouponCount 获取用户对特定优惠券的已使用次数
func (s *sCoupon) getUserCouponCount(ctx context.Context, userId, couponId uint64) int {
	var count int
	err := dao.UserCoupon.Ctx(ctx).
		Fields("COUNT(*)").
		Where(do.UserCoupon{
			UserId:   userId,
			CouponId: couponId,
		}).
		WhereIn(dao.UserCoupon.Columns().Status, []consts.UserCouponStatus{
			consts.UserCouponStatusUsed,
			consts.UserCouponStatusAvailable,
		}).
		Scan(&count)
	if err != nil {
		g.Log().Errorf(ctx, "查询用户优惠券使用次数失败 - 用户ID: %d, 优惠券ID: %d, 错误: %v", userId, couponId, err)
		return 0
	}
	return count
}

// updateCouponExpiredCount 更新优惠券过期数量
func (s *sCoupon) updateCouponExpiredCount(ctx context.Context, expiredCouponIds []uint64) error {
	if len(expiredCouponIds) == 0 {
		return nil
	}

	// 聚合统计过期数量
	for _, couponId := range expiredCouponIds {
		var expiredCount int
		err := dao.UserCoupon.Ctx(ctx).
			Fields("COUNT(*)").
			Where(do.UserCoupon{CouponId: couponId}).
			Where(dao.UserCoupon.Columns().Status, consts.UserCouponStatusExpired).
			Scan(&expiredCount)
		if err != nil {
			continue
		}

		// 更新主优惠券表的过期数量统计
		_, err = dao.Coupon.Ctx(ctx).
			Where(do.Coupon{Id: couponId}).
			Data(do.Coupon{
				UpdatedAt: time.Now(),
				Status:    consts.CouponStatusExpired,
			}).
			Update()
		if err != nil {
			g.Log().Errorf(ctx, "更新优惠券过期数量失败 - 优惠券ID: %d, 错误: %v", couponId, err)
		}
	}

	return nil
}

// getCouponUsageTrend 获取优惠券使用趋势
func (s *sCoupon) getCouponUsageTrend(ctx context.Context, couponId uint64) []model.CouponUsageTrendItem {
	// 这里简化处理，实际项目中应该按日期分组统计
	// 返回最近7天的使用趋势数据
	now := time.Now()
	trends := make([]model.CouponUsageTrendItem, 7)

	for i := 0; i < 7; i++ {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		trends[i] = model.CouponUsageTrendItem{
			Date:        date,
			UsedCount:   0, // 简化处理
			UsedAmount:  0,
			NewUsers:    0,
			ActiveUsers: 0,
		}
	}

	return trends
}

// sendCouponNotification 发送优惠券通知
func (s *sCoupon) sendCouponNotification(ctx context.Context, coupon *entity.Coupon, userIds []uint64, action string) {
	switch action {
	case "distributed":
		s.sendCouponDistributedNotification(ctx, coupon, userIds)
	case "used":
		s.sendCouponUsedNotification(ctx, coupon, userIds[0])
	case "expired":
		s.sendCouponExpiredNotification(ctx, coupon)
	}
}

// sendCouponDistributedNotification 发放优惠券通知
func (s *sCoupon) sendCouponDistributedNotification(ctx context.Context, coupon *entity.Coupon, userIds []uint64) {
	// 异步发送通知，不影响主流程
	go func() {
		for _, userId := range userIds {
			// 获取用户信息
			var user *entity.User
			err := dao.User.Ctx(ctx).Where(dao.User.Columns().Id, userId).Scan(&user)
			if err != nil {
				g.Log().Errorf(ctx, "获取用户信息失败 - 用户ID: %d, 错误: %v", userId, err)
				continue
			}

			// 构建通知内容
			title := "您获得了一张新优惠券"
			content := fmt.Sprintf("恭喜您获得一张 %s 优惠券，优惠金额 %.2f 元，快来使用吧！",
				coupon.Name, coupon.DiscountValue)

			// 发送站内消息通知
			s.sendInAppNotification(ctx, userId, title, content, "couponDistributed")

			// 发送邮件通知（如果用户邮箱存在）
			if user.Email != "" {
				s.sendEmailNotification(ctx, user.Email, title, content, coupon)
			}

			// 发送短信通知（如果用户手机存在）
			if user.Phone != "" {
				s.sendSMSNotification(ctx, user.Phone, coupon.Name, coupon.DiscountValue)
			}
		}
	}()
}

// sendCouponUsedNotification 使用优惠券通知
func (s *sCoupon) sendCouponUsedNotification(ctx context.Context, coupon *entity.Coupon, userId uint64) {
	// 异步发送通知
	go func() {
		// 获取用户信息
		var user *entity.User
		err := dao.User.Ctx(ctx).Where(dao.User.Columns().Id, userId).Scan(&user)
		if err != nil {
			g.Log().Errorf(ctx, "获取用户信息失败 - 用户ID: %d, 错误: %v", userId, err)
			return
		}

		// 构建通知内容
		title := "优惠券使用成功"
		content := fmt.Sprintf("您的 %s 优惠券已成功使用，节省了 %.2f 元，感谢您的支持！",
			coupon.Name, coupon.DiscountValue)

		// 发送站内消息通知
		s.sendInAppNotification(ctx, userId, title, content, "couponUsed")

		// 发送邮件通知（如果用户邮箱存在）
		if user.Email != "" {
			s.sendEmailNotification(ctx, user.Email, title, content, coupon)
		}
	}()
}

// sendCouponExpiredNotification 优惠券过期通知
func (s *sCoupon) sendCouponExpiredNotification(ctx context.Context, coupon *entity.Coupon) {
	// 异步发送通知
	go func() {
		// 查询所有持有该优惠券但未使用的用户
		var expiredUserCoupons []*model.UserCouponWithInfo
		err := dao.UserCoupon.Ctx(ctx).
			As("uc").
			LeftJoin(dao.Coupon.Table(), "c", "uc."+dao.UserCoupon.Columns().CouponId+"="+"c."+dao.Coupon.Columns().Id).
			FieldsPrefix("uc", "userId").
			FieldsPrefix("c", "name").
			WherePrefix("uc", dao.UserCoupon.Columns().CouponId, coupon.Id).
			WherePrefix("uc", do.UserCoupon{Status: consts.UserCouponStatusAvailable}).
			Scan(&expiredUserCoupons)
		if err != nil {
			g.Log().Errorf(ctx, "查询过期优惠券用户失败 - 优惠券ID: %d, 错误: %v", coupon.Id, err)
			return
		}

		// 通知所有相关用户
		title := "优惠券已过期"
		content := fmt.Sprintf("您的 %s 优惠券已过期，请及时查看其他可用优惠券。", coupon.Name)

		for _, userCoupon := range expiredUserCoupons {
			s.sendInAppNotification(ctx, userCoupon.UserId, title, content, "couponExpired")
		}
	}()
}

// sendInAppNotification 发送站内消息通知
func (s *sCoupon) sendInAppNotification(ctx context.Context, userId uint64, title, content, action string) {
	// 这里简化处理，实际项目中应该调用消息服务
	g.Log().Infof(ctx, "发送站内消息通知 - 用户ID: %d, 标题: %s, 内容: %s, 操作: %s",
		userId, title, content, action)
}

// sendEmailNotification 发送邮件通知
func (s *sCoupon) sendEmailNotification(ctx context.Context, email, title, content string, coupon *entity.Coupon) {
	// 这里简化处理，实际项目中应该调用邮件服务
	g.Log().Infof(ctx, "发送邮件通知 - 邮箱: %s, 标题: %s, 内容: %s, 优惠券: %s",
		email, title, content, coupon.Name)
}

// sendSMSNotification 发送短信通知
func (s *sCoupon) sendSMSNotification(ctx context.Context, phone, couponName string, discountValue float64) {
	// 这里简化处理，实际项目中应该调用短信服务
	g.Log().Infof(ctx, "发送短信通知 - 手机号: %s, 优惠券: %s, 优惠金额: %.2f",
		phone, couponName, discountValue)
}
