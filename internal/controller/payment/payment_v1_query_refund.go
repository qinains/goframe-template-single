package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// QueryRefund 查询退款请求
func (c *ControllerV1) QueryRefund(ctx context.Context, req *v1.QueryRefundReq) (res *v1.QueryRefundRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
