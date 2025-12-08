package product

import (
	"context"

	v1 "goframe-template-single/api/product/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ProductSearch 产品搜索请求
func (c *ControllerV1) ProductSearch(ctx context.Context, req *v1.ProductSearchReq) (res *v1.ProductSearchRes, err error) {
	// 设置默认分页参数
	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.Size
	if size <= 0 {
		size = 10
	}

	// 构建服务输入参数
	input := &model.ProductListInput{
		Page:       page,
		Size:       size,
		Keyword:    req.Keyword,
		CategoryId: &req.CategoryId,
	}

	// 根据API的SortBy参数设置排序字段和顺序
	switch req.SortBy {
	case "relevance":
		// 相关性排序，默认使用创建时间降序
		input.SortField = "created_at"
		input.SortOrder = "desc"
	case "price_asc":
		input.SortField = "price"
		input.SortOrder = "asc"
	case "price_desc":
		input.SortField = "price"
		input.SortOrder = "desc"
	case "created_desc":
		input.SortField = "created_at"
		input.SortOrder = "desc"
	case "sales_desc":
		input.SortField = "sold_count"
		input.SortOrder = "desc"
	default:
		input.SortField = "created_at"
		input.SortOrder = "desc"
	}

	// 设置其他过滤条件
	if req.MinPrice > 0 {
		input.MinPrice = &req.MinPrice
	}
	if req.MaxPrice > 0 {
		input.MaxPrice = &req.MaxPrice
	}

	// 调用服务层
	output, err := service.Product().List(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	res = &v1.ProductSearchRes{
		List:    make([]v1.ProductListItemRes, 0, len(output.List)),
		Total:   output.Total,
		Page:    output.Page,
		Size:    output.Size,
		Keyword: req.Keyword,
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
		res.List = append(res.List, productItem)
	}

	return res, nil
}

// getStatusString 将状态码转换为状态字符串

// isNewProduct 判断是否为新品（30天内）
