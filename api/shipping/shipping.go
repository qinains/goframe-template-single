// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package shipping

import (
	"context"

	"goframe-template-single/api/shipping/v1"
)

type IShippingV1 interface {
	CreateShipping(ctx context.Context, req *v1.CreateShippingReq) (res *v1.CreateShippingRes, err error)
	QueryShipping(ctx context.Context, req *v1.QueryShippingReq) (res *v1.QueryShippingRes, err error)
	UpdateShippingStatus(ctx context.Context, req *v1.UpdateShippingStatusReq) (res *v1.UpdateShippingStatusRes, err error)
	AddShippingTrack(ctx context.Context, req *v1.AddShippingTrackReq) (res *v1.AddShippingTrackRes, err error)
	GetShippingCompanies(ctx context.Context, req *v1.GetShippingCompaniesReq) (res *v1.GetShippingCompaniesRes, err error)
	CalculateShippingFee(ctx context.Context, req *v1.CalculateShippingFeeReq) (res *v1.CalculateShippingFeeRes, err error)
	ListShipping(ctx context.Context, req *v1.ListShippingReq) (res *v1.ListShippingRes, err error)
}
