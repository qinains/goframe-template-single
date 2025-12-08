// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
)

type (
	IShipping interface {
		// CreateShippingWithRoute 创建带路由规划的物流
		CreateShippingWithRoute(ctx context.Context, in *model.ShippingCreateInput) (*model.ShippingCreateOutput, error)
		// SyncTrackingFromThirdParty 从第三方API同步物流轨迹
		SyncTrackingFromThirdParty(ctx context.Context, shippingNo string) error
		// AutoSyncAllTracking 自动同步所有物流轨迹
		AutoSyncAllTracking(ctx context.Context) error
		// HandleShippingException 处理物流异常
		HandleShippingException(ctx context.Context, shippingNo string, exception *model.ShippingException) error
		// CalculateDeliveryTime 计算精准送达时间
		CalculateDeliveryTime(ctx context.Context, shippingNo string) (*model.DeliveryTimeEstimate, error)
		// OptimizeShippingRoute 优化物流路由
		OptimizeShippingRoute(ctx context.Context, fromAddress string, toAddress string, packageInfo *model.PackageDetail) (*model.ShippingRoute, error)
		// Create 创建物流信息 (实现接口要求)
		Create(ctx context.Context, in *model.ShippingCreateInput) (*model.ShippingCreateOutput, error)
		// Query 查询物流信息 (实现接口要求)
		Query(ctx context.Context, in *model.ShippingQueryInput) (*model.ShippingQueryOutput, error)
		// UpdateStatus 更新物流状态 (实现接口要求)
		UpdateStatus(ctx context.Context, in *model.ShippingStatusUpdateInput) error
		// AddTrack 添加物流轨迹 (实现接口要求)
		AddTrack(ctx context.Context, in *model.ShippingTrackAddInput) error
		// QueryCompanies 查询支持的物流公司 (实现接口要求)
		QueryCompanies(ctx context.Context) (*model.ShippingCompaniesOutput, error)
		// CalculateFee 计算运费 (实现接口要求)
		CalculateFee(ctx context.Context, in *model.ShippingFeeCalculateInput) (*model.ShippingFeeCalculateOutput, error)
		// List 物流列表查询 (实现接口要求)
		List(ctx context.Context, in *model.ShippingListInput) (*model.ShippingListOutput, error)
	}
)

var (
	localShipping IShipping
)

func Shipping() IShipping {
	if localShipping == nil {
		panic("implement not found for interface IShipping, forgot register?")
	}
	return localShipping
}

func RegisterShipping(i IShipping) {
	localShipping = i
}
