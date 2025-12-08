package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// CreateProductReq 创建产品请求
	CreateProductReq struct {
		g.Meta `method:"post" path:"/product" summary:"创建产品" tags:"产品系统"`

		// 基本信息
		Name         string   `json:"name" dc:"产品名称" v:"required|length:3,100"`
		Description  string   `json:"description" dc:"产品描述" v:"max:2000"`
		CategoryId   uint64   `json:"categoryId" dc:"产品分类ID" v:"required"`
		BusinessType string   `json:"businessType" dc:"业务类型" v:"required|in:physical,digital,virtual"`
		Images       []string `json:"images" dc:"产品图片列表"`
		Tags         []string `json:"tags" dc:"产品标签"`

		// 价格信息
		BasePrice     float64 `json:"basePrice" dc:"基础价格" v:"required|min:0.01"`
		OriginalPrice float64 `json:"originalPrice" dc:"原价"`
		CostPrice     float64 `json:"costPrice" dc:"成本价"`

		// 库存信息
		StockQuantity int `json:"stockQuantity" dc:"库存数量" v:"min:0"`
		MinStockLevel int `json:"minStockLevel" dc:"最小库存警戒线"`
		MaxStockLevel int `json:"maxStockLevel" dc:"最大库存"`

		// 商品属性
		Weight     float64 `json:"weight" dc:"重量(kg)"`
		Dimensions string  `json:"dimensions" dc:"尺寸(长x宽x高 cm)"`
		Brand      string  `json:"brand" dc:"品牌"`
		Model      string  `json:"model" dc:"型号"`
		Color      string  `json:"color" dc:"颜色"`
		Size       string  `json:"size" dc:"尺寸"`

		// 配送信息
		RequiresShipping bool    `json:"requiresShipping" dc:"是否需要物流配送"`
		ShippingFee      float64 `json:"shippingFee" dc:"运费"`
		FreeShipping     bool    `json:"freeShipping" dc:"是否包邮"`

		// 状态信息
		Status     string `json:"status" dc:"产品状态" v:"in:active,inactive,deleted"`
		IsFeatured bool   `json:"isFeatured" dc:"是否推荐"`
		IsNew      bool   `json:"isNew" dc:"是否新品"`
		IsOnSale   bool   `json:"isOnSale" dc:"是否促销中"`

		// SEO信息
		SeoTitle       string `json:"seoTitle" dc:"SEO标题"`
		SeoKeywords    string `json:"seoKeywords" dc:"SEO关键词"`
		SeoDescription string `json:"seoDescription" dc:"SEO描述"`

		// 其他信息
		Notes      string `json:"notes" dc:"备注"`
		SupplierId uint64 `json:"supplierId" dc:"供应商ID"`
	}

	// CreateProductRes 创建产品响应
	CreateProductRes struct {
		ProductId uint64 `json:"productId" dc:"产品ID"`
	}

	// GetProductReq 获取产品请求
	GetProductReq struct {
		g.Meta `method:"get" path:"/product/{id}" summary:"获取产品详情" tags:"产品系统"`

		Id uint64 `path:"id" json:"id" dc:"产品ID" v:"required"`
	}

	// GetProductRes 获取产品响应
	GetProductRes = ProductDetailRes

	// ProductDetailRes 产品详情响应
	ProductDetailRes struct {
		// 基本信息
		Id           uint64   `json:"id" dc:"产品ID"`
		Name         string   `json:"name" dc:"产品名称"`
		Description  string   `json:"description" dc:"产品描述"`
		CategoryId   uint64   `json:"categoryId" dc:"产品分类ID"`
		CategoryName string   `json:"categoryName" dc:"产品分类名称"`
		BusinessType string   `json:"businessType" dc:"业务类型"`
		Images       []string `json:"images" dc:"产品图片列表"`
		Tags         []string `json:"tags" dc:"产品标签"`

		// 价格信息
		BasePrice     float64 `json:"basePrice" dc:"基础价格"`
		OriginalPrice float64 `json:"originalPrice" dc:"原价"`
		CostPrice     float64 `json:"costPrice" dc:"成本价"`
		DiscountPrice float64 `json:"discountPrice" dc:"折扣价"`

		// 库存信息
		StockQuantity  int `json:"stockQuantity" dc:"库存数量"`
		MinStockLevel  int `json:"minStockLevel" dc:"最小库存警戒线"`
		MaxStockLevel  int `json:"maxStockLevel" dc:"最大库存"`
		AvailableStock int `json:"availableStock" dc:"可用库存"`

		// 商品属性
		Weight     float64 `json:"weight" dc:"重量(kg)"`
		Dimensions string  `json:"dimensions" dc:"尺寸(长x宽x高 cm)"`
		Brand      string  `json:"brand" dc:"品牌"`
		Model      string  `json:"model" dc:"型号"`
		Color      string  `json:"color" dc:"颜色"`
		Size       string  `json:"size" dc:"尺寸"`

		// 配送信息
		RequiresShipping bool    `json:"requiresShipping" dc:"是否需要物流配送"`
		ShippingFee      float64 `json:"shippingFee" dc:"运费"`
		FreeShipping     bool    `json:"freeShipping" dc:"是否包邮"`

		// 状态信息
		Status     string `json:"status" dc:"产品状态"`
		IsFeatured bool   `json:"isFeatured" dc:"是否推荐"`
		IsNew      bool   `json:"isNew" dc:"是否新品"`
		IsOnSale   bool   `json:"isOnSale" dc:"是否促销中"`

		// SKU信息
		Skus []ProductSkuRes `json:"skus" dc:"SKU列表"`

		// 时间信息
		CreatedAt time.Time `json:"createdAt" dc:"创建时间"`
		UpdatedAt time.Time `json:"updatedAt" dc:"更新时间"`
	}

	// ProductSkuRes 产品SKU响应
	ProductSkuRes struct {
		Id            uint64    `json:"id" dc:"SKU ID"`
		SkuCode       string    `json:"skuCode" dc:"SKU编码"`
		ProductId     uint64    `json:"productId" dc:"产品ID"`
		SpecSelection string    `json:"specSelection" dc:"规格选择"`
		BasePrice     float64   `json:"basePrice" dc:"基础价格"`
		OriginalPrice float64   `json:"originalPrice" dc:"原价"`
		StockQuantity int       `json:"stockQuantity" dc:"库存数量"`
		Image         string    `json:"image" dc:"SKU图片"`
		Status        string    `json:"status" dc:"SKU状态"`
		CreatedAt     time.Time `json:"createdAt" dc:"创建时间"`
	}

	// ListProductReq 获取产品列表请求
	ListProductReq struct {
		g.Meta `method:"get" path:"/products" summary:"获取产品列表" tags:"产品系统"`

		Page         int      `json:"page" dc:"页码" v:"min:1"`
		Size         int      `json:"size" dc:"每页数量" v:"min:1|max:100"`
		CategoryId   uint64   `json:"categoryId" dc:"产品分类ID"`
		BusinessType string   `json:"businessType" dc:"业务类型"`
		Status       string   `json:"status" dc:"产品状态"`
		IsFeatured   bool     `json:"isFeatured" dc:"是否推荐"`
		IsNew        bool     `json:"isNew" dc:"是否新品"`
		IsOnSale     bool     `json:"isOnSale" dc:"是否促销中"`
		Brand        string   `json:"brand" dc:"品牌"`
		Keyword      string   `json:"keyword" dc:"关键词搜索"`
		MinPrice     float64  `json:"minPrice" dc:"最低价格"`
		MaxPrice     float64  `json:"maxPrice" dc:"最高价格"`
		InStock      bool     `json:"inStock" dc:"是否有库存"`
		FreeShipping bool     `json:"freeShipping" dc:"是否包邮"`
		SortBy       string   `json:"sortBy" dc:"排序字段" v:"in:price_asc,price_desc,created_asc,created_desc,name_asc,name_desc,sales_asc,sales_desc"`
		Tags         []string `json:"tags" dc:"标签过滤"`
	}

	// ProductListItemRes 产品列表项响应
	ProductListItemRes struct {
		Id            uint64    `json:"id" dc:"产品ID"`
		Name          string    `json:"name" dc:"产品名称"`
		CategoryName  string    `json:"categoryName" dc:"产品分类名称"`
		BusinessType  string    `json:"businessType" dc:"业务类型"`
		Image         string    `json:"image" dc:"主图"`
		BasePrice     float64   `json:"basePrice" dc:"基础价格"`
		OriginalPrice float64   `json:"originalPrice" dc:"原价"`
		DiscountPrice float64   `json:"discountPrice" dc:"折扣价"`
		StockQuantity int       `json:"stockQuantity" dc:"库存数量"`
		SalesCount    int       `json:"salesCount" dc:"销量"`
		Rating        float64   `json:"rating" dc:"评分"`
		ReviewCount   int       `json:"reviewCount" dc:"评论数"`
		IsFeatured    bool      `json:"isFeatured" dc:"是否推荐"`
		IsNew         bool      `json:"isNew" dc:"是否新品"`
		IsOnSale      bool      `json:"isOnSale" dc:"是否促销中"`
		FreeShipping  bool      `json:"freeShipping" dc:"是否包邮"`
		Status        string    `json:"status" dc:"产品状态"`
		CreatedAt     time.Time `json:"createdAt" dc:"创建时间"`
	}

	// ListProductRes 产品列表响应
	ListProductRes struct {
		List  []ProductListItemRes `json:"list" dc:"产品列表"`
		Total int                  `json:"total" dc:"总数量"`
		Page  int                  `json:"page" dc:"当前页码"`
		Size  int                  `json:"size" dc:"每页数量"`
	}

	// UpdateProductReq 更新产品请求
	UpdateProductReq struct {
		g.Meta `method:"put" path:"/product/{id}" summary:"更新产品" tags:"产品系统"`

		Id               uint64   `path:"id" json:"id" dc:"产品ID" v:"required"`
		Name             string   `json:"name" dc:"产品名称" v:"required|length:3,100"`
		Description      string   `json:"description" dc:"产品描述" v:"max:2000"`
		CategoryId       uint64   `json:"categoryId" dc:"产品分类ID" v:"required"`
		BusinessType     string   `json:"businessType" dc:"业务类型" v:"required|in:physical,digital,virtual"`
		Images           []string `json:"images" dc:"产品图片列表"`
		Tags             []string `json:"tags" dc:"产品标签"`
		BasePrice        float64  `json:"basePrice" dc:"基础价格" v:"required|min:0.01"`
		OriginalPrice    float64  `json:"originalPrice" dc:"原价"`
		CostPrice        float64  `json:"costPrice" dc:"成本价"`
		StockQuantity    int      `json:"stockQuantity" dc:"库存数量" v:"min:0"`
		MinStockLevel    int      `json:"minStockLevel" dc:"最小库存警戒线"`
		MaxStockLevel    int      `json:"maxStockLevel" dc:"最大库存"`
		Weight           float64  `json:"weight" dc:"重量(kg)"`
		Dimensions       string   `json:"dimensions" dc:"尺寸(长x宽x高 cm)"`
		Brand            string   `json:"brand" dc:"品牌"`
		Model            string   `json:"model" dc:"型号"`
		Color            string   `json:"color" dc:"颜色"`
		Size             string   `json:"size" dc:"尺寸"`
		RequiresShipping bool     `json:"requiresShipping" dc:"是否需要物流配送"`
		ShippingFee      float64  `json:"shippingFee" dc:"运费"`
		FreeShipping     bool     `json:"freeShipping" dc:"是否包邮"`
		Status           string   `json:"status" dc:"产品状态" v:"in:active,inactive,deleted"`
		IsFeatured       bool     `json:"isFeatured" dc:"是否推荐"`
		IsNew            bool     `json:"isNew" dc:"是否新品"`
		IsOnSale         bool     `json:"isOnSale" dc:"是否促销中"`
		SeoTitle         string   `json:"seoTitle" dc:"SEO标题"`
		SeoKeywords      string   `json:"seoKeywords" dc:"SEO关键词"`
		SeoDescription   string   `json:"seoDescription" dc:"SEO描述"`
		Notes            string   `json:"notes" dc:"备注"`
		SupplierId       uint64   `json:"supplierId" dc:"供应商ID"`
	}

	// UpdateProductRes 更新产品响应
	UpdateProductRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// DeleteProductReq 删除产品请求
	DeleteProductReq struct {
		g.Meta `method:"delete" path:"/product/{id}" summary:"删除产品" tags:"产品系统"`

		Id uint64 `path:"id" json:"id" dc:"产品ID" v:"required"`
	}

	// DeleteProductRes 删除产品响应
	DeleteProductRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// UpdateProductStatusReq 更新产品状态请求
	UpdateProductStatusReq struct {
		g.Meta `method:"put" path:"/product/{id}/status" summary:"更新产品状态" tags:"产品系统"`

		Id     uint64 `path:"id" json:"id" dc:"产品ID" v:"required"`
		Status string `json:"status" dc:"产品状态" v:"required|in:active,inactive,deleted"`
		Reason string `json:"reason" dc:"状态变更原因"`
	}

	// UpdateProductStatusRes 更新产品状态响应
	UpdateProductStatusRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// CreateProductCategoryReq 创建产品分类请求
	CreateProductCategoryReq struct {
		g.Meta `method:"post" path:"/product/category" summary:"创建产品分类" tags:"产品系统"`

		Name           string  `json:"name" dc:"分类名称" v:"required|length:2,50"`
		Description    string  `json:"description" dc:"分类描述" v:"max:500"`
		ParentId       *uint64 `json:"parentId" dc:"父级分类ID"`
		Image          string  `json:"image" dc:"分类图片"`
		SortOrder      int     `json:"sortOrder" dc:"排序"`
		Status         string  `json:"status" dc:"分类状态" v:"in:active,inactive"`
		SeoTitle       string  `json:"seoTitle" dc:"SEO标题"`
		SeoKeywords    string  `json:"seoKeywords" dc:"SEO关键词"`
		SeoDescription string  `json:"seoDescription" dc:"SEO描述"`
	}

	// CreateProductCategoryRes 创建产品分类响应
	CreateProductCategoryRes struct {
		CategoryId uint64 `json:"categoryId" dc:"分类ID"`
	}

	// ListProductCategoryReq 获取产品分类列表请求
	ListProductCategoryReq struct {
		g.Meta `method:"get" path:"/product/categories" summary:"获取产品分类列表" tags:"产品系统"`

		ParentId *uint64 `json:"parentId" dc:"父级分类ID"`
		Status   string  `json:"status" dc:"分类状态"`
		Level    int     `json:"level" dc:"分类层级"`
	}

	// ProductCategoryRes 产品分类响应
	ProductCategoryRes struct {
		Id           uint64               `json:"id" dc:"分类ID"`
		Name         string               `json:"name" dc:"分类名称"`
		Description  string               `json:"description" dc:"分类描述"`
		ParentId     *uint64              `json:"parentId" dc:"父级分类ID"`
		Image        string               `json:"image" dc:"分类图片"`
		SortOrder    int                  `json:"sortOrder" dc:"排序"`
		Status       string               `json:"status" dc:"分类状态"`
		ProductCount int                  `json:"productCount" dc:"产品数量"`
		Children     []ProductCategoryRes `json:"children" dc:"子分类"`
		CreatedAt    time.Time            `json:"createdAt" dc:"创建时间"`
		UpdatedAt    time.Time            `json:"updatedAt" dc:"更新时间"`
	}

	// ListProductCategoryRes 产品分类列表响应
	ListProductCategoryRes struct {
		Categories []ProductCategoryRes `json:"categories" dc:"分类列表"`
	}

	// ProductSearchReq 产品搜索请求
	ProductSearchReq struct {
		g.Meta `method:"get" path:"/product/search" summary:"产品搜索" tags:"产品系统"`

		Keyword      string  `json:"keyword" dc:"搜索关键词" v:"required"`
		Page         int     `json:"page" dc:"页码" v:"min:1"`
		Size         int     `json:"size" dc:"每页数量" v:"min:1|max:50"`
		CategoryId   uint64  `json:"categoryId" dc:"产品分类ID"`
		BusinessType string  `json:"businessType" dc:"业务类型"`
		MinPrice     float64 `json:"minPrice" dc:"最低价格"`
		MaxPrice     float64 `json:"maxPrice" dc:"最高价格"`
		Brand        string  `json:"brand" dc:"品牌"`
		InStock      bool    `json:"inStock" dc:"是否有库存"`
		FreeShipping bool    `json:"freeShipping" dc:"是否包邮"`
		SortBy       string  `json:"sortBy" dc:"排序字段" v:"in:relevance,price_asc,price_desc,created_desc,sales_desc"`
	}

	// ProductSearchRes 产品搜索响应
	ProductSearchRes struct {
		List    []ProductListItemRes `json:"list" dc:"搜索结果"`
		Total   int                  `json:"total" dc:"总数量"`
		Page    int                  `json:"page" dc:"当前页码"`
		Size    int                  `json:"size" dc:"每页数量"`
		Keyword string               `json:"keyword" dc:"搜索关键词"`
	}

	// ProductRecommendReq 产品推荐请求
	ProductRecommendReq struct {
		g.Meta `method:"get" path:"/product/recommend" summary:"产品推荐" tags:"产品系统"`

		ProductId uint64 `json:"productId" dc:"当前产品ID"`
		Type      string `json:"type" dc:"推荐类型" v:"in:similar,bought_together,best_sellers,new_arrivals"`
		Limit     int    `json:"limit" dc:"推荐数量" v:"min:1|max:20"`
	}

	// ProductRecommendRes 产品推荐响应
	ProductRecommendRes struct {
		Products []ProductListItemRes `json:"products" dc:"推荐产品"`
		Type     string               `json:"type" dc:"推荐类型"`
	}

	// ProductStatisticsReq 产品统计请求
	ProductStatisticsReq struct {
		g.Meta `method:"get" path:"/product/statistics" summary:"产品统计" tags:"产品系统"`

		ProductId uint64 `json:"productId" dc:"产品ID"`
		StartDate string `json:"startDate" dc:"开始日期"`
		EndDate   string `json:"endDate" dc:"结束日期"`
	}

	// ProductStatisticsRes 产品统计响应
	ProductStatisticsRes struct {
		// 基本信息
		Id            uint64    `json:"id" dc:"产品ID"`
		Name          string    `json:"name" dc:"产品名称"`
		CategoryId    uint64    `json:"categoryId" dc:"产品分类ID"`
		CategoryName  string    `json:"categoryName" dc:"产品分类名称"`
		BusinessType  string    `json:"businessType" dc:"业务类型"`
		BasePrice     float64   `json:"basePrice" dc:"基础价格"`
		OriginalPrice float64   `json:"originalPrice" dc:"原价"`
		StockQuantity int       `json:"stockQuantity" dc:"库存数量"`
		Status        string    `json:"status" dc:"产品状态"`
		CreatedAt     time.Time `json:"createdAt" dc:"创建时间"`
		UpdatedAt     time.Time `json:"updatedAt" dc:"更新时间"`

		// 统计信息
		TotalViews     int     `json:"totalViews" dc:"总浏览量"`
		TotalSales     int     `json:"totalSales" dc:"总销量"`
		TotalRevenue   float64 `json:"totalRevenue" dc:"总收入"`
		AverageRating  float64 `json:"averageRating" dc:"平均评分"`
		ReviewCount    int     `json:"reviewCount" dc:"评论数"`
		WishlistCount  int     `json:"wishlistCount" dc:"收藏数"`
		CartAddCount   int     `json:"cartAddCount" dc:"加入购物车次数"`
		ConversionRate float64 `json:"conversionRate" dc:"转化率"`
	}
)
