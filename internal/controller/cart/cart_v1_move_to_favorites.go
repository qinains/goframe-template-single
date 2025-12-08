package cart

import (
	"context"

	"goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// MoveToFavorites 移动到收藏请求
func (c *ControllerV1) MoveToFavorites(ctx context.Context, req *v1.MoveToFavoritesReq) (res *v1.MoveToFavoritesRes, err error) {
	// 调用服务层
	result, err := service.Cart().MoveToFavorites(ctx, &model.MoveToFavoritesInput{
		Id:     req.Id,
		UserId: req.UserId,
	})
	if err != nil {
		return nil, err
	}

	return &v1.MoveToFavoritesRes{
		Success:    result.Success,
		FavoriteId: result.FavoriteId,
		Message:    result.Message,
	}, nil
}
