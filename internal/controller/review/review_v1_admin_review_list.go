package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AdminReviewList 管理员获取评价列表请求
func (c *ControllerV1) AdminReviewList(ctx context.Context, req *v1.AdminReviewListReq) (res *v1.AdminReviewListRes, err error) {
	// 获取当前管理员ID
	adminId := service.Middleware().GetUserId(ctx)
	if adminId == 0 {
		return nil, errcode.New(ctx, errcode.AdminNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().AdminReviewList(ctx, &model.AdminReviewListInput{
		Page:       req.Page,
		Size:       req.Size,
		ProductId:  req.ProductId,
		UserId:     req.UserId,
		Status:     req.Status,
		Rating:     req.Rating,
		HasImages:  req.HasImages,
		IsReported: req.IsReported,
		Keyword:    req.Keyword,
		StartDate:  req.StartDate,
		EndDate:    req.EndDate,
		SortBy:     req.SortBy,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为API响应格式
	list := make([]v1.AdminReviewItemRes, len(result.List))
	for i, item := range result.List {
		list[i] = v1.AdminReviewItemRes{
			Id:                 item.Id,
			ProductId:          item.ProductId,
			ProductName:        item.ProductName,
			ProductImage:       item.ProductImage,
			OrderId:            item.OrderId,
			UserId:             item.UserId,
			UserName:           item.UserName,
			UserAvatar:         item.UserAvatar,
			Rating:             item.Rating,
			Title:              item.Title,
			Content:            item.Content,
			Images:             item.Images,
			Tags:               item.Tags,
			IsAnonymous:        item.IsAnonymous,
			IsVerifiedPurchase: item.IsVerifiedPurchase,
			HelpfulCount:       item.HelpfulCount,
			NotHelpfulCount:    item.NotHelpfulCount,
			Status:             item.Status,
			AdminReply:         item.AdminReply,
			ReportCount:        item.ReportCount,
			CreatedAt:          item.CreatedAt,
			UpdatedAt:          item.UpdatedAt,
		}
		// 设置管理员回复时间
		if item.AdminReplyAt != nil {
			list[i].AdminReplyAt = item.AdminReplyAt
		}
	}

	return &v1.AdminReviewListRes{
		List:  list,
		Total: result.Total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}
