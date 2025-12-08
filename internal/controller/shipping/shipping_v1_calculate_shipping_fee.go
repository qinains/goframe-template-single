package shipping

import (
	"context"

	"goframe-template-single/api/shipping/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CalculateShippingFee 计算运费请求
func (c *ControllerV1) CalculateShippingFee(ctx context.Context, req *v1.CalculateShippingFeeReq) (res *v1.CalculateShippingFeeRes, err error) {
	// 构建服务输入参数
	input := &model.ShippingFeeCalculateInput{
		FromAddress: req.FromAddress,
		ToAddress:   req.ToAddress,
		Weight:      req.Weight,
		Volume:      req.Volume,
		IsSpecial:   req.IsSpecial,
	}

	// 调用服务层计算运费
	output, err := service.Shipping().CalculateFee(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.CalculateShippingFeeRes{
		BaseFee:       output.BaseFee,
		DistanceFee:   output.DistanceFee,
		WeightFee:     output.WeightFee,
		SpecialFee:    output.SpecialFee,
		TotalFee:      output.TotalFee,
		EstimatedDays: output.EstimatedDays,
	}, nil
}
