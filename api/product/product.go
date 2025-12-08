// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package product

import (
	"context"

	"goframe-template-single/api/product/v1"
)

type IProductV1 interface {
	CreateProduct(ctx context.Context, req *v1.CreateProductReq) (res *v1.CreateProductRes, err error)
	GetProduct(ctx context.Context, req *v1.GetProductReq) (res *v1.GetProductRes, err error)
	ListProduct(ctx context.Context, req *v1.ListProductReq) (res *v1.ListProductRes, err error)
	UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (res *v1.UpdateProductRes, err error)
	DeleteProduct(ctx context.Context, req *v1.DeleteProductReq) (res *v1.DeleteProductRes, err error)
	UpdateProductStatus(ctx context.Context, req *v1.UpdateProductStatusReq) (res *v1.UpdateProductStatusRes, err error)
	CreateProductCategory(ctx context.Context, req *v1.CreateProductCategoryReq) (res *v1.CreateProductCategoryRes, err error)
	ListProductCategory(ctx context.Context, req *v1.ListProductCategoryReq) (res *v1.ListProductCategoryRes, err error)
	ProductSearch(ctx context.Context, req *v1.ProductSearchReq) (res *v1.ProductSearchRes, err error)
	ProductRecommend(ctx context.Context, req *v1.ProductRecommendReq) (res *v1.ProductRecommendRes, err error)
	ProductStatistics(ctx context.Context, req *v1.ProductStatisticsReq) (res *v1.ProductStatisticsRes, err error)
}
