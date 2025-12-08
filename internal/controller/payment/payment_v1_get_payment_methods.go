package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// GetPaymentMethods 获取支付方式请求
func (c *ControllerV1) GetPaymentMethods(ctx context.Context, req *v1.GetPaymentMethodsReq) (res *v1.GetPaymentMethodsRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
