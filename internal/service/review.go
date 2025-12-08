// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
)

type (
	IReview interface {
		// CreateReview 创建评论
		CreateReview(ctx context.Context, in *model.CreateReviewInput) (*model.CreateReviewOutput, error)
		// GetReviewList 获取评论列表
		GetReviewList(ctx context.Context, in *model.GetReviewListInput) (*model.GetReviewListOutput, error)
		// GetReviewStats 获取评论统计
		GetReviewStats(ctx context.Context, in *model.GetReviewStatsInput) (*model.GetReviewStatsOutput, error)
		// GetProductReviewCount 获取商品评论数
		GetProductReviewCount(ctx context.Context, productId uint64) (int, error)
		// MarkReviewHelpful 标记评价有用
		MarkReviewHelpful(ctx context.Context, in *model.MarkReviewHelpfulInput) (*model.MarkReviewHelpfulOutput, error)
		// ReportReview 举报评价
		ReportReview(ctx context.Context, in *model.ReportReviewInput) (*model.ReportReviewOutput, error)
		// GetMyReviews 获取我的评价
		GetMyReviews(ctx context.Context, in *model.GetMyReviewsInput) (*model.GetMyReviewsOutput, error)
		// UpdateReview 更新评价
		UpdateReview(ctx context.Context, in *model.UpdateReviewInput) (*model.UpdateReviewOutput, error)
		// DeleteReview 删除评价
		DeleteReview(ctx context.Context, in *model.DeleteReviewInput) (*model.DeleteReviewOutput, error)
		// AdminReviewList 管理员获取评价列表
		AdminReviewList(ctx context.Context, in *model.AdminReviewListInput) (*model.AdminReviewListOutput, error)
		// AdminReviewApproval 管理员审核评价
		AdminReviewApproval(ctx context.Context, in *model.AdminReviewApprovalInput) (*model.AdminReviewApprovalOutput, error)
		// AdminReviewReply 管理员回复评价
		AdminReviewReply(ctx context.Context, in *model.AdminReviewReplyInput) (*model.AdminReviewReplyOutput, error)
		// AdminReviewReportList 管理员获取举报列表
		AdminReviewReportList(ctx context.Context, in *model.AdminReviewReportListInput) (*model.AdminReviewReportListOutput, error)
		// AdminProcessReport 管理员处理举报
		AdminProcessReport(ctx context.Context, in *model.AdminProcessReportInput) (*model.AdminProcessReportOutput, error)
	}
)

var (
	localReview IReview
)

func Review() IReview {
	if localReview == nil {
		panic("implement not found for interface IReview, forgot register?")
	}
	return localReview
}

func RegisterReview(i IReview) {
	localReview = i
}
