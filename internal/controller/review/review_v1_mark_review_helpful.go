package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// MarkReviewHelpful 标记评价有用请求
func (c *ControllerV1) MarkReviewHelpful(ctx context.Context, req *v1.MarkReviewHelpfulReq) (res *v1.MarkReviewHelpfulRes, err error) {
	// 获取当前用户ID
	userId := service.Middleware().GetUserId(ctx)
	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().MarkReviewHelpful(ctx, &model.MarkReviewHelpfulInput{
		ReviewId:  req.Id,
		UserId:    userId,
		IsHelpful: req.IsHelpful,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.MarkReviewHelpfulRes{
		Success:      result.Success,
		HelpfulCount: result.HelpfulCount,
	}, nil
}
