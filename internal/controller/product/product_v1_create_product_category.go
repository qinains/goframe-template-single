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

// CreateProductCategory 创建产品分类请求
func (c *ControllerV1) CreateProductCategory(ctx context.Context, req *v1.CreateProductCategoryReq) (res *v1.CreateProductCategoryRes, err error) {
	// 生成分类编码 - 使用时间戳和父分类ID生成更合理的编码
	timestamp := time.Now().Unix()
	parentId := uint64(0)
	if req.ParentId != nil {
		parentId = *req.ParentId
	}

	// 构建分类编码：CAT + 年份 + 时间戳后4位 + 父分类ID后2位
	code := fmt.Sprintf("CAT%d%s%02d",
		time.Now().Year(),
		strconv.FormatInt(timestamp%10000, 10),
		parentId%100)

	// 转换API请求到业务模型
	createInput := &model.ProductCategoryCreateInput{
		ParentId:    parentId,
		Name:        req.Name,
		Code:        code,
		Description: req.Description,
		Icon:        req.Image,
		SortOrder:   req.SortOrder,
	}

	// 调用服务层创建产品分类
	categoryOutput, err := service.Product().CreateCategory(ctx, createInput)
	if err != nil {
		return nil, err
	}

	return &v1.CreateProductCategoryRes{
		CategoryId: categoryOutput.Id,
	}, nil
}
