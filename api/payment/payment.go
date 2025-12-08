// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package payment

import (
	"context"

	"goframe-template-single/api/payment/v1"
)

type IPaymentV1 interface {
	CreatePayment(ctx context.Context, req *v1.CreatePaymentReq) (res *v1.CreatePaymentRes, err error)
	QueryPayment(ctx context.Context, req *v1.QueryPaymentReq) (res *v1.QueryPaymentRes, err error)
	ProcessCallback(ctx context.Context, req *v1.ProcessCallbackReq) (res *v1.ProcessCallbackRes, err error)
	CreateRefund(ctx context.Context, req *v1.CreateRefundReq) (res *v1.CreateRefundRes, err error)
	QueryRefund(ctx context.Context, req *v1.QueryRefundReq) (res *v1.QueryRefundRes, err error)
	GetPaymentMethods(ctx context.Context, req *v1.GetPaymentMethodsReq) (res *v1.GetPaymentMethodsRes, err error)
	CreateWechatJSAPIPayment(ctx context.Context, req *v1.CreateWechatJSAPIPaymentReq) (res *v1.CreateWechatJSAPIPaymentRes, err error)
	QueryWechatPayment(ctx context.Context, req *v1.QueryWechatPaymentReq) (res *v1.QueryWechatPaymentRes, err error)
	WechatCallbackTest(ctx context.Context, req *v1.WechatCallbackTestReq) (res *v1.WechatCallbackTestRes, err error)
	WechatPaymentConfig(ctx context.Context, req *v1.WechatPaymentConfigReq) (res *v1.WechatPaymentConfigRes, err error)
}
