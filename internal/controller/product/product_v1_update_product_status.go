package product

import (
	"context"

	"goframe-template-single/api/product/v1"
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// UpdateProductStatus 更新产品状态请求
func (c *ControllerV1) UpdateProductStatus(ctx context.Context, req *v1.UpdateProductStatusReq) (res *v1.UpdateProductStatusRes, err error) {
	// 将API状态字符串转换为内部状态常量
	var status int
	switch req.Status {
	case "active":
		status = int(consts.ProductStatusOnline)
	case "inactive":
		status = int(consts.ProductStatusOffline)
	case "deleted":
		status = int(consts.ProductStatusDisabled)
	default:
		// 如果状态无效，使用默认的草稿状态
		status = int(consts.ProductStatusDraft)
	}

	// 调用服务层更新产品状态
	err = service.Product().UpdateStatus(ctx, &model.ProductStatusUpdateInput{
		Id:     req.Id,
		Status: status,
	})
	if err != nil {
		return nil, err
	}

	return &v1.UpdateProductStatusRes{
		Success: true,
	}, nil
}
