package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetMyReviews 获取我的评价请求
func (c *ControllerV1) GetMyReviews(ctx context.Context, req *v1.GetMyReviewsReq) (res *v1.GetMyReviewsRes, err error) {
	// 获取当前用户ID
	userId := service.Middleware().GetUserId(ctx)
	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().GetMyReviews(ctx, &model.GetMyReviewsInput{
		UserId:    userId,
		Page:      req.Page,
		Size:      req.Size,
		Status:    req.Status,
		ProductId: req.ProductId,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为API响应格式
	list := make([]v1.MyReviewItemRes, len(result.List))
	for i, item := range result.List {
		list[i] = v1.MyReviewItemRes{
			Id:              item.Id,
			ProductId:       item.ProductId,
			ProductName:     item.ProductName,
			ProductImage:    item.ProductImage,
			OrderId:         item.OrderId,
			Rating:          item.Rating,
			Title:           item.Title,
			Content:         item.Content,
			Images:          item.Images,
			Status:          item.Status,
			AdminReply:      item.AdminReply,
			HelpfulCount:    item.HelpfulCount,
			NotHelpfulCount: item.NotHelpfulCount,
			CreatedAt:       item.CreatedAt,
			UpdatedAt:       item.UpdatedAt,
		}
	}

	return &v1.GetMyReviewsRes{
		List:  list,
		Total: result.Total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}
