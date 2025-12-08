package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// QueryPayment 查询支付请求
func (c *ControllerV1) QueryPayment(ctx context.Context, req *v1.QueryPaymentReq) (res *v1.QueryPaymentRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
