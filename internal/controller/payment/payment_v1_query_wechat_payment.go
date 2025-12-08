package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// QueryWechatPayment 查询微信支付请求
func (c *ControllerV1) QueryWechatPayment(ctx context.Context, req *v1.QueryWechatPaymentReq) (res *v1.QueryWechatPaymentRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
