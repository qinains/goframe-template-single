package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// WechatPaymentConfig 获取微信支付配置请求
func (c *ControllerV1) WechatPaymentConfig(ctx context.Context, req *v1.WechatPaymentConfigReq) (res *v1.WechatPaymentConfigRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
