package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// UpdateReview 更新评价请求
func (c *ControllerV1) UpdateReview(ctx context.Context, req *v1.UpdateReviewReq) (res *v1.UpdateReviewRes, err error) {
	// 获取当前用户ID
	userId := service.Middleware().GetUserId(ctx)
	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().UpdateReview(ctx, &model.UpdateReviewInput{
		Id:      req.Id,
		UserId:  userId,
		Rating:  req.Rating,
		Title:   req.Title,
		Content: req.Content,
		Images:  req.Images,
		Tags:    req.Tags,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.UpdateReviewRes{
		Success: result.Success,
	}, nil
}
