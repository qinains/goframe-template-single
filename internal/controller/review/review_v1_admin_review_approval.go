package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AdminReviewApproval 管理员审核评价请求
func (c *ControllerV1) AdminReviewApproval(ctx context.Context, req *v1.AdminReviewApprovalReq) (res *v1.AdminReviewApprovalRes, err error) {
	// 获取当前管理员ID
	adminId := service.Middleware().GetUserId(ctx)
	if adminId == 0 {
		return nil, errcode.New(ctx, errcode.AdminNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().AdminReviewApproval(ctx, &model.AdminReviewApprovalInput{
		Id:           req.Id,
		Status:       req.Status,
		AdminReply:   req.AdminReply,
		RejectReason: req.RejectReason,
		ProcessedBy:  adminId,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.AdminReviewApprovalRes{
		Success: result.Success,
	}, nil
}
