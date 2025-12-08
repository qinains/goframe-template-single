package model

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// =====================================================
// 产品相关输入输出模型
// =====================================================

// ProductCreateInput 创建产品输入
type ProductCreateInput struct {
	g.Meta `doc:"创建产品"`

	// 基本信息
	CategoryId       uint64   `json:"categoryId" dc:"分类ID" v:"required"`
	Name             string   `json:"name" dc:"产品名称" v:"required|length:1,200"`
	Code             string   `json:"code" dc:"产品编码" v:"required|length:1,100"`
	Description      string   `json:"description" dc:"产品描述"`
	ShortDescription string   `json:"shortDescription" dc:"产品简述"`
	Images           []string `json:"images" dc:"产品图片列表"`
	VideoUrl         string   `json:"videoUrl" dc:"产品视频URL"`
	BusinessType     string   `json:"businessType" dc:"业务类型" v:"required|in:physical,virtual,subscription,gaming"`
	ProductType      string   `json:"productType" dc:"产品类型" v:"in:standard,custom,bundle"`

	// 价格信息
	PriceType     string   `json:"priceType" dc:"价格类型" v:"in:fixed,range,custom"`
	Price         float64  `json:"price" dc:"标准价格" v:"min:0"`
	OriginalPrice float64  `json:"originalPrice" dc:"原价" v:"min:0"`
	MinPrice      *float64 `json:"minPrice" dc:"最低价格"`
	MaxPrice      *float64 `json:"maxPrice" dc:"最高价格"`
	Currency      string   `json:"currency" dc:"货币单位"`

	// 库存信息
	StockType           string `json:"stockType" dc:"库存类型" v:"in:limited,unlimited"`
	StockQuantity       int    `json:"stockQuantity" dc:"库存数量" v:"min:0"`
	StockAlertThreshold int    `json:"stockAlertThreshold" dc:"库存预警阈值" v:"min:0"`

	// 订阅相关
	SubscriptionPeriod   *string `json:"subscriptionPeriod" dc:"订阅周期"`
	SubscriptionDuration *int    `json:"subscriptionDuration" dc:"订阅周期数量"`
	TrialPeriodDays      *int    `json:"trialPeriodDays" dc:"试用天数"`
	AutoRenew            *bool   `json:"autoRenew" dc:"是否自动续订"`

	// 虚拟商品相关
	VirtualType *string `json:"virtualType" dc:"虚拟商品类型"`
	DownloadUrl *string `json:"downloadUrl" dc:"下载链接"`
	AccessUrl   *string `json:"accessUrl" dc:"访问链接"`

	// 游戏道具相关
	GameItemType   *string                `json:"gameItemType" dc:"游戏道具类型"`
	GameItemRarity *string                `json:"gameItemRarity" dc:"稀有度"`
	GameEffect     map[string]interface{} `json:"gameEffect" dc:"游戏效果"`

	// 其他属性
	Weight     *float64               `json:"weight" dc:"重量(kg)"`
	Dimensions map[string]interface{} `json:"dimensions" dc:"尺寸"`
	Tags       []string               `json:"tags" dc:"标签"`
	Attributes map[string]interface{} `json:"attributes" dc:"自定义属性"`

	// 设置
	IsFeatured       bool `json:"isFeatured" dc:"是否推荐"`
	IsDigital        bool `json:"isDigital" dc:"是否数字商品"`
	RequiresShipping bool `json:"requiresShipping" dc:"是否需要物流"`
	TaxInclusive     bool `json:"taxInclusive" dc:"价格是否含税"`

	// 规格信息
	Specs []ProductSpecCreateInput `json:"specs" dc:"产品规格"`
	SKUs  []ProductSKUCreateInput  `json:"skUs" dc:"产品SKU"`
}

// ProductUpdateInput 更新产品输入
type ProductUpdateInput struct {
	g.Meta `doc:"更新产品"`

	Id               uint64   `json:"id" dc:"产品ID" v:"required"`
	CategoryId       uint64   `json:"categoryId" dc:"分类ID" v:"required"`
	Name             string   `json:"name" dc:"产品名称" v:"required|length:1,200"`
	Description      string   `json:"description" dc:"产品描述"`
	ShortDescription string   `json:"shortDescription" dc:"产品简述"`
	Images           []string `json:"images" dc:"产品图片列表"`
	VideoUrl         string   `json:"videoUrl" dc:"产品视频URL"`
	BusinessType     string   `json:"businessType" dc:"业务类型" v:"required|in:physical,virtual,subscription,gaming"`
	ProductType      string   `json:"productType" dc:"产品类型" v:"in:standard,custom,bundle"`

	// 价格信息
	PriceType     string   `json:"priceType" dc:"价格类型" v:"in:fixed,range,custom"`
	Price         float64  `json:"price" dc:"标准价格" v:"min:0"`
	OriginalPrice float64  `json:"originalPrice" dc:"原价" v:"min:0"`
	MinPrice      *float64 `json:"minPrice" dc:"最低价格"`
	MaxPrice      *float64 `json:"maxPrice" dc:"最高价格"`
	Currency      string   `json:"currency" dc:"货币单位"`

	// 库存信息
	StockType           string `json:"stockType" dc:"库存类型" v:"in:limited,unlimited"`
	StockQuantity       int    `json:"stockQuantity" dc:"库存数量" v:"min:0"`
	StockAlertThreshold int    `json:"stockAlertThreshold" dc:"库存预警阈值" v:"min:0"`

	// 订阅相关
	SubscriptionPeriod   *string `json:"subscriptionPeriod" dc:"订阅周期"`
	SubscriptionDuration *int    `json:"subscriptionDuration" dc:"订阅周期数量"`
	TrialPeriodDays      *int    `json:"trialPeriodDays" dc:"试用天数"`
	AutoRenew            *bool   `json:"autoRenew" dc:"是否自动续订"`

	// 虚拟商品相关
	VirtualType *string `json:"virtualType" dc:"虚拟商品类型"`
	DownloadUrl *string `json:"downloadUrl" dc:"下载链接"`
	AccessUrl   *string `json:"accessUrl" dc:"访问链接"`

	// 游戏道具相关
	GameItemType   *string                `json:"gameItemType" dc:"游戏道具类型"`
	GameItemRarity *string                `json:"gameItemRarity" dc:"稀有度"`
	GameEffect     map[string]interface{} `json:"gameEffect" dc:"游戏效果"`

	// 其他属性
	Weight     *float64               `json:"weight" dc:"重量(kg)"`
	Dimensions map[string]interface{} `json:"dimensions" dc:"尺寸"`
	Tags       []string               `json:"tags" dc:"标签"`
	Attributes map[string]interface{} `json:"attributes" dc:"自定义属性"`

	// 规格和SKU
	Specs []ProductSpecCreateInput `json:"specs" dc:"产品规格"`
	SKUs  []ProductSKUCreateInput  `json:"skUs" dc:"产品SKU"`

	// 设置
	IsFeatured       bool `json:"isFeatured" dc:"是否推荐"`
	IsDigital        bool `json:"isDigital" dc:"是否数字商品"`
	RequiresShipping bool `json:"requiresShipping" dc:"是否需要物流"`
	TaxInclusive     bool `json:"taxInclusive" dc:"价格是否含税"`
}

// ProductGetInput 获取产品输入
type ProductGetInput struct {
	g.Meta `doc:"获取产品"`
	Id     uint64 `json:"id" dc:"产品ID" v:"required"`
	Code   string `json:"code" dc:"产品编码"`
}

// ProductListInput 产品列表输入
type ProductListInput struct {
	g.Meta `doc:"产品列表"`

	// 分页
	Page int `json:"page" dc:"页码" v:"min:1"`
	Size int `json:"size" dc:"每页数量" v:"min:1|max:100"`

	// 筛选
	CategoryId   *uint64 `json:"categoryId" dc:"分类ID"`
	BusinessType *string `json:"businessType" dc:"业务类型"`
	ProductType  *string `json:"productType" dc:"产品类型"`
	Status       *int    `json:"status" dc:"状态"`
	IsFeatured   *bool   `json:"isFeatured" dc:"是否推荐"`
	IsDigital    *bool   `json:"isDigital" dc:"是否数字商品"`

	// 价格范围
	MinPrice *float64 `json:"minPrice" dc:"最低价格"`
	MaxPrice *float64 `json:"maxPrice" dc:"最高价格"`

	// 搜索
	Keyword string `json:"keyword" dc:"搜索关键词"`

	// 排序
	SortField string `json:"sortField" dc:"排序字段"`
	SortOrder string `json:"sortOrder" dc:"排序方向" v:"in:asc,desc"`
}

// ProductListOutput 产品列表输出
type ProductListOutput struct {
	List  []ProductOutput `json:"list" dc:"产品列表"`
	Total int             `json:"total" dc:"总数"`
	Page  int             `json:"page" dc:"页码"`
	Size  int             `json:"size" dc:"每页数量"`
}

// ProductOutput 产品输出
type ProductOutput struct {
	Id               uint64   `json:"id" dc:"产品ID"`
	CategoryId       uint64   `json:"categoryId" dc:"分类ID"`
	CategoryName     string   `json:"categoryName" dc:"分类名称"`
	Name             string   `json:"name" dc:"产品名称"`
	Code             string   `json:"code" dc:"产品编码"`
	Description      string   `json:"description" dc:"产品描述"`
	ShortDescription string   `json:"shortDescription" dc:"产品简述"`
	Images           []string `json:"images" dc:"产品图片列表"`
	VideoUrl         string   `json:"videoUrl" dc:"产品视频URL"`
	BusinessType     string   `json:"businessType" dc:"业务类型"`
	ProductType      string   `json:"productType" dc:"产品类型"`

	// 价格信息
	PriceType     string   `json:"priceType" dc:"价格类型"`
	Price         float64  `json:"price" dc:"标准价格"`
	OriginalPrice float64  `json:"originalPrice" dc:"原价"`
	MinPrice      *float64 `json:"minPrice" dc:"最低价格"`
	MaxPrice      *float64 `json:"maxPrice" dc:"最高价格"`
	Currency      string   `json:"currency" dc:"货币单位"`

	// 库存信息
	StockType           string `json:"stockType" dc:"库存类型"`
	StockQuantity       int    `json:"stockQuantity" dc:"库存数量"`
	StockAlertThreshold int    `json:"stockAlertThreshold" dc:"库存预警阈值"`
	SoldCount           int    `json:"soldCount" dc:"已售数量"`

	// 订阅相关
	SubscriptionPeriod   *string `json:"subscriptionPeriod" dc:"订阅周期"`
	SubscriptionDuration *int    `json:"subscriptionDuration" dc:"订阅周期数量"`
	TrialPeriodDays      *int    `json:"trialPeriodDays" dc:"试用天数"`
	AutoRenew            *bool   `json:"autoRenew" dc:"是否自动续订"`

	// 虚拟商品相关
	VirtualType *string `json:"virtualType" dc:"虚拟商品类型"`
	DownloadUrl *string `json:"downloadUrl" dc:"下载链接"`
	AccessUrl   *string `json:"accessUrl" dc:"访问链接"`

	// 游戏道具相关
	GameItemType   *string                `json:"gameItemType" dc:"游戏道具类型"`
	GameItemRarity *string                `json:"gameItemRarity" dc:"稀有度"`
	GameEffect     map[string]interface{} `json:"gameEffect" dc:"游戏效果"`

	// 其他属性
	Weight     *float64               `json:"weight" dc:"重量(kg)"`
	Dimensions map[string]interface{} `json:"dimensions" dc:"尺寸"`
	Tags       []string               `json:"tags" dc:"标签"`
	Attributes map[string]interface{} `json:"attributes" dc:"自定义属性"`

	// 设置
	IsFeatured       bool `json:"isFeatured" dc:"是否推荐"`
	IsDigital        bool `json:"isDigital" dc:"是否数字商品"`
	RequiresShipping bool `json:"requiresShipping" dc:"是否需要物流"`
	TaxInclusive     bool `json:"taxInclusive" dc:"价格是否含税"`
	Status           int  `json:"status" dc:"状态"`

	// 时间
	CreatedAt time.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt time.Time `json:"updatedAt" dc:"更新时间"`

	// 关联数据
	Specs []ProductSpecOutput `json:"specs" dc:"产品规格"`
	SKUs  []ProductSKUOutput  `json:"skUs" dc:"产品SKU"`
}

// ProductStatusUpdateInput 产品状态更新输入
type ProductStatusUpdateInput struct {
	g.Meta `doc:"更新产品状态"`
	Id     uint64 `json:"id" dc:"产品ID" v:"required"`
	Status int    `json:"status" dc:"状态" v:"required|in:10,20,30,99"`
}

// ProductStockUpdateInput 产品库存更新输入
type ProductStockUpdateInput struct {
	g.Meta        `doc:"更新产品库存"`
	Id            uint64 `json:"id" dc:"产品ID" v:"required"`
	StockQuantity int    `json:"stockQuantity" dc:"库存数量" v:"min:0"`
}

// =====================================================
// 产品分类相关输入输出模型
// =====================================================

// ProductCategoryCreateInput 创建产品分类输入
type ProductCategoryCreateInput struct {
	g.Meta      `doc:"创建产品分类"`
	ParentId    uint64 `json:"parentId" dc:"父分类ID"`
	Name        string `json:"name" dc:"分类名称" v:"required|length:1,100"`
	Code        string `json:"code" dc:"分类编码" v:"required|length:1,50"`
	Description string `json:"description" dc:"分类描述"`
	Icon        string `json:"icon" dc:"分类图标"`
	SortOrder   int    `json:"sortOrder" dc:"排序"`
}

// ProductCategoryUpdateInput 更新产品分类输入
type ProductCategoryUpdateInput struct {
	g.Meta      `doc:"更新产品分类"`
	Id          uint64 `json:"id" dc:"分类ID" v:"required"`
	ParentId    uint64 `json:"parentId" dc:"父分类ID"`
	Name        string `json:"name" dc:"分类名称" v:"required|length:1,100"`
	Description string `json:"description" dc:"分类描述"`
	Icon        string `json:"icon" dc:"分类图标"`
	SortOrder   int    `json:"sortOrder" dc:"排序"`
}

// ProductCategoryGetInput 获取产品分类输入
type ProductCategoryGetInput struct {
	g.Meta `doc:"获取产品分类"`
	Id     uint64 `json:"id" dc:"分类ID" v:"required"`
	Code   string `json:"code" dc:"分类编码"`
}

// ProductCategoryListInput 产品分类列表输入
type ProductCategoryListInput struct {
	g.Meta    `doc:"产品分类列表"`
	ParentId  *uint64 `json:"parentId" dc:"父分类ID"`
	Status    *int    `json:"status" dc:"状态"`
	Keyword   string  `json:"keyword" dc:"搜索关键词"`
	SortField string  `json:"sortField" dc:"排序字段"`
	SortOrder string  `json:"sortOrder" dc:"排序方向" v:"in:asc,desc"`
}

// ProductCategoryListOutput 产品分类列表输出
type ProductCategoryListOutput struct {
	List  []ProductCategoryOutput `json:"list" dc:"分类列表"`
	Total int                     `json:"total" dc:"总数"`
}

// ProductCategoryOutput 产品分类输出
type ProductCategoryOutput struct {
	Id          uint64    `json:"id" dc:"分类ID"`
	ParentId    uint64    `json:"parentId" dc:"父分类ID"`
	Name        string    `json:"name" dc:"分类名称"`
	Code        string    `json:"code" dc:"分类编码"`
	Description string    `json:"description" dc:"分类描述"`
	Icon        string    `json:"icon" dc:"分类图标"`
	SortOrder   int       `json:"sortOrder" dc:"排序"`
	Status      int       `json:"status" dc:"状态"`
	CreatedAt   time.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt   time.Time `json:"updatedAt" dc:"更新时间"`

	// 子分类
	Children []ProductCategoryOutput `json:"children" dc:"子分类"`
}

// =====================================================
// 产品规格相关输入输出模型
// =====================================================

// ProductSpecCreateInput 创建产品规格输入
type ProductSpecCreateInput struct {
	g.Meta    `doc:"创建产品规格"`
	Name      string `json:"name" dc:"规格名称" v:"required|length:1,100"`
	Type      string `json:"type" dc:"规格类型" v:"required|in:option,text,number,image"`
	Required  bool   `json:"required" dc:"是否必选"`
	SortOrder int    `json:"sortOrder" dc:"排序"`

	// 规格值
	Values []ProductSpecValueCreateInput `json:"values" dc:"规格值"`
}

// ProductSpecUpdateInput 更新产品规格输入
type ProductSpecUpdateInput struct {
	g.Meta    `doc:"更新产品规格"`
	Id        uint64 `json:"id" dc:"规格ID" v:"required"`
	Name      string `json:"name" dc:"规格名称" v:"required|length:1,100"`
	Type      string `json:"type" dc:"规格类型" v:"required|in:option,text,number,image"`
	Required  bool   `json:"required" dc:"是否必选"`
	SortOrder int    `json:"sortOrder" dc:"排序"`
}

// ProductSpecOutput 产品规格输出
type ProductSpecOutput struct {
	Id        uint64                   `json:"id" dc:"规格ID"`
	ProductId uint64                   `json:"productId" dc:"产品ID"`
	Name      string                   `json:"name" dc:"规格名称"`
	Type      string                   `json:"type" dc:"规格类型"`
	Required  bool                     `json:"required" dc:"是否必选"`
	SortOrder int                      `json:"sortOrder" dc:"排序"`
	Status    int                      `json:"status" dc:"状态"`
	CreatedAt time.Time                `json:"createdAt" dc:"创建时间"`
	UpdatedAt time.Time                `json:"updatedAt" dc:"更新时间"`
	Values    []ProductSpecValueOutput `json:"values" dc:"规格值"`
}

// ProductSpecValueCreateInput 创建产品规格值输入
type ProductSpecValueCreateInput struct {
	g.Meta          `doc:"创建产品规格值"`
	Value           string  `json:"value" dc:"规格值" v:"required|length:1,200"`
	DisplayValue    string  `json:"displayValue" dc:"显示值"`
	ImageUrl        string  `json:"imageUrl" dc:"图片URL"`
	PriceAdjustment float64 `json:"priceAdjustment" dc:"价格调整"`
	StockAdjustment int     `json:"stockAdjustment" dc:"库存调整"`
	SortOrder       int     `json:"sortOrder" dc:"排序"`
}

// ProductSpecValueUpdateInput 更新产品规格值输入
type ProductSpecValueUpdateInput struct {
	g.Meta          `doc:"更新产品规格值"`
	Id              uint64  `json:"id" dc:"规格值ID" v:"required"`
	Value           string  `json:"value" dc:"规格值" v:"required|length:1,200"`
	DisplayValue    string  `json:"displayValue" dc:"显示值"`
	ImageUrl        string  `json:"imageUrl" dc:"图片URL"`
	PriceAdjustment float64 `json:"priceAdjustment" dc:"价格调整"`
	StockAdjustment int     `json:"stockAdjustment" dc:"库存调整"`
	SortOrder       int     `json:"sortOrder" dc:"排序"`
}

// ProductSpecValueOutput 产品规格值输出
type ProductSpecValueOutput struct {
	Id              uint64    `json:"id" dc:"规格值ID"`
	SpecId          uint64    `json:"specId" dc:"规格ID"`
	Value           string    `json:"value" dc:"规格值"`
	DisplayValue    string    `json:"displayValue" dc:"显示值"`
	ImageUrl        string    `json:"imageUrl" dc:"图片URL"`
	PriceAdjustment float64   `json:"priceAdjustment" dc:"价格调整"`
	StockAdjustment int       `json:"stockAdjustment" dc:"库存调整"`
	SortOrder       int       `json:"sortOrder" dc:"排序"`
	Status          int       `json:"status" dc:"状态"`
	CreatedAt       time.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt       time.Time `json:"updatedAt" dc:"更新时间"`
}

// =====================================================
// 产品SKU相关输入输出模型
// =====================================================

// ProductSKUCreateInput 创建产品SKU输入
type ProductSKUCreateInput struct {
	g.Meta          `doc:"创建产品SKU"`
	SkuCode         string                 `json:"skuCode" dc:"SKU编码" v:"required|length:1,100"`
	SpecCombination map[string]interface{} `json:"specCombination" dc:"规格组合"`
	Name            string                 `json:"name" dc:"SKU名称"`
	Price           float64                `json:"price" dc:"SKU价格" v:"required|min:0"`
	OriginalPrice   float64                `json:"originalPrice" dc:"SKU原价" v:"min:0"`
	StockQuantity   int                    `json:"stockQuantity" dc:"SKU库存" v:"min:0"`
	ImageUrl        string                 `json:"imageUrl" dc:"SKU主图"`
	Weight          *float64               `json:"weight" dc:"重量(kg)"`
}

// ProductSKUUpdateInput 更新产品SKU输入
type ProductSKUUpdateInput struct {
	g.Meta          `doc:"更新产品SKU"`
	Id              uint64                 `json:"id" dc:"SKU ID" v:"required"`
	SkuCode         string                 `json:"skuCode" dc:"SKU编码" v:"required|length:1,100"`
	SpecCombination map[string]interface{} `json:"specCombination" dc:"规格组合"`
	Name            string                 `json:"name" dc:"SKU名称"`
	Price           float64                `json:"price" dc:"SKU价格" v:"required|min:0"`
	OriginalPrice   float64                `json:"originalPrice" dc:"SKU原价" v:"min:0"`
	StockQuantity   int                    `json:"stockQuantity" dc:"SKU库存" v:"min:0"`
	ImageUrl        string                 `json:"imageUrl" dc:"SKU主图"`
	Weight          *float64               `json:"weight" dc:"重量(kg)"`
}

// ProductSKUOutput 产品SKU输出
type ProductSKUOutput struct {
	Id              uint64                 `json:"id" dc:"SKU ID"`
	ProductId       uint64                 `json:"productId" dc:"产品ID"`
	SkuCode         string                 `json:"skuCode" dc:"SKU编码"`
	SpecCombination map[string]interface{} `json:"specCombination" dc:"规格组合"`
	Name            string                 `json:"name" dc:"SKU名称"`
	Price           float64                `json:"price" dc:"SKU价格"`
	OriginalPrice   float64                `json:"originalPrice" dc:"SKU原价"`
	StockQuantity   int                    `json:"stockQuantity" dc:"SKU库存"`
	ImageUrl        string                 `json:"imageUrl" dc:"SKU主图"`
	Weight          *float64               `json:"weight" dc:"重量(kg)"`
	Status          int                    `json:"status" dc:"状态"`
	CreatedAt       time.Time              `json:"createdAt" dc:"创建时间"`
	UpdatedAt       time.Time              `json:"updatedAt" dc:"更新时间"`
}

// =====================================================
// 库存状态相关模型
// =====================================================

// ProductStockStatus 产品库存状态
type ProductStockStatus struct {
	ProductId      uint64           `json:"productId" dc:"产品ID"`
	ProductName    string           `json:"productName" dc:"产品名称"`
	StockType      string           `json:"stockType" dc:"库存类型"`
	TotalStock     int              `json:"totalStock" dc:"总库存"`
	ProductStock   int              `json:"productStock" dc:"产品库存"`
	SkuStock       []SKUStockStatus `json:"skuStock" dc:"SKU库存"`
	AlertThreshold int              `json:"alertThreshold" dc:"预警阈值"`
	Status         string           `json:"status" dc:"库存状态"`
	LastUpdatedAt1 *time.Time       `json:"lastUpdatedAt" dc:"最后更新时间"`
}

// SKUStockStatus SKU库存状态
type SKUStockStatus struct {
	SkuId         uint64 `json:"skuId" dc:"SKU ID"`
	SkuCode       string `json:"skuCode" dc:"SKU编码"`
	StockQuantity int    `json:"stockQuantity" dc:"库存数量"`
	Status        string `json:"status" dc:"库存状态"`
}
