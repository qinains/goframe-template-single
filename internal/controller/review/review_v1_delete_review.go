package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// DeleteReview 删除评价请求
func (c *ControllerV1) DeleteReview(ctx context.Context, req *v1.DeleteReviewReq) (res *v1.DeleteReviewRes, err error) {
	// 获取当前用户ID
	userId := service.Middleware().GetUserId(ctx)
	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().DeleteReview(ctx, &model.DeleteReviewInput{
		Id:     req.Id,
		UserId: userId,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.DeleteReviewRes{
		Success: result.Success,
	}, nil
}
