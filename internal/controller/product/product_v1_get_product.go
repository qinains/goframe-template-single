package product

import (
	"context"
	"fmt"

	v1 "goframe-template-single/api/product/v1"
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetProduct 获取产品请求
func (c *ControllerV1) GetProduct(ctx context.Context, req *v1.GetProductReq) (res *v1.ProductDetailRes, err error) {
	// 构建服务输入参数
	input := &model.ProductGetInput{
		Id: req.Id,
	}

	// 调用服务层
	output, err := service.Product().Get(ctx, input)
	if err != nil {
		return nil, err
	}

	// 转换SKU信息
	skus := make([]v1.ProductSkuRes, 0, len(output.SKUs))
	for _, sku := range output.SKUs {
		// 将规格map转换为可读字符串
		var specSelection string
		if len(sku.SpecCombination) > 0 {
			result := ""
			for key, value := range sku.SpecCombination {
				if result != "" {
					result += ", "
				}
				result += fmt.Sprintf("%s: %v", key, value)
			}
			specSelection = result
		}

		// 转换状态码
		status := "inactive"
		if consts.SkuStatus(sku.Status) == consts.SkuStatusActive {
			status = "active"
		}

		skuRes := v1.ProductSkuRes{
			Id:            sku.Id,
			SkuCode:       sku.SkuCode,
			ProductId:     sku.ProductId,
			SpecSelection: specSelection,
			BasePrice:     sku.Price,
			OriginalPrice: sku.OriginalPrice,
			StockQuantity: sku.StockQuantity,
			Image:         sku.ImageUrl,
			Status:        status,
			CreatedAt:     sku.CreatedAt,
		}
		skus = append(skus, skuRes)
	}

	// 构建响应
	res = &v1.ProductDetailRes{
		// 基本信息
		Id:           output.Id,
		Name:         output.Name,
		Description:  output.Description,
		CategoryId:   output.CategoryId,
		CategoryName: output.CategoryName,
		BusinessType: output.BusinessType,
		Images:       output.Images,
		Tags:         output.Tags,

		// 价格信息
		BasePrice:     output.Price,
		OriginalPrice: output.OriginalPrice,
		CostPrice:     0, // 当前版本不提供成本价信息
		DiscountPrice: 0, // 当前版本暂不集成促销系统

		// 库存信息
		StockQuantity:  output.StockQuantity,
		MinStockLevel:  output.StockAlertThreshold,
		MaxStockLevel:  0,                    // 当前版本不设置最大库存限制
		AvailableStock: output.StockQuantity, // 可用库存等于总库存

		// 商品属性
		Weight: func() float64 {
			if output.Weight != nil {
				return *output.Weight
			}
			return 0
		}(),
		Dimensions: "", // 当前版本不解析尺寸信息
		Brand:      "", // 当前版本不解析品牌信息
		Model:      "", // 当前版本不解析型号信息
		Color:      "", // 当前版本不解析颜色信息
		Size:       "", // 当前版本不解析尺码信息

		// 配送信息
		RequiresShipping: output.RequiresShipping,
		ShippingFee:      0, // 当前版本不提供运费计算
		FreeShipping:     !output.RequiresShipping,

		// 状态信息
		Status:     getStatusString(output.Status),
		IsFeatured: output.IsFeatured,
		IsNew:      isNewProduct(output), // 根据创建时间判断是否为新品(30天内)
		IsOnSale:   false,                // 当前版本不集成促销系统

		// SKU信息
		Skus: skus,

		// 时间信息
		CreatedAt: output.CreatedAt,
		UpdatedAt: output.UpdatedAt,
	}

	return res, nil
}
