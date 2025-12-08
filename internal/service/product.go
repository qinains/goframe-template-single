// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"
)

type (
	IProduct interface {
		// Create 创建产品
		Create(ctx context.Context, in *model.ProductCreateInput) (*model.ProductOutput, error)
		// Update 更新产品
		Update(ctx context.Context, in *model.ProductUpdateInput) (*model.ProductOutput, error)
		// Get 获取产品详情
		Get(ctx context.Context, in *model.ProductGetInput) (*model.ProductOutput, error)
		// List 获取产品列表
		List(ctx context.Context, in *model.ProductListInput) (*model.ProductListOutput, error)
		// UpdateStatus 更新产品状态
		UpdateStatus(ctx context.Context, in *model.ProductStatusUpdateInput) error
		// UpdateStock 更新产品库存
		UpdateStock(ctx context.Context, in *model.ProductStockUpdateInput) error
		// Delete 删除产品（软删除）
		Delete(ctx context.Context, id uint64) error
		// CheckStockAvailability 检查库存可用性
		CheckStockAvailability(ctx context.Context, productId uint64, quantity int, skuId *uint64) (bool, error)
		// GetStockStatus 获取库存状态
		GetStockStatus(ctx context.Context, productId uint64) (*model.ProductStockStatus, error)
		// CreateCategory 创建产品分类
		CreateCategory(ctx context.Context, in *model.ProductCategoryCreateInput) (*model.ProductCategoryOutput, error)
		// ListCategories 获取产品分类列表
		ListCategories(ctx context.Context, parentId *uint64, status string) ([]*entity.ProductCategory, error)
		// BuildCategoryTree 构建分类树结构
		BuildCategoryTree(ctx context.Context, parentId *uint64, status string) ([]*entity.ProductCategory, error)
		// GetCategoryById 根据ID获取分类
		GetCategoryById(ctx context.Context, id uint64) (*entity.ProductCategory, error)
	}
)

var (
	localProduct IProduct
)

func Product() IProduct {
	if localProduct == nil {
		panic("implement not found for interface IProduct, forgot register?")
	}
	return localProduct
}

func RegisterProduct(i IProduct) {
	localProduct = i
}
