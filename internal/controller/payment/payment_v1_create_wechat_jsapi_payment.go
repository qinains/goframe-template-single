package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// CreateWechatJSAPIPayment 创建微信JSAPI支付请求
func (c *ControllerV1) CreateWechatJSAPIPayment(ctx context.Context, req *v1.CreateWechatJSAPIPaymentReq) (res *v1.CreateWechatJSAPIPaymentRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
