// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package review

import (
	"context"

	"goframe-template-single/api/review/v1"
)

type IReviewV1 interface {
	CreateReview(ctx context.Context, req *v1.CreateReviewReq) (res *v1.CreateReviewRes, err error)
	GetReviewList(ctx context.Context, req *v1.GetReviewListReq) (res *v1.GetReviewListRes, err error)
	GetReviewStats(ctx context.Context, req *v1.GetReviewStatsReq) (res *v1.GetReviewStatsRes, err error)
	MarkReviewHelpful(ctx context.Context, req *v1.MarkReviewHelpfulReq) (res *v1.MarkReviewHelpfulRes, err error)
	ReportReview(ctx context.Context, req *v1.ReportReviewReq) (res *v1.ReportReviewRes, err error)
	GetMyReviews(ctx context.Context, req *v1.GetMyReviewsReq) (res *v1.GetMyReviewsRes, err error)
	UpdateReview(ctx context.Context, req *v1.UpdateReviewReq) (res *v1.UpdateReviewRes, err error)
	DeleteReview(ctx context.Context, req *v1.DeleteReviewReq) (res *v1.DeleteReviewRes, err error)
	AdminReviewList(ctx context.Context, req *v1.AdminReviewListReq) (res *v1.AdminReviewListRes, err error)
	AdminReviewApproval(ctx context.Context, req *v1.AdminReviewApprovalReq) (res *v1.AdminReviewApprovalRes, err error)
	AdminReviewReply(ctx context.Context, req *v1.AdminReviewReplyReq) (res *v1.AdminReviewReplyRes, err error)
	AdminReviewReportList(ctx context.Context, req *v1.AdminReviewReportListReq) (res *v1.AdminReviewReportListRes, err error)
	AdminProcessReport(ctx context.Context, req *v1.AdminProcessReportReq) (res *v1.AdminProcessReportRes, err error)
}
