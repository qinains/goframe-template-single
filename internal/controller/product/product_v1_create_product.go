package product

import (
	"context"
	"fmt"
	"strconv"
	"time"

	v1 "goframe-template-single/api/product/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CreateProduct 创建产品请求
func (c *ControllerV1) CreateProduct(ctx context.Context, req *v1.CreateProductReq) (res *v1.CreateProductRes, err error) {
	// 生成产品编码 - 使用时间戳和分类ID生成更合理的编码
	timestamp := time.Now().Unix()
	categoryId := req.CategoryId // 直接使用，不需要指针检查

	// 构建产品编码：PRD + 年份 + 时间戳后6位 + 分类ID后3位
	code := fmt.Sprintf("PRD%d%s%03d",
		time.Now().Year(),
		strconv.FormatInt(timestamp%1000000, 10),
		categoryId%1000)

	// 处理Attributes字段
	var attributes map[string]interface{}
	if req.Dimensions != "" {
		attributes = map[string]interface{}{
			"weight":     req.Weight,
			"dimensions": req.Dimensions,
			"brand":      req.Brand,
			"model":      req.Model,
			"color":      req.Color,
			"size":       req.Size,
		}
	}

	// 转换API请求到业务模型
	createInput := &model.ProductCreateInput{
		CategoryId:          req.CategoryId,
		Name:                req.Name,
		Code:                code,
		Description:         req.Description,
		BusinessType:        req.BusinessType,
		Images:              req.Images,
		Tags:                req.Tags,
		Price:               req.BasePrice,
		OriginalPrice:       req.OriginalPrice,
		StockQuantity:       req.StockQuantity,
		StockAlertThreshold: req.MinStockLevel,
		Weight:              &req.Weight,
		Attributes:          attributes,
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

		createInput.Specs = specs

		// 创建SKU
		skuCode := fmt.Sprintf("SKU%s", code[3:]) // 去掉PRD前缀
		specCombination := map[string]interface{}{}
		if req.Color != "" {
			specCombination["颜色"] = req.Color
		}
		if req.Size != "" {
			specCombination["尺寸"] = req.Size
		}

		createInput.SKUs = []model.ProductSKUCreateInput{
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

	// 调用服务层创建产品
	productOutput, err := service.Product().Create(ctx, createInput)
	if err != nil {
		return nil, err
	}

	return &v1.CreateProductRes{
		ProductId: productOutput.Id,
	}, nil
}
