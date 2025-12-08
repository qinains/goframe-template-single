package shipping

import (
	"context"

	v1 "goframe-template-single/api/shipping/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ListShipping 物流列表查询请求
func (c *ControllerV1) ListShipping(ctx context.Context, req *v1.ListShippingReq) (res *v1.ListShippingRes, err error) {
	// 转换API请求到业务模型
	listInput := &model.ShippingListInput{
		Page:            req.Page,
		Size:            req.Size,
		OrderNo:         req.OrderNo,
		Status:          req.Status,
		ShippingCompany: req.ShippingCompany,
	}

	// 调用服务层查询物流列表
	shippingOutput, err := service.Shipping().List(ctx, listInput)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换业务模型到API响应
	items := make([]v1.ShippingListItem, 0, len(shippingOutput.List))
	for _, item := range shippingOutput.List {
		apiItem := v1.ShippingListItem{
			ShippingNo:      item.ShippingNo,
			OrderNo:         item.OrderNo,
			ShippingCompany: item.ShippingCompany,
			ReceiverName:    item.ReceiverName,
			Status:          item.Status,
			ShippingFee:     item.ShippingFee,
			CreatedAt:       item.CreatedAt,
		}
		items = append(items, apiItem)
	}

	return &v1.ListShippingRes{
		List:  items,
		Total: shippingOutput.Total,
		Page:  shippingOutput.Page,
		Size:  shippingOutput.Size,
	}, nil
}
