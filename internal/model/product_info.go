package model

// ProductInfo 产品信息
type ProductInfo struct {
	Id            uint64  `json:"id" dc:"产品ID"`
	Name          string  `json:"name" dc:"产品名称"`
	Description   string  `json:"description" dc:"产品描述"`
	Price         float64 `json:"price" dc:"产品价格"`
	OriginalPrice float64 `json:"originalPrice" dc:"原价"`
	StockQuantity int     `json:"stockQuantity" dc:"库存数量"`
	Images        string  `json:"images" dc:"产品图片，JSON数组"`
}

// SkuInfo SKU信息
type SkuInfo struct {
	Id            uint64  `json:"id" dc:"SKU ID"`
	Name          string  `json:"name" dc:"SKU名称"`
	Price         float64 `json:"price" dc:"SKU价格"`
	StockQuantity int     `json:"stockQuantity" dc:"库存数量"`
}
