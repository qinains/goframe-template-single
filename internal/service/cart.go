// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
)

type (
	ICart interface {
		// Add 添加商品到购物车
		Add(ctx context.Context, in *model.CartAddInput) error
		// Update 更新购物车商品数量
		Update(ctx context.Context, in *model.CartUpdateInput) (*model.CartUpdateOutput, error)
		// Remove 移除购物车商品
		Remove(ctx context.Context, in *model.CartRemoveInput) (*model.CartRemoveOutput, error)
		// Clear 清空购物车
		Clear(ctx context.Context, in *model.CartClearInput) (*model.CartClearOutput, error)
		// List 获取购物车列表
		List(ctx context.Context, in *model.CartListInput) (*model.CartListOutput, error)
		// Check 检查购物车商品有效性
		Check(ctx context.Context, in *model.CartCheckInput) (*model.CartCheckOutput, error)
		// Sync 同步购物车
		Sync(ctx context.Context, in *model.CartSyncInput) (*model.CartSyncOutput, error)
		// MoveToFavorites 移动到收藏夹
		MoveToFavorites(ctx context.Context, in *model.MoveToFavoritesInput) (*model.MoveToFavoritesOutput, error)
		// BatchUpdate 批量更新购物车
		BatchUpdate(ctx context.Context, in *model.BatchUpdateCartInput) (*model.BatchUpdateCartOutput, error)
		// Statistics 购物车统计
		Statistics(ctx context.Context, in *model.CartStatisticsInput) (*model.CartStatisticsOutput, error)
		// Calculate 购物车金额计算
		Calculate(ctx context.Context, in *model.CartCalculateInput) (*model.CartCalculateOutput, error)
		// Merge 合并购物车
		Merge(ctx context.Context, in *model.CartMergeInput) (*model.CartMergeOutput, error)
	}
)

var (
	localCart ICart
)

func Cart() ICart {
	if localCart == nil {
		panic("implement not found for interface ICart, forgot register?")
	}
	return localCart
}

func RegisterCart(i ICart) {
	localCart = i
}
