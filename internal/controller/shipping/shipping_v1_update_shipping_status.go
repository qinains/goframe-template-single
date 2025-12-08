package shipping

import (
	"context"

	"goframe-template-single/api/shipping/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// UpdateShippingStatus 更新物流状态请求
func (c *ControllerV1) UpdateShippingStatus(ctx context.Context, req *v1.UpdateShippingStatusReq) (res *v1.UpdateShippingStatusRes, err error) {
	// 构建服务输入参数
	input := &model.ShippingStatusUpdateInput{
		ShippingNo: req.ShippingNo,
		Status:     req.Status,
		Location:   req.Location,
		Remark:     req.Remark,
	}

	// 调用服务层更新物流状态
	err = service.Shipping().UpdateStatus(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.UpdateShippingStatusRes{
		Message: "物流状态更新成功",
	}, nil
}
