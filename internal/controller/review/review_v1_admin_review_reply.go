package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AdminReviewReply 管理员回复评价请求
func (c *ControllerV1) AdminReviewReply(ctx context.Context, req *v1.AdminReviewReplyReq) (res *v1.AdminReviewReplyRes, err error) {
	// 获取当前管理员ID
	adminId := service.Middleware().GetUserId(ctx)
	if adminId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().AdminReviewReply(ctx, &model.AdminReviewReplyInput{
		Id:          req.Id,
		AdminReply:  req.AdminReply,
		ProcessedBy: adminId,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.AdminReviewReplyRes{
		Success: result.Success,
	}, nil
}
