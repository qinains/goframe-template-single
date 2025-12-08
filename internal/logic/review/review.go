package review

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

type sReview struct{}

func init() {
	service.RegisterReview(New())
}

func New() *sReview {
	return &sReview{}
}

// CreateReview 创建评论
func (s *sReview) CreateReview(ctx context.Context, in *model.CreateReviewInput) (*model.CreateReviewOutput, error) {
	// 检查是否已经评价过
	var existingReview *entity.ProductReview
	err := dao.ProductReview.Ctx(ctx).
		Where(do.ProductReview{
			ProductId: in.ProductId,
			OrderId:   in.OrderId,
			UserId:    in.UserId,
		}).
		Scan(&existingReview)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if existingReview != nil {
		return nil, errcode.New(ctx, gcode.CodeInvalidOperation)
	}

	// 将图片数组转为JSON字符串
	imagesJSON := "[]"
	if len(in.Images) > 0 {
		imagesBytes, err := json.Marshal(in.Images)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		imagesJSON = string(imagesBytes)
	}

	// 将标签数组转为逗号分隔的字符串
	tagsStr := ""
	if len(in.Tags) > 0 {
		tagsStr = strings.Join(in.Tags, ",")
	}

	var reviewId uint64
	// 开启事务
	err = dao.ProductReview.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入评价记录
		result, err := dao.ProductReview.Ctx(ctx).
			Data(do.ProductReview{
				ProductId:          in.ProductId,
				OrderId:            in.OrderId,
				OrderItemId:        in.OrderItemId,
				UserId:             in.UserId,
				Rating:             in.Rating,
				Title:              in.Title,
				Content:            in.Content,
				Images:             imagesJSON,
				Tags:               tagsStr,
				IsAnonymous:        in.IsAnonymous,
				IsVerifiedPurchase: 1, // 默认设为已验证购买
				HelpfulCount:       0,
				NotHelpfulCount:    0,
				Status:             10, // 10=待审核
				AdminReply:         "",
			}).
			Insert()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 获取插入的ID
		id, err := result.LastInsertId()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		reviewId = uint64(id)

		// 更新评价统计
		if err := s.updateReviewStats(ctx, in.ProductId, tx); err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.CreateReviewOutput{
		Id:      reviewId,
		Message: "评价创建成功，等待审核",
	}, nil
}

// GetReviewList 获取评论列表
func (s *sReview) GetReviewList(ctx context.Context, in *model.GetReviewListInput) (*model.GetReviewListOutput, error) {
	// 构建查询
	m := dao.ProductReview.Ctx(ctx).
		Where(dao.ProductReview.Columns().ProductId, in.ProductId).
		Where(dao.ProductReview.Columns().Status, 20) // 20=已发布，只显示已发布的评价

	// 添加过滤条件
	if in.Rating > 0 {
		m = m.Where(dao.ProductReview.Columns().Rating, in.Rating)
	}

	if in.HasImages {
		m = m.Where("JSON_LENGTH(" + dao.ProductReview.Columns().Images + ") > 0")
	}

	if in.HasContent {
		m = m.Where(dao.ProductReview.Columns().Content + " != ''")
	}

	// 排序
	switch in.SortBy {
	case "oldest":
		m = m.OrderAsc(dao.ProductReview.Columns().CreatedAt)
	case "mostHelpful":
		m = m.OrderDesc(dao.ProductReview.Columns().HelpfulCount)
	case "highestRating":
		m = m.OrderDesc(dao.ProductReview.Columns().Rating)
	case "lowestRating":
		m = m.OrderAsc(dao.ProductReview.Columns().Rating)
	default: // newest
		m = m.OrderDesc(dao.ProductReview.Columns().CreatedAt)
	}

	// 查询总数
	var total int
	var reviews []*entity.ProductReview
	err := m.Page(in.Page, in.Size).
		ScanAndCount(&reviews, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为响应格式
	items := make([]*model.ReviewItem, len(reviews))
	for i, review := range reviews {
		// 解析图片JSON
		var images []string
		if review.Images != "" && review.Images != "null" && review.Images != "[]" {
			if err := json.Unmarshal([]byte(review.Images), &images); err != nil {
				g.Log().Warningf(ctx, "解析评价图片失败: %v", err)
				images = []string{}
			}
		}

		// 解析标签
		tags := []string{}
		if review.Tags != "" {
			tags = strings.Split(review.Tags, ",")
		}

		items[i] = &model.ReviewItem{
			Id:                 review.Id,
			ProductId:          review.ProductId,
			OrderId:            review.OrderId,
			UserId:             review.UserId,
			UserName:           "匿名用户", // 可根据隐私设置显示真实用户名或匿名
			UserAvatar:         "",     // 可在后续版本中集成用户头像功能
			Rating:             review.Rating,
			Title:              review.Title,
			Content:            review.Content,
			Images:             images,
			Tags:               tags,
			IsAnonymous:        review.IsAnonymous == 1,
			IsVerifiedPurchase: review.IsVerifiedPurchase == 1,
			HelpfulCount:       int(review.HelpfulCount),
			NotHelpfulCount:    int(review.NotHelpfulCount),
			Status:             consts.ReviewStatus(review.Status),
			AdminReply:         review.AdminReply,
			AdminReplyAt:       &review.AdminReplyAt,
			CreatedAt:          review.CreatedAt,
			UpdatedAt:          review.UpdatedAt,
		}
	}

	return &model.GetReviewListOutput{
		Items: items,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// GetReviewStats 获取评论统计
func (s *sReview) GetReviewStats(ctx context.Context, in *model.GetReviewStatsInput) (*model.GetReviewStatsOutput, error) {
	// 尝试从统计表获取
	var stats *entity.ProductReviewStats
	err := dao.ProductReviewStats.Ctx(ctx).
		Where(dao.ProductReviewStats.Columns().ProductId, in.ProductId).
		Scan(&stats)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 如果统计表没有数据，则实时计算
	if stats == nil {
		return s.calculateReviewStats(ctx, in.ProductId)
	}

	// 解析评价统计
	return &model.GetReviewStatsOutput{
		ProductId:      stats.ProductId,
		TotalCount:     int(stats.TotalReviews),
		AverageRating:  stats.AverageRating,
		GoodRatingRate: s.calculateGoodRatingRate(stats),
		RatingCounts: []int{
			int(stats.Rating1Count),
			int(stats.Rating2Count),
			int(stats.Rating3Count),
			int(stats.Rating4Count),
			int(stats.Rating5Count),
		},
		VerifiedPurchaseCount: int(stats.VerifiedPurchaseCount),
		ImageReviewCount:      int(stats.ImageReviewCount),
		LastReviewId:          stats.LastReviewId,
		LastReviewAt:          &stats.LastReviewAt,
	}, nil
}

// calculateReviewStats 实时计算评价统计
func (s *sReview) calculateReviewStats(ctx context.Context, productId uint64) (*model.GetReviewStatsOutput, error) {
	// 查询所有已发布的评价
	var reviews []*entity.ProductReview
	err := dao.ProductReview.Ctx(ctx).
		Where(do.ProductReview{
			ProductId: productId,
			Status:    20, // 20=已发布
		}).
		Scan(&reviews)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if len(reviews) == 0 {
		return &model.GetReviewStatsOutput{
			ProductId:     productId,
			TotalCount:    0,
			AverageRating: 0,
			RatingCounts:  []int{0, 0, 0, 0, 0},
		}, nil
	}

	// 计算统计数据
	var totalReviews int
	var totalRating float64
	ratingCounts := []int{0, 0, 0, 0, 0} // 1-5星
	var verifiedCount int
	var imageCount int
	var lastReviewId uint64
	var lastReviewAt *time.Time

	for _, review := range reviews {
		totalReviews++
		totalRating += float64(review.Rating)
		ratingCounts[review.Rating-1]++

		if review.IsVerifiedPurchase == 1 {
			verifiedCount++
		}

		if review.Images != "" && review.Images != "null" && review.Images != "[]" {
			imageCount++
		}

		if review.Id > lastReviewId {
			lastReviewId = review.Id
			lastReviewAt = &review.CreatedAt
		}
	}

	averageRating := totalRating / float64(totalReviews)

	return &model.GetReviewStatsOutput{
		ProductId:             productId,
		TotalCount:            totalReviews,
		AverageRating:         averageRating,
		GoodRatingRate:        s.calculateGoodRatingRateFromCounts(ratingCounts, totalReviews),
		RatingCounts:          ratingCounts,
		VerifiedPurchaseCount: verifiedCount,
		ImageReviewCount:      imageCount,
		LastReviewId:          lastReviewId,
		LastReviewAt:          lastReviewAt,
	}, nil
}

// calculateGoodRatingRate 从统计记录计算好评率
func (s *sReview) calculateGoodRatingRate(stats *entity.ProductReviewStats) float64 {
	if stats.TotalReviews == 0 {
		return 0
	}
	goodCount := stats.Rating4Count + stats.Rating5Count
	return float64(goodCount) / float64(stats.TotalReviews) * 100
}

// calculateGoodRatingRateFromCounts 从计数数组计算好评率
func (s *sReview) calculateGoodRatingRateFromCounts(ratingCounts []int, totalReviews int) float64 {
	if totalReviews == 0 {
		return 0
	}
	goodCount := ratingCounts[3] + ratingCounts[4] // 4星和5星
	return float64(goodCount) / float64(totalReviews) * 100
}

// updateReviewStats 更新评价统计
func (s *sReview) updateReviewStats(ctx context.Context, productId uint64, tx gdb.TX) error {
	// 查询该产品的所有评价
	var reviews []*entity.ProductReview
	err := dao.ProductReview.Ctx(ctx).
		Where(dao.ProductReview.Columns().ProductId, productId).
		Scan(&reviews)
	if err != nil {
		return err
	}

	// 计算统计数据
	totalReviews := len(reviews)
	if totalReviews == 0 {
		// 删除统计记录
		_, err := dao.ProductReviewStats.Ctx(ctx).
			Where(dao.ProductReviewStats.Columns().ProductId, productId).
			Delete()
		return err
	}

	var totalRating float64
	ratingCounts := []int{0, 0, 0, 0, 0}
	var verifiedCount int
	var imageCount int
	var lastReviewId uint64
	var lastReviewAt *time.Time

	for _, review := range reviews {
		totalRating += float64(review.Rating)
		ratingCounts[review.Rating-1]++

		if review.IsVerifiedPurchase == 1 {
			verifiedCount++
		}

		if review.Images != "" && review.Images != "null" && review.Images != "[]" {
			imageCount++
		}

		if review.Id > lastReviewId {
			lastReviewId = review.Id
			lastReviewAt = &review.CreatedAt
		}
	}

	averageRating := totalRating / float64(totalReviews)

	// 先尝试更新
	result, err := dao.ProductReviewStats.Ctx(ctx).
		Where(dao.ProductReviewStats.Columns().ProductId, productId).
		Data(do.ProductReviewStats{
			TotalReviews:          totalReviews,
			AverageRating:         averageRating,
			Rating1Count:          ratingCounts[0],
			Rating2Count:          ratingCounts[1],
			Rating3Count:          ratingCounts[2],
			Rating4Count:          ratingCounts[3],
			Rating5Count:          ratingCounts[4],
			VerifiedPurchaseCount: verifiedCount,
			ImageReviewCount:      imageCount,
			LastReviewId:          lastReviewId,
			LastReviewAt:          lastReviewAt,
		}).
		Update()
	if err != nil {
		return err
	}

	// 如果没有更新到记录，则插入新记录
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		_, err = dao.ProductReviewStats.Ctx(ctx).
			Data(do.ProductReviewStats{
				ProductId:             productId,
				TotalReviews:          totalReviews,
				AverageRating:         averageRating,
				Rating1Count:          ratingCounts[0],
				Rating2Count:          ratingCounts[1],
				Rating3Count:          ratingCounts[2],
				Rating4Count:          ratingCounts[3],
				Rating5Count:          ratingCounts[4],
				VerifiedPurchaseCount: verifiedCount,
				ImageReviewCount:      imageCount,
				LastReviewId:          lastReviewId,
				LastReviewAt:          lastReviewAt,
			}).
			Insert()
	}

	return err
}

// GetProductReviewCount 获取商品评论数
func (s *sReview) GetProductReviewCount(ctx context.Context, productId uint64) (int, error) {
	// 优先从统计表获取
	var stats *entity.ProductReviewStats
	err := dao.ProductReviewStats.Ctx(ctx).
		Where(dao.ProductReviewStats.Columns().ProductId, productId).
		Fields(dao.ProductReviewStats.Columns().TotalReviews).
		Scan(&stats)
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if stats != nil {
		return int(stats.TotalReviews), nil
	}

	// 实时计算
	count, err := dao.ProductReview.Ctx(ctx).
		Where(do.ProductReview{
			ProductId: productId,
			Status:    20, // 20=已发布
		}).
		Count()
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return count, nil
}

// MarkReviewHelpful 标记评价有用
func (s *sReview) MarkReviewHelpful(ctx context.Context, in *model.MarkReviewHelpfulInput) (*model.MarkReviewHelpfulOutput, error) {
	// 检查用户是否已经标记过
	var existingHelpful *entity.ProductReviewHelpful
	err := dao.ProductReviewHelpful.Ctx(ctx).
		Where(do.ProductReviewHelpful{
			ReviewId: in.ReviewId,
			UserId:   in.UserId,
		}).
		Scan(&existingHelpful)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	var helpfulCount, notHelpfulCount int

	// 开启事务
	err = dao.ProductReview.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if existingHelpful != nil {
			// 更新现有记录
			_, err := dao.ProductReviewHelpful.Ctx(ctx).
				Where(dao.ProductReviewHelpful.Columns().Id, existingHelpful.Id).
				Data(do.ProductReviewHelpful{
					IsHelpful: in.IsHelpful,
				}).
				Update()
			if err != nil {
				return errcode.New(ctx, errcode.CommonInternalServerError, err)
			}
		} else {
			// 插入新记录
			_, err := dao.ProductReviewHelpful.Ctx(ctx).
				Data(do.ProductReviewHelpful{
					ReviewId:  in.ReviewId,
					UserId:    in.UserId,
					IsHelpful: in.IsHelpful,
					IpAddress: in.IpAddress,
					UserAgent: in.UserAgent,
				}).
				Insert()
			if err != nil {
				return errcode.New(ctx, errcode.CommonInternalServerError, err)
			}
		}

		// 重新计算有用和无用数量
		helpfulResult, err := dao.ProductReviewHelpful.Ctx(ctx).
			Where(dao.ProductReviewHelpful.Columns().ReviewId, in.ReviewId).
			Where(dao.ProductReviewHelpful.Columns().IsHelpful, 1).
			Count()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		helpfulCount = int(helpfulResult)

		notHelpfulResult, err := dao.ProductReviewHelpful.Ctx(ctx).
			Where(dao.ProductReviewHelpful.Columns().ReviewId, in.ReviewId).
			Where(dao.ProductReviewHelpful.Columns().IsHelpful, 0).
			Count()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		notHelpfulCount = int(notHelpfulResult)

		// 更新评价的有用数量
		_, err = dao.ProductReview.Ctx(ctx).
			Where(dao.ProductReview.Columns().Id, in.ReviewId).
			Data(do.ProductReview{
				HelpfulCount:    helpfulCount,
				NotHelpfulCount: notHelpfulCount,
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.MarkReviewHelpfulOutput{
		Success:      true,
		HelpfulCount: helpfulCount,
	}, nil
}

// ReportReview 举报评价
func (s *sReview) ReportReview(ctx context.Context, in *model.ReportReviewInput) (*model.ReportReviewOutput, error) {
	// 检查是否已经举报过
	var existingReport *entity.ProductReviewReport
	err := dao.ProductReviewReport.Ctx(ctx).
		Where(do.ProductReviewReport{
			ReviewId: in.ReviewId,
			UserId:   in.UserId,
			Status:   10, // 10=待处理
		}).
		Scan(&existingReport)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if existingReport != nil {
		return nil, errcode.New(ctx, gcode.CodeInvalidOperation)
	}

	// 开启事务
	var reportId int64
	err = dao.ProductReviewReport.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入举报记录
		result, err := dao.ProductReviewReport.Ctx(ctx).
			Data(do.ProductReviewReport{
				ReviewId:    in.ReviewId,
				UserId:      in.UserId,
				Reason:      in.Reason,
				Description: in.Description,
				Status:      10, // 10=待处理
			}).
			Insert()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 获取举报ID
		reportId, err = result.LastInsertId()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 更新评价的举报计数
		_, err = dao.ProductReview.Ctx(ctx).
			Where(dao.ProductReview.Columns().Id, in.ReviewId).
			Data("report_count = report_count + 1").
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.ReportReviewOutput{
		ReportId: uint64(reportId),
		Message:  "举报成功，我们会尽快处理",
	}, nil
}

// GetMyReviews 获取我的评价
func (s *sReview) GetMyReviews(ctx context.Context, in *model.GetMyReviewsInput) (*model.GetMyReviewsOutput, error) {
	// 构建查询
	m := dao.ProductReview.Ctx(ctx).
		Where(dao.ProductReview.Columns().UserId, in.UserId)

	// 添加过滤条件
	if in.Status > 0 {
		m = m.Where(dao.ProductReview.Columns().Status, in.Status)
	}
	if in.ProductId > 0 {
		m = m.Where(dao.ProductReview.Columns().ProductId, in.ProductId)
	}

	// 排序
	m = m.OrderDesc(dao.ProductReview.Columns().CreatedAt)

	// 查询总数
	var total int
	var reviews []*entity.ProductReview
	err := m.Page(in.Page, in.Size).
		ScanAndCount(&reviews, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为响应格式
	items := make([]*model.MyReviewItem, len(reviews))
	for i, review := range reviews {
		// 解析图片JSON
		var images []string
		if review.Images != "" && review.Images != "null" && review.Images != "[]" {
			if err := json.Unmarshal([]byte(review.Images), &images); err != nil {
				g.Log().Warningf(ctx, "解析评价图片失败: %v", err)
				images = []string{}
			}
		}

		// 获取商品信息
		productName := "未知商品"
		productImage := ""
		var product *entity.Product
		err := dao.Product.Ctx(ctx).
			Fields(dao.Product.Columns().Name, dao.Product.Columns().Images).
			Where(dao.Product.Columns().Id, review.ProductId).
			Scan(&product)
		if err == nil && product != nil {
			productName = product.Name
			productImage = product.Images
		}

		items[i] = &model.MyReviewItem{
			Id:              review.Id,
			ProductId:       review.ProductId,
			ProductName:     productName,
			ProductImage:    productImage,
			OrderId:         review.OrderId,
			Rating:          review.Rating,
			Title:           review.Title,
			Content:         review.Content,
			Images:          images,
			Status:          consts.ReviewStatus(review.Status),
			AdminReply:      review.AdminReply,
			AdminReplyAt:    &review.AdminReplyAt,
			HelpfulCount:    int(review.HelpfulCount),
			NotHelpfulCount: int(review.NotHelpfulCount),
			CreatedAt:       review.CreatedAt,
			UpdatedAt:       review.UpdatedAt,
		}
	}

	return &model.GetMyReviewsOutput{
		List:  items,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// UpdateReview 更新评价
func (s *sReview) UpdateReview(ctx context.Context, in *model.UpdateReviewInput) (*model.UpdateReviewOutput, error) {
	// 检查评价是否存在且属于该用户
	var review *entity.ProductReview
	err := dao.ProductReview.Ctx(ctx).
		Where(do.ProductReview{
			Id:     in.Id,
			UserId: in.UserId,
		}).
		Scan(&review)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if review == nil {
		return nil, errcode.New(ctx, gcode.CodeNotFound)
	}

	// 将图片数组转为JSON字符串
	imagesJSON := "[]"
	if len(in.Images) > 0 {
		imagesBytes, err := json.Marshal(in.Images)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		imagesJSON = string(imagesBytes)
	}

	// 将标签数组转为逗号分隔的字符串
	tagsStr := ""
	if len(in.Tags) > 0 {
		tagsStr = strings.Join(in.Tags, ",")
	}

	// 更新评价
	_, err = dao.ProductReview.Ctx(ctx).
		Where(dao.ProductReview.Columns().Id, in.Id).
		Data(do.ProductReview{
			Rating:  in.Rating,
			Title:   in.Title,
			Content: in.Content,
			Images:  imagesJSON,
			Tags:    tagsStr,
		}).
		Update()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &model.UpdateReviewOutput{
		Success: true,
	}, nil
}

// DeleteReview 删除评价
func (s *sReview) DeleteReview(ctx context.Context, in *model.DeleteReviewInput) (*model.DeleteReviewOutput, error) {
	// 检查评价是否存在且属于该用户
	var review *entity.ProductReview
	err := dao.ProductReview.Ctx(ctx).
		Where(do.ProductReview{
			Id:     in.Id,
			UserId: in.UserId,
		}).
		Scan(&review)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if review == nil {
		return nil, errcode.New(ctx, gcode.CodeNotFound)
	}

	// 开启事务
	err = dao.ProductReview.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除评价
		_, err := dao.ProductReview.Ctx(ctx).
			Where(dao.ProductReview.Columns().Id, in.Id).
			Delete()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 删除相关的有用标记记录
		_, err = dao.ProductReviewHelpful.Ctx(ctx).
			Where(dao.ProductReviewHelpful.Columns().ReviewId, in.Id).
			Delete()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 删除相关的举报记录
		_, err = dao.ProductReviewReport.Ctx(ctx).
			Where(dao.ProductReviewReport.Columns().ReviewId, in.Id).
			Delete()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 更新评价统计
		if err := s.updateReviewStats(ctx, review.ProductId, tx); err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.DeleteReviewOutput{
		Success: true,
	}, nil
}

// AdminReviewList 管理员获取评价列表
func (s *sReview) AdminReviewList(ctx context.Context, in *model.AdminReviewListInput) (*model.AdminReviewListOutput, error) {
	// 构建查询
	m := dao.ProductReview.Ctx(ctx)

	// 添加过滤条件
	if in.ProductId > 0 {
		m = m.Where(dao.ProductReview.Columns().ProductId, in.ProductId)
	}
	if in.UserId > 0 {
		m = m.Where(dao.ProductReview.Columns().UserId, in.UserId)
	}
	if in.Status > 0 {
		m = m.Where(dao.ProductReview.Columns().Status, in.Status)
	}
	if in.Rating > 0 {
		m = m.Where(dao.ProductReview.Columns().Rating, in.Rating)
	}
	if in.HasImages {
		m = m.Where("JSON_LENGTH(" + dao.ProductReview.Columns().Images + ") > 0")
	}
	if in.Keyword != "" {
		m = m.Where(fmt.Sprintf("(%s LIKE ? OR %s LIKE ?)",
			dao.ProductReview.Columns().Title,
			dao.ProductReview.Columns().Content), "%"+in.Keyword+"%", "%"+in.Keyword+"%")
	}

	// 排序
	switch in.SortBy {
	case "oldest":
		m = m.OrderAsc(dao.ProductReview.Columns().CreatedAt)
	case "mostHelpful":
		m = m.OrderDesc(dao.ProductReview.Columns().HelpfulCount)
	case "highestRating":
		m = m.OrderDesc(dao.ProductReview.Columns().Rating)
	case "lowestRating":
		m = m.OrderAsc(dao.ProductReview.Columns().Rating)
	case "mostReported":
		m = m.OrderDesc("reportCount")
	default: // newest
		m = m.OrderDesc(dao.ProductReview.Columns().CreatedAt)
	}

	// 查询总数
	var total int
	var reviews []*entity.ProductReview
	err := m.Page(in.Page, in.Size).
		ScanAndCount(&reviews, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为响应格式
	items := make([]*model.AdminReviewItem, len(reviews))
	for i, review := range reviews {
		// 解析图片JSON
		var images []string
		if review.Images != "" && review.Images != "null" && review.Images != "[]" {
			if err := json.Unmarshal([]byte(review.Images), &images); err != nil {
				g.Log().Warningf(ctx, "解析评价图片失败: %v", err)
				images = []string{}
			}
		}

		// 解析标签
		tags := []string{}
		if review.Tags != "" {
			tags = strings.Split(review.Tags, ",")
		}

		// 获取举报数量
		reportCount := 0
		reportCountResult, err := dao.ProductReviewReport.Ctx(ctx).
			Where(dao.ProductReviewReport.Columns().ReviewId, review.Id).
			Count()
		if err == nil {
			reportCount = reportCountResult
		}

		// 获取用户信息
		userName := "未知用户"
		userAvatar := ""
		var user *entity.User
		err = dao.User.Ctx(ctx).
			Fields(dao.User.Columns().Name, dao.User.Columns().Avatar).
			Where(dao.User.Columns().Id, review.UserId).
			Scan(&user)
		if err == nil && user != nil {
			userName = user.Name
			userAvatar = user.Avatar
		}

		// 获取商品信息
		productName := "未知商品"
		productImage := ""
		var product *entity.Product
		err = dao.Product.Ctx(ctx).
			Fields(dao.Product.Columns().Name, dao.Product.Columns().Images).
			Where(dao.Product.Columns().Id, review.ProductId).
			Scan(&product)
		if err == nil && product != nil {
			productName = product.Name
			productImage = product.Images
		}

		items[i] = &model.AdminReviewItem{
			Id:                 review.Id,
			ProductId:          review.ProductId,
			ProductName:        productName,
			ProductImage:       productImage,
			OrderId:            review.OrderId,
			UserId:             review.UserId,
			UserName:           userName,
			UserAvatar:         userAvatar,
			Rating:             review.Rating,
			Title:              review.Title,
			Content:            review.Content,
			Images:             images,
			Tags:               tags,
			IsAnonymous:        review.IsAnonymous == 1,
			IsVerifiedPurchase: review.IsVerifiedPurchase == 1,
			HelpfulCount:       int(review.HelpfulCount),
			NotHelpfulCount:    int(review.NotHelpfulCount),
			Status:             consts.ReviewStatus(review.Status),
			AdminReply:         review.AdminReply,
			AdminReplyAt:       &review.AdminReplyAt,
			ReportCount:        reportCount,
			CreatedAt:          review.CreatedAt,
			UpdatedAt:          review.UpdatedAt,
		}
	}

	return &model.AdminReviewListOutput{
		List:  items,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// AdminReviewApproval 管理员审核评价
func (s *sReview) AdminReviewApproval(ctx context.Context, in *model.AdminReviewApprovalInput) (*model.AdminReviewApprovalOutput, error) {
	// 检查评价是否存在
	var review *entity.ProductReview
	err := dao.ProductReview.Ctx(ctx).
		Where(do.ProductReview{Id: in.Id}).
		Scan(&review)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if review == nil {
		return nil, errcode.New(ctx, gcode.CodeNotFound)
	}

	// 构建更新数据
	updateData := do.ProductReview{
		Status: in.Status,
	}

	// 如果有管理员回复，添加到更新数据中
	if in.AdminReply != "" {
		updateData.AdminReply = in.AdminReply
		updateData.AdminReplyAt = time.Now()
	}

	// 开启事务
	err = dao.ProductReview.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新评价状态
		_, err := dao.ProductReview.Ctx(ctx).
			Where(dao.ProductReview.Columns().Id, in.Id).
			Data(updateData).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 如果状态变为已发布，更新评价统计
		if in.Status == 20 { // 20=已发布
			if err := s.updateReviewStats(ctx, review.ProductId, tx); err != nil {
				return errcode.New(ctx, errcode.CommonInternalServerError, err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.AdminReviewApprovalOutput{
		Success: true,
	}, nil
}

// AdminReviewReply 管理员回复评价
func (s *sReview) AdminReviewReply(ctx context.Context, in *model.AdminReviewReplyInput) (*model.AdminReviewReplyOutput, error) {
	// 检查评价是否存在
	var review *entity.ProductReview
	err := dao.ProductReview.Ctx(ctx).
		Where(do.ProductReview{Id: in.Id}).
		Scan(&review)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if review == nil {
		return nil, errcode.New(ctx, gcode.CodeNotFound)
	}

	// 更新管理员回复
	_, err = dao.ProductReview.Ctx(ctx).
		Where(dao.ProductReview.Columns().Id, in.Id).
		Data(do.ProductReview{
			AdminReply:   in.AdminReply,
			AdminReplyAt: time.Now(),
		}).
		Update()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &model.AdminReviewReplyOutput{
		Success: true,
	}, nil
}

// AdminReviewReportList 管理员获取举报列表
func (s *sReview) AdminReviewReportList(ctx context.Context, in *model.AdminReviewReportListInput) (*model.AdminReviewReportListOutput, error) {
	// 构建查询
	m := dao.ProductReviewReport.Ctx(ctx).
		As("r").
		LeftJoin(dao.ProductReview.Table(), "p", "r."+dao.ProductReviewReport.Columns().ReviewId+"=p."+dao.ProductReview.Columns().Id).
		LeftJoin(dao.User.Table(), "u", "r."+dao.ProductReviewReport.Columns().UserId+"=u."+dao.User.Columns().Id).
		FieldsPrefix("r", "*").
		FieldsPrefix("p", dao.ProductReview.Columns().Title).
		FieldsPrefix("p", dao.ProductReview.Columns().Content).
		FieldsPrefix("u", dao.User.Columns().Name)

	// 添加过滤条件
	if in.Status > 0 {
		m = m.WherePrefix("r", dao.ProductReviewReport.Columns().Status, in.Status)
	}
	if in.Reason != "" {
		m = m.WherePrefix("r", dao.ProductReviewReport.Columns().Reason, in.Reason)
	}

	// 排序
	switch in.SortBy {
	case "oldest":
		m = m.Order("r." + dao.ProductReviewReport.Columns().CreatedAt)
	case "mostReported":
		m = m.OrderDesc("reportCount")
	default: // newest
		m = m.OrderDesc("r." + dao.ProductReviewReport.Columns().CreatedAt)
	}

	// 查询总数
	var total int
	var reports []*model.AdminReviewReportItem
	err := m.Page(in.Page, in.Size).
		ScanAndCount(&reports, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &model.AdminReviewReportListOutput{
		List:  reports,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// AdminProcessReport 管理员处理举报
func (s *sReview) AdminProcessReport(ctx context.Context, in *model.AdminProcessReportInput) (*model.AdminProcessReportOutput, error) {
	// 检查举报是否存在
	var report *entity.ProductReviewReport
	err := dao.ProductReviewReport.Ctx(ctx).
		Where(do.ProductReviewReport{Id: in.Id}).
		Scan(&report)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if report == nil {
		return nil, errcode.New(ctx, gcode.CodeNotFound)
	}

	// 开启事务
	err = dao.ProductReviewReport.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新举报状态
		_, err := dao.ProductReviewReport.Ctx(ctx).
			Where(dao.ProductReviewReport.Columns().Id, in.Id).
			Data(do.ProductReviewReport{
				Status:      in.Status,
				AdminNote:   in.AdminNote,
				ProcessedBy: in.ProcessedBy,
				ProcessedAt: time.Now(),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 根据处理动作执行相应操作
		if in.Action != "" {
			switch in.Action {
			case "hideReview":
				// 隐藏评价
				_, err = dao.ProductReview.Ctx(ctx).
					Where(dao.ProductReview.Columns().Id, report.ReviewId).
					Data(do.ProductReview{
						Status: 40, // 40=已隐藏
					}).
					Update()
				if err != nil {
					return errcode.New(ctx, errcode.CommonInternalServerError, err)
				}
			case "deleteReview":
				// 删除评价
				_, err = dao.ProductReview.Ctx(ctx).
					Where(dao.ProductReview.Columns().Id, report.ReviewId).
					Delete()
				if err != nil {
					return errcode.New(ctx, errcode.CommonInternalServerError, err)
				}
			case "warningUser":
				// 警告用户（这里可以发送通知等操作）
				g.Log().Infof(ctx, "警告用户 %d 关于举报 %d", report.UserId, report.Id)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.AdminProcessReportOutput{
		Success: true,
	}, nil
}
