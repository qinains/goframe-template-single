package shipping

import (
	"context"

	v1 "goframe-template-single/api/shipping/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AddShippingTrack 添加物流轨迹请求
func (c *ControllerV1) AddShippingTrack(ctx context.Context, req *v1.AddShippingTrackReq) (res *v1.AddShippingTrackRes, err error) {
	// 转换API请求到业务模型
	trackInput := &model.ShippingTrackAddInput{
		ShippingNo:  req.ShippingNo,
		Status:      req.Status,
		Description: req.Description,
		Location:    req.Location,
	}

	// 调用服务层添加物流轨迹
	err = service.Shipping().AddTrack(ctx, trackInput)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.AddShippingTrackRes{
		Message: "物流轨迹添加成功",
	}, nil
}
