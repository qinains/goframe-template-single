package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// ProcessCallback 处理支付回调请求
func (c *ControllerV1) ProcessCallback(ctx context.Context, req *v1.ProcessCallbackReq) (res *v1.ProcessCallbackRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
