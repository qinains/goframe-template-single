package product

import (
	"context"
	"fmt"

	"goframe-template-single/api/product/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// UpdateProduct 更新产品请求
func (c *ControllerV1) UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (res *v1.UpdateProductRes, err error) {
	// 转换API请求到业务模型
	updateInput := &model.ProductUpdateInput{
		Id:                  req.Id,
		CategoryId:          req.CategoryId,
		Name:                req.Name,
		Description:         req.Description,
		BusinessType:        req.BusinessType,
		Images:              req.Images,
		Tags:                req.Tags,
		Price:               req.BasePrice,
		OriginalPrice:       req.OriginalPrice,
		StockQuantity:       req.StockQuantity,
		StockAlertThreshold: req.MinStockLevel,
		Weight:              &req.Weight,
		Dimensions:          map[string]interface{}{"dimensions": req.Dimensions},
		RequiresShipping:    req.RequiresShipping,
		IsFeatured:          req.IsFeatured,
		IsDigital:           !req.RequiresShipping,
		TaxInclusive:        req.FreeShipping,
	}

	// 添加规格和SKU（如果有）
	if req.Color != "" || req.Size != "" {
		// 创建规格
		specs := []model.ProductSpecCreateInput{}

		if req.Color != "" {
			specs = append(specs, model.ProductSpecCreateInput{
				Name:     "颜色",
				Type:     "text",
				Required: true,
				Values: []model.ProductSpecValueCreateInput{
					{Value: req.Color, DisplayValue: req.Color},
				},
			})
		}

		if req.Size != "" {
			specs = append(specs, model.ProductSpecCreateInput{
				Name:     "尺寸",
				Type:     "text",
				Required: true,
				Values: []model.ProductSpecValueCreateInput{
					{Value: req.Size, DisplayValue: req.Size},
				},
			})
		}

		updateInput.Specs = specs

		// 创建SKU
		skuCode := fmt.Sprintf("SKU%d", req.Id)
		specCombination := map[string]interface{}{}
		if req.Color != "" {
			specCombination["颜色"] = req.Color
		}
		if req.Size != "" {
			specCombination["尺寸"] = req.Size
		}

		updateInput.SKUs = []model.ProductSKUCreateInput{
			{
				SkuCode:         skuCode,
				Name:            fmt.Sprintf("%s (%s %s)", req.Name, req.Color, req.Size),
				Price:           req.BasePrice,
				OriginalPrice:   req.OriginalPrice,
				StockQuantity:   req.StockQuantity,
				SpecCombination: specCombination,
			},
		}
	}

	// 调用服务层更新产品
	_, err = service.Product().Update(ctx, updateInput)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateProductRes{
		Success: true,
	}, nil
}
