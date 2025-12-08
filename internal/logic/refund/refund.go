package refund

import (
	"context"
	"fmt"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
)

type sRefund struct{}

func init() {
	service.RegisterRefund(New())
}

func New() *sRefund {
	return &sRefund{}
}

// CreateRefundRequest 创建退款申请
func (s *sRefund) CreateRefundRequest(ctx context.Context, in *model.CreateRefundRequestInput) (*model.RefundRequestOutput, error) {
	// 验证订单是否存在且属于当前用户
	var order *entity.Order
	err := dao.Order.Ctx(ctx).
		Where(do.Order{
			Id:     in.OrderId,
			UserId: in.UserId,
			Status: int(consts.OrderStatusPaid),
		}).
		Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}
	if order == nil {
		return nil, errcode.New(ctx, gcode.CodeValidationFailed)
	}

	// 验证支付记录
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).
		Where(do.Payment{
			OrderId: in.OrderId,
			UserId:  in.UserId,
			Status:  int(consts.PaymentStatusPaid),
		}).
		Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}
	if payment == nil {
		return nil, errcode.New(ctx, gcode.CodeValidationFailed)
	}

	// 验证退款金额
	if in.RefundAmount <= 0 {
		return nil, errcode.New(ctx, gcode.CodeValidationFailed)
	}
	if in.RefundAmount > payment.Amount {
		return nil, errcode.New(ctx, gcode.CodeValidationFailed)
	}

	// 生成退款单号
	refundNo := s.generateRefundNo(ctx)

	// 创建退款申请
	refundRequestData := do.RefundRequest{
		RefundNo:     refundNo,
		OrderId:      in.OrderId,
		UserId:       in.UserId,
		PaymentId:    payment.Id,
		RefundAmount: in.RefundAmount,
		RefundReason: in.RefundReason,
		RefundType:   string(in.RefundType),
		Description:  in.Description,
		Status:       int(consts.RefundStatusPending),
		RefundMethod: string(in.RefundMethod),
		AppliedAt:    time.Now(),
	}

	// 使用事务创建退款申请
	err = dao.RefundRequest.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.RefundRequest.Ctx(ctx).Data(refundRequestData).Insert()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 更新订单状态为退款中
		_, err = dao.Order.Ctx(ctx).
			Where(do.Order{Id: in.OrderId}).
			Data(do.Order{
				Status:   int(consts.OrderStatusRefunded),
				RefundAt: time.Now(),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 记录操作日志
		g.Log().Infof(ctx, "用户 %d 创建退款申请 %s，订单 %s，金额 %.2f",
			in.UserId, refundNo, order.OrderNo, in.RefundAmount)

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.RefundRequestOutput{
		RefundNo:     refundNo,
		Status:       consts.RefundStatusPending,
		RefundAmount: in.RefundAmount,
		Message:      "退款申请已提交，请等待审核",
	}, nil
}

// ProcessRefundRequest 处理退款申请
func (s *sRefund) ProcessRefundRequest(ctx context.Context, in *model.ProcessRefundRequestInput) error {
	// 获取退款申请
	var refundRequest *entity.RefundRequest
	err := dao.RefundRequest.Ctx(ctx).
		Where(do.RefundRequest{
			Id:     in.RefundRequestId,
			Status: int(consts.RefundStatusPending),
		}).
		Scan(&refundRequest)
	if err != nil {
		return errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}
	if refundRequest == nil {
		return errcode.New(ctx, gcode.CodeValidationFailed)
	}

	// 验证处理权限
	processorId := service.Middleware().GetUserId(ctx)
	if processorId == 0 {
		return errcode.New(ctx, gcode.CodeNotAuthorized)
	}

	// 使用事务处理
	return dao.RefundRequest.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新退款申请状态
		updateData := do.RefundRequest{
			Status:        int(in.Status),
			ProcessorId:   &processorId,
			ProcessRemark: in.ProcessRemark,
		}

		switch in.Status {
		case consts.RefundStatusApproved:
			updateData.ProcessedAt = time.Now()
		case consts.RefundStatusRejected:
			updateData.RejectedAt = time.Now()
		}

		_, err := dao.RefundRequest.Ctx(ctx).
			Where(do.RefundRequest{Id: in.RefundRequestId}).
			Data(updateData).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 如果拒绝退款，恢复订单状态
		if in.Status == consts.RefundStatusRejected {
			_, err = dao.Order.Ctx(ctx).
				Where(do.Order{Id: refundRequest.OrderId}).
				Data(do.Order{
					Status: int(consts.OrderStatusPaid),
				}).
				Update()
			if err != nil {
				return errcode.New(ctx, errcode.PaymentRefundFailed, err)
			}
		}

		return nil
	})
}

// CreateRefund 创建退款记录
func (s *sRefund) CreateRefund(ctx context.Context, in *model.CreateRefundInput) (*model.RefundOutput, error) {
	// 获取退款申请
	var refundRequest *entity.RefundRequest
	err := dao.RefundRequest.Ctx(ctx).
		Where(do.RefundRequest{
			Id:     in.RefundRequestId,
			Status: int(consts.RefundStatusApproved),
		}).
		Scan(&refundRequest)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}
	if refundRequest == nil {
		return nil, errcode.New(ctx, gcode.CodeValidationFailed)
	}

	// 获取支付记录
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).
		Where(do.Payment{Id: refundRequest.PaymentId}).
		Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}
	if payment == nil {
		return nil, errcode.New(ctx, gcode.CodeValidationFailed)
	}

	// 生成退款流水号
	refundNo := s.generateRefundNo(ctx)

	// 创建退款记录
	refundData := do.Refund{
		RefundNo:        refundNo,
		RefundRequestId: refundRequest.Id,
		PaymentId:       refundRequest.PaymentId,
		UserId:          refundRequest.UserId,
		Amount:          refundRequest.RefundAmount,
		Currency:        payment.Currency,
		ExchangeRate:    payment.ExchangeRate,
		Status:          int(consts.RefundDetailedStatusPending),
	}

	// 使用事务创建退款记录
	err = dao.Refund.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 创建退款记录
		result, err := dao.Refund.Ctx(ctx).Data(refundData).Insert()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		refundId, err := result.LastInsertId()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 模拟第三方退款处理
		g.Log().Infof(ctx, "模拟处理第三方退款：%s，金额：%.2f", refundNo, refundRequest.RefundAmount)

		// 退款成功，更新状态
		_, err = dao.Refund.Ctx(ctx).
			Where(do.Refund{Id: uint64(refundId)}).
			Data(do.Refund{
				Status:     int(consts.RefundDetailedStatusSuccess),
				RefundedAt: time.Now(),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 更新退款申请状态为已完成
		_, err = dao.RefundRequest.Ctx(ctx).
			Where(do.RefundRequest{Id: refundRequest.Id}).
			Data(do.RefundRequest{
				Status:      int(consts.RefundStatusCompleted),
				CompletedAt: time.Now(),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 更新支付记录状态
		_, err = dao.Payment.Ctx(ctx).
			Where(do.Payment{Id: payment.Id}).
			Data(do.Payment{
				Status: int(consts.PaymentStatusRefunded),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.RefundOutput{
		RefundNo:     refundNo,
		Status:       consts.RefundDetailedStatusSuccess,
		RefundAmount: refundRequest.RefundAmount,
		Message:      "退款处理成功",
	}, nil
}

// GetRefundRequestList 获取退款申请列表
func (s *sRefund) GetRefundRequestList(ctx context.Context, in *model.GetRefundRequestListInput) (*model.RefundRequestListOutput, error) {
	var entities []*entity.RefundRequest
	var total int

	m := dao.RefundRequest.Ctx(ctx)

	// 用户只能查看自己的退款申请
	if !s.isAdmin(ctx) {
		m = m.Where(do.RefundRequest{UserId: service.Middleware().GetUserId(ctx)})
	}

	// 按状态筛选
	if in.Status > consts.RefundStatusAll {
		m = m.Where(dao.RefundRequest.Columns().Status, in.Status)
	}

	// 分页查询
	err := m.Page(in.Page, in.Size).
		OrderDesc(dao.RefundRequest.Columns().AppliedAt).
		ScanAndCount(&entities, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}

	// 转换为输出格式
	items := make([]*model.RefundRequestItem, 0, len(entities))
	for _, refundEntity := range entities {
		item := &model.RefundRequestItem{
			Id:           refundEntity.Id,
			RefundNo:     refundEntity.RefundNo,
			OrderId:      refundEntity.OrderId,
			UserId:       refundEntity.UserId,
			RefundAmount: refundEntity.RefundAmount,
			RefundReason: refundEntity.RefundReason,
			RefundType:   consts.RefundType(refundEntity.RefundType),
			Description:  refundEntity.Description,
			Status:       consts.RefundStatus(refundEntity.Status),
			RefundMethod: consts.RefundMethod(refundEntity.RefundMethod),
		}

		// 处理时间字段
		if !refundEntity.AppliedAt.IsZero() {
			item.AppliedAt = &refundEntity.AppliedAt
		}
		if !refundEntity.ProcessedAt.IsZero() {
			item.ProcessedAt = &refundEntity.ProcessedAt
		}
		if !refundEntity.CompletedAt.IsZero() {
			item.CompletedAt = &refundEntity.CompletedAt
		}
		if !refundEntity.RejectedAt.IsZero() {
			item.RejectedAt = &refundEntity.RejectedAt
		}

		items = append(items, item)
	}

	return &model.RefundRequestListOutput{
		List:  items,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// GetRefundRequestDetail 获取退款申请详情
func (s *sRefund) GetRefundRequestDetail(ctx context.Context, refundRequestId uint64) (*model.RefundRequestDetailOutput, error) {
	var refundEntity *entity.RefundRequest
	err := dao.RefundRequest.Ctx(ctx).
		Where(do.RefundRequest{Id: refundRequestId}).
		Scan(&refundEntity)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}
	if refundEntity == nil {
		return nil, errcode.New(ctx, gcode.CodeNotFound)
	}

	// 权限检查
	currentUserId := service.Middleware().GetUserId(ctx)
	if !s.isAdmin(ctx) && refundEntity.UserId != currentUserId {
		return nil, errcode.New(ctx, gcode.CodeNotAuthorized)
	}

	// 获取关联的订单信息
	var order *entity.Order
	err = dao.Order.Ctx(ctx).
		Where(do.Order{Id: refundEntity.OrderId}).
		Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}

	// 获取关联的支付信息
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).
		Where(do.Payment{Id: refundEntity.PaymentId}).
		Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}

	// 转换为输出格式
	output := &model.RefundRequestDetailOutput{
		Id:           refundEntity.Id,
		RefundNo:     refundEntity.RefundNo,
		OrderId:      refundEntity.OrderId,
		OrderNo:      order.OrderNo,
		UserId:       refundEntity.UserId,
		PaymentId:    refundEntity.PaymentId,
		PaymentNo:    payment.PaymentNo,
		RefundAmount: refundEntity.RefundAmount,
		RefundReason: refundEntity.RefundReason,
		RefundType:   consts.RefundType(refundEntity.RefundType),
		Description:  refundEntity.Description,
		Status:       consts.RefundStatus(refundEntity.Status),
		RefundMethod: consts.RefundMethod(refundEntity.RefundMethod),
	}

	// 处理时间字段
	if !refundEntity.AppliedAt.IsZero() {
		output.AppliedAt = &refundEntity.AppliedAt
	}
	if !refundEntity.ProcessedAt.IsZero() {
		output.ProcessedAt = &refundEntity.ProcessedAt
	}
	if !refundEntity.CompletedAt.IsZero() {
		output.CompletedAt = &refundEntity.CompletedAt
	}
	if !refundEntity.RejectedAt.IsZero() {
		output.RejectedAt = &refundEntity.RejectedAt
	}

	// 处理可选字段
	if refundEntity.ProcessorId > 0 {
		output.ProcessorId = &refundEntity.ProcessorId
	}
	if refundEntity.ProcessRemark != "" {
		output.ProcessRemark = refundEntity.ProcessRemark
	}
	if refundEntity.EvidenceDescription != "" {
		output.EvidenceDescription = &refundEntity.EvidenceDescription
	}

	return output, nil
}

// generateRefundNo 生成退款单号
func (s *sRefund) generateRefundNo(ctx context.Context) string {
	timestamp := time.Now().Format("20060102150405")
	random := grand.S(6)
	return fmt.Sprintf("RF%s%s", timestamp, random)
}

// isAdmin 检查是否为管理员
func (s *sRefund) isAdmin(ctx context.Context) bool {
	userId := service.Middleware().GetUserId(ctx)
	if userId == 0 {
		return false
	}

	roles := service.Auth().GetUserRoles(ctx, userId)
	for _, role := range roles {
		if role == consts.RoleCodeSuperAdmin || role == consts.RoleCodeAdmin {
			return true
		}
	}
	return false
}
