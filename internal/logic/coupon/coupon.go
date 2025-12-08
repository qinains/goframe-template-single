package coupon

import (
	"context"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// sCoupon 优惠券服务
type sCoupon struct{}

// init 注册优惠券服务
func init() {
	service.RegisterCoupon(New())
}

// New 创建优惠券服务实例
func New() *sCoupon {
	return &sCoupon{}
}

// GetUserCoupons 获取用户优惠券列表
func (s *sCoupon) GetUserCoupons(ctx context.Context, in *model.GetUserCouponsInput) (*model.GetUserCouponsOutput, error) {
	// 构建查询模型
	m := dao.UserCoupon.Ctx(ctx).
		As("uc").
		LeftJoin(dao.Coupon.Table(), "c", "uc."+dao.UserCoupon.Columns().CouponId+"="+"c."+dao.Coupon.Columns().Id).
		FieldsPrefix("uc", dao.UserCoupon.Columns().Id, dao.UserCoupon.Columns().UserId, dao.UserCoupon.Columns().CouponId, dao.UserCoupon.Columns().OrderId, dao.UserCoupon.Columns().Status, dao.UserCoupon.Columns().UsedAt, dao.UserCoupon.Columns().ExpiresAt, dao.UserCoupon.Columns().CreatedAt, dao.UserCoupon.Columns().UpdatedAt).
		FieldsPrefix("c", dao.Coupon.Columns().Name, dao.Coupon.Columns().Type, dao.Coupon.Columns().DiscountType, dao.Coupon.Columns().DiscountValue, dao.Coupon.Columns().MinAmount, dao.Coupon.Columns().MaxDiscount, dao.Coupon.Columns().Description, dao.Coupon.Columns().ValidFrom, dao.Coupon.Columns().ValidTo).
		WherePrefix("uc", dao.UserCoupon.Columns().UserId, in.UserId)

	// 添加状态过滤条件
	if in.Status > consts.UserCouponStatusAll {
		m = m.WherePrefix("uc", dao.UserCoupon.Columns().Status, in.Status)
	}

	// 添加优惠券类型过滤条件
	if in.Type != "" {
		m = m.WherePrefix("c", dao.Coupon.Columns().Type, string(in.Type))
	}

	// 设置分页参数
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 10
	}

	// 设置排序 - 按创建时间倒序，未使用的优惠券优先
	m = m.Order("uc." + dao.UserCoupon.Columns().Status + ", uc." + dao.UserCoupon.Columns().CreatedAt + " DESC")

	// 查询总数和列表
	var userCoupons []*model.UserCouponWithInfo
	var total int
	err := m.Page(in.Page, in.Size).ScanAndCount(&userCoupons, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 构建输出列表
	items := make([]*model.UserCouponItem, 0, len(userCoupons))
	for _, userCoupon := range userCoupons {
		// 判断是否过期
		isExpired := false
		if userCoupon.ExpiresAt != nil && userCoupon.ExpiresAt.Before(time.Now()) {
			isExpired = true
		}

		// 构建优惠券项
		item := &model.UserCouponItem{
			Id:                   userCoupon.Id,
			CouponId:             userCoupon.CouponId,
			Name:                 userCoupon.Name,
			Type:                 consts.CouponType(userCoupon.Type),
			DiscountType:         consts.CouponDiscountType(userCoupon.DiscountType),
			DiscountValue:        userCoupon.DiscountValue,
			MinAmount:            userCoupon.MinAmount,
			MaxDiscount:          userCoupon.MaxDiscount,
			Status:               consts.UserCouponStatus(userCoupon.Status),
			UsedAt:               userCoupon.UsedAt,
			ExpiresAt:            userCoupon.ExpiresAt,
			CanUse:               consts.UserCouponStatus(userCoupon.Status) == consts.UserCouponStatusAvailable && !isExpired,
			Description:          userCoupon.Description,
			ApplicableProducts:   userCoupon.ApplicableProducts,
			ApplicableCategories: userCoupon.ApplicableCategories,
		}

		// 如果已使用，添加订单信息
		if consts.UserCouponStatus(userCoupon.Status) == consts.UserCouponStatusUsed && userCoupon.OrderId > 0 {
			item.OrderId = &userCoupon.OrderId
		}

		items = append(items, item)
	}

	return &model.GetUserCouponsOutput{
		List:  items,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}
