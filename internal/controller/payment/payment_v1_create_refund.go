package payment

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"

	v1 "goframe-template-single/api/payment/v1"
	"goframe-template-single/internal/logic/errcode"
)

// CreateRefund 创建退款请求
func (c *ControllerV1) CreateRefund(ctx context.Context, req *v1.CreateRefundReq) (res *v1.CreateRefundRes, err error) {
	return nil, errcode.New(ctx, gcode.CodeNotImplemented)
}
