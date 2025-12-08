package product

import (
	"context"

	v1 "goframe-template-single/api/product/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ProductStatistics 产品统计请求
func (c *ControllerV1) ProductStatistics(ctx context.Context, req *v1.ProductStatisticsReq) (res *v1.ProductStatisticsRes, err error) {
	// 构建服务输入参数
	input := &model.ProductGetInput{
		Id: req.ProductId,
	}

	// 调用服务层获取产品基本信息
	output, err := service.Product().Get(ctx, input)
	if err != nil {
		return nil, err
	}

	// 获取产品统计数据
	productId := req.ProductId

	// 1. 获取浏览统计数据（当前版本暂不记录浏览数据，返回0）
	totalViews := 0

	// 2. 获取销售和收入数据
	totalSales := output.SoldCount
	totalRevenue := float64(totalSales) * output.Price

	// 3. 获取评论统计数据
	var reviewCount int
	var averageRating float64

	reviewCount, _ = service.Review().GetProductReviewCount(ctx, productId)
	reviewStats, _ := service.Review().GetReviewStats(ctx, &model.GetReviewStatsInput{
		ProductId: productId,
	})
	averageRating = reviewStats.AverageRating

	// 4. 获取收藏数据
	wishlistCount := 0

	// 5. 获取购物车添加次数
	cartAddCount := 0

	// 6. 计算转化率
	conversionRate := 0.0
	if totalViews > 0 {
		conversionRate = float64(totalSales) / float64(totalViews)
	}

	// 构建响应
	res = &v1.ProductStatisticsRes{
		// 基本信息
		Id:            output.Id,
		Name:          output.Name,
		CategoryId:    output.CategoryId,
		CategoryName:  output.CategoryName,
		BusinessType:  output.BusinessType,
		BasePrice:     output.Price,
		OriginalPrice: output.OriginalPrice,
		StockQuantity: output.StockQuantity,
		Status:        getStatusString(output.Status),
		CreatedAt:     output.CreatedAt,
		UpdatedAt:     output.UpdatedAt,

		// 统计信息
		TotalViews:     totalViews,
		TotalSales:     totalSales,
		TotalRevenue:   totalRevenue,
		AverageRating:  averageRating,
		ReviewCount:    reviewCount,
		WishlistCount:  wishlistCount,
		CartAddCount:   cartAddCount,
		ConversionRate: conversionRate,
	}

	return res, nil
}

// getStatusString 将状态码转换为状态字符串
