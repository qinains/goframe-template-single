package review

import (
	"context"
	"time"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetReviewStats 获取评价统计请求
func (c *ControllerV1) GetReviewStats(ctx context.Context, req *v1.GetReviewStatsReq) (res *v1.GetReviewStatsRes, err error) {
	// 调用服务层
	result, err := service.Review().GetReviewStats(ctx, &model.GetReviewStatsInput{
		ProductId: req.ProductId,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 设置时间字段
	var lastReviewAt *time.Time
	if result.LastReviewAt != nil {
		lastReviewAt = result.LastReviewAt
	}

	return &v1.GetReviewStatsRes{
		ProductId:             req.ProductId,
		TotalCount:            result.TotalCount,
		AverageRating:         result.AverageRating,
		GoodRatingRate:        result.GoodRatingRate,
		RatingCounts:          result.RatingCounts,
		VerifiedPurchaseCount: result.VerifiedPurchaseCount,
		ImageReviewCount:      result.ImageReviewCount,
		LastReviewId:          result.LastReviewId,
		LastReviewAt:          lastReviewAt,
	}, nil
}
