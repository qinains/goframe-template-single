package cart

import (
	"context"

	"goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// BatchUpdateCart 批量更新购物车请求
func (c *ControllerV1) BatchUpdateCart(ctx context.Context, req *v1.BatchUpdateCartReq) (res *v1.BatchUpdateCartRes, err error) {
	// 转换API请求到内部model
	items := make([]model.BatchUpdateCartItemInput, len(req.Items))
	for i, item := range req.Items {
		items[i] = model.BatchUpdateCartItemInput{
			Id:       item.Id,
			Quantity: item.Quantity,
			Selected: item.Selected,
		}
	}

	// 调用服务层
	result, err := service.Cart().BatchUpdate(ctx, &model.BatchUpdateCartInput{
		UserId: req.UserId,
		Items:  items,
	})
	if err != nil {
		return nil, err
	}

	// 转换内部model到API响应
	updatedItems := make([]v1.BatchUpdateResultRes, len(result.UpdatedItems))
	for i, item := range result.UpdatedItems {
		updatedItems[i] = v1.BatchUpdateResultRes{
			Id:      item.Id,
			Success: item.Success,
			Message: item.Message,
		}
	}

	failedItems := make([]v1.BatchUpdateResultRes, len(result.FailedItems))
	for i, item := range result.FailedItems {
		failedItems[i] = v1.BatchUpdateResultRes{
			Id:      item.Id,
			Success: item.Success,
			Message: item.Message,
		}
	}

	return &v1.BatchUpdateCartRes{
		Success:      result.Success,
		UpdatedItems: updatedItems,
		FailedItems:  failedItems,
		Message:      result.Message,
	}, nil
}
