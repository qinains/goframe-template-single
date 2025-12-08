package shipping

import (
	"context"
	"time"

	v1 "goframe-template-single/api/shipping/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// QueryShipping 查询物流请求
func (c *ControllerV1) QueryShipping(ctx context.Context, req *v1.QueryShippingReq) (res *v1.QueryShippingRes, err error) {
	// 构建服务输入参数
	input := &model.ShippingQueryInput{
		ShippingNo: req.ShippingNo,
	}

	// 调用服务层查询物流
	output, err := service.Shipping().Query(ctx, input)
	if err != nil {
		return nil, err
	}

	// 转换时间格式
	var shippedAt, deliveredAt *time.Time
	if output.ShippedAt != nil {
		shippedAt = output.ShippedAt
	}
	if output.DeliveredAt != nil {
		deliveredAt = output.DeliveredAt
	}

	// 转换物流轨迹
	tracks := make([]v1.ShippingTrackItem, 0, len(output.Tracks))
	for _, track := range output.Tracks {
		trackItem := v1.ShippingTrackItem{
			Time:        track.Time,
			Status:      track.Status,
			Description: track.Description,
			Location:    track.Location,
		}
		tracks = append(tracks, trackItem)
	}

	// 构建响应
	return &v1.QueryShippingRes{
		ShippingNo:      output.ShippingNo,
		OrderNo:         output.OrderNo,
		ShippingCompany: output.ShippingCompany,
		ReceiverName:    output.ReceiverName,
		ReceiverPhone:   output.ReceiverPhone,
		ReceiverAddress: output.ReceiverAddress,
		Status:          output.Status,
		EstimatedDays:   output.EstimatedDays,
		ShippingFee:     output.ShippingFee,
		ShippedAt:       shippedAt,
		DeliveredAt:     deliveredAt,
		Tracks:          tracks,
	}, nil
}
