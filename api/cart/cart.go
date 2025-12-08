// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package cart

import (
	"context"

	"goframe-template-single/api/cart/v1"
)

type ICartV1 interface {
	AddCartItem(ctx context.Context, req *v1.AddCartItemReq) (res *v1.AddCartItemRes, err error)
	GetCart(ctx context.Context, req *v1.GetCartReq) (res *v1.GetCartRes, err error)
	UpdateCartItem(ctx context.Context, req *v1.UpdateCartItemReq) (res *v1.UpdateCartItemRes, err error)
	RemoveCartItem(ctx context.Context, req *v1.RemoveCartItemReq) (res *v1.RemoveCartItemRes, err error)
	BatchUpdateCart(ctx context.Context, req *v1.BatchUpdateCartReq) (res *v1.BatchUpdateCartRes, err error)
	ClearCart(ctx context.Context, req *v1.ClearCartReq) (res *v1.ClearCartRes, err error)
	CartCalculate(ctx context.Context, req *v1.CartCalculateReq) (res *v1.CartCalculateRes, err error)
	CartStatistics(ctx context.Context, req *v1.CartStatisticsReq) (res *v1.CartStatisticsRes, err error)
	MoveToFavorites(ctx context.Context, req *v1.MoveToFavoritesReq) (res *v1.MoveToFavoritesRes, err error)
	MergeCart(ctx context.Context, req *v1.MergeCartReq) (res *v1.MergeCartRes, err error)
	CartSync(ctx context.Context, req *v1.CartSyncReq) (res *v1.CartSyncRes, err error)
}
