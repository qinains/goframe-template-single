package product

import (
	"context"

	v1 "goframe-template-single/api/product/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ProductRecommend 产品推荐请求
func (c *ControllerV1) ProductRecommend(ctx context.Context, req *v1.ProductRecommendReq) (res *v1.ProductRecommendRes, err error) {
	// 设置默认推荐数量
	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}

	// 构建服务输入参数
	input := &model.ProductListInput{
		Page: 1,
		Size: limit,
	}

	// 根据推荐类型设置查询条件
	switch req.Type {
	case "similar":
		// 相似产品：根据当前产品的分类查找相关产品
		if req.ProductId > 0 {
			// 先获取当前产品信息
			product, err := service.Product().Get(ctx, &model.ProductGetInput{Id: req.ProductId})
			if err != nil {
				return nil, err
			}
			input.CategoryId = &product.CategoryId
		}
	case "bought_together":
		// 一起购买：查找同分类的热销产品
		if req.ProductId > 0 {
			product, err := service.Product().Get(ctx, &model.ProductGetInput{Id: req.ProductId})
			if err != nil {
				return nil, err
			}
			input.CategoryId = &product.CategoryId
		}
		input.SortField = "sold_count"
		input.SortOrder = "desc"
	case "best_sellers":
		// 热销产品：按销量排序
		input.SortField = "sold_count"
		input.SortOrder = "desc"
	case "new_arrivals":
		// 新品：按创建时间排序
		input.SortField = "created_at"
		input.SortOrder = "desc"
	default:
		// 默认按创建时间排序
		input.SortField = "created_at"
		input.SortOrder = "desc"
	}

	// 调用服务层
	output, err := service.Product().List(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	res = &v1.ProductRecommendRes{
		Products: make([]v1.ProductListItemRes, 0, len(output.List)),
		Type:     req.Type,
	}

	// 转换数据格式
	for _, item := range output.List {
		// 获取主图（第一张图片）
		var mainImage string
		if len(item.Images) > 0 {
			mainImage = item.Images[0]
		}

		// 获取评论数和评分数据
		reviewCount, _ := service.Review().GetProductReviewCount(ctx, item.Id)
		reviewStats, _ := service.Review().GetReviewStats(ctx, &model.GetReviewStatsInput{
			ProductId: item.Id,
		})
		averageRating := reviewStats.AverageRating

		productItem := v1.ProductListItemRes{
			Id:            item.Id,
			Name:          item.Name,
			CategoryName:  item.CategoryName,
			BusinessType:  item.BusinessType,
			Image:         mainImage,
			BasePrice:     item.Price,
			OriginalPrice: item.OriginalPrice,
			DiscountPrice: 0, // 如果有折扣价，可以从服务层计算
			StockQuantity: item.StockQuantity,
			SalesCount:    item.SoldCount,
			Rating:        averageRating, // 从评论系统获取评分
			ReviewCount:   reviewCount,   // 从评论系统获取评论数
			IsFeatured:    item.IsFeatured,
			IsNew:         isNewProduct(item), // 判断是否新品
			IsOnSale:      false,              // 当前版本不集成促销系统
			FreeShipping:  !item.RequiresShipping,
			Status:        getStatusString(item.Status),
			CreatedAt:     item.CreatedAt,
		}
		res.Products = append(res.Products, productItem)
	}

	return res, nil
}

// getStatusString 将状态码转换为状态字符串

// isNewProduct 判断是否为新品（30天内）
