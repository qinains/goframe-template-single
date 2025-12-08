package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CreateReview 创建评价
func (c *ControllerV1) CreateReview(ctx context.Context, req *v1.CreateReviewReq) (res *v1.CreateReviewRes, err error) {
	// 获取当前用户ID
	userId := service.Middleware().GetUserId(ctx)
	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 构建服务输入
	images := []string{}
	if req.Images != nil {
		images = req.Images
	}

	tags := []string{}
	if req.Tags != nil {
		tags = req.Tags
	}

	// 调用服务层
	result, err := service.Review().CreateReview(ctx, &model.CreateReviewInput{
		ProductId:   req.ProductId,
		OrderId:     req.OrderId,
		OrderItemId: req.OrderItemId,
		UserId:      userId,
		Rating:      req.Rating,
		Title:       req.Title,
		Content:     req.Content,
		Images:      images,
		Tags:        tags,
		IsAnonymous: req.IsAnonymous,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.CreateReviewRes{
		ReviewId: result.Id,
		Message:  result.Message,
	}, nil
}
