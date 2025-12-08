package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetReviewList 获取评价列表
func (c *ControllerV1) GetReviewList(ctx context.Context, req *v1.GetReviewListReq) (res *v1.GetReviewListRes, err error) {
	// 设置默认分页参数
	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.Size
	if size <= 0 {
		size = 10
	}

	// 调用服务层
	result, err := service.Review().GetReviewList(ctx, &model.GetReviewListInput{
		ProductId:  req.ProductId,
		Page:       page,
		Size:       size,
		Rating:     req.Rating,
		HasImages:  req.HasImages,
		HasContent: req.HasContent,
		SortBy:     req.SortBy,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为API响应格式
	items := make([]*v1.ReviewItemRes, len(result.Items))
	for i, item := range result.Items {
		items[i] = &v1.ReviewItemRes{
			Id:                 item.Id,
			ProductId:          item.ProductId,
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
			CreatedAt:          item.CreatedAt,
			UpdatedAt:          item.UpdatedAt,
		}
		// 设置管理员回复时间
		if item.AdminReplyAt != nil {
			items[i].AdminReplyAt = item.AdminReplyAt
		}
	}

	// 转换指针slice为值slice以便API响应
	list := make([]v1.ReviewItemRes, len(items))
	for i, item := range items {
		if item != nil {
			list[i] = *item
		}
	}

	return &v1.GetReviewListRes{
		List:  list,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.Size,
	}, nil
}
