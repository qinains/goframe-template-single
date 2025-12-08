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
	IPromotion interface {
		// CreatePromotion 创建促销活动
		CreatePromotion(ctx context.Context, in *model.CreatePromotionInput) (*model.CreatePromotionOutput, error)
		// UpdatePromotion 更新促销活动
		UpdatePromotion(ctx context.Context, in *model.UpdatePromotionInput) (*model.UpdatePromotionOutput, error)
		// DeletePromotion 删除促销活动
		DeletePromotion(ctx context.Context, in *model.DeletePromotionInput) (*model.DeletePromotionOutput, error)
		// GetPromotion 获取促销活动详情
		GetPromotion(ctx context.Context, in *model.GetPromotionInput) (*model.GetPromotionOutput, error)
		// GetPromotionList 获取促销活动列表
		GetPromotionList(ctx context.Context, in *model.GetPromotionListInput) (*model.GetPromotionListOutput, error)
		// ParticipatePromotion 参与促销活动
		ParticipatePromotion(ctx context.Context, in *model.ParticipatePromotionInput) (*model.ParticipatePromotionOutput, error)
		// GetParticipationList 获取参与记录列表
		GetParticipationList(ctx context.Context, in *model.GetParticipationListInput) (*model.GetParticipationListOutput, error)
		// GetPromotionStatistics 获取促销活动统计
		GetPromotionStatistics(ctx context.Context, in *model.GetPromotionStatisticsInput) (*model.GetPromotionStatisticsOutput, error)
		// CreateFlashSale 创建秒杀活动
		CreateFlashSale(ctx context.Context, in *model.CreateFlashSaleInput) (*model.CreateFlashSaleOutput, error)
		// ParticipateFlashSale 参与秒杀活动
		ParticipateFlashSale(ctx context.Context, in *model.ParticipateFlashSaleInput) (*model.ParticipateFlashSaleOutput, error)
		// CreateGroupBuy 创建拼团活动
		CreateGroupBuy(ctx context.Context, in *model.CreateGroupBuyInput) (*model.CreateGroupBuyOutput, error)
		// CreateGroup 创建拼团
		CreateGroup(ctx context.Context, in *model.CreateGroupInput) (*model.CreateGroupOutput, error)
		// JoinGroup 加入拼团
		JoinGroup(ctx context.Context, in *model.JoinGroupInput) (*model.JoinGroupOutput, error)
		// CreateFullReduce 创建满减活动
		CreateFullReduce(ctx context.Context, in *model.CreateFullReduceInput) (*model.CreateFullReduceOutput, error)
		// ValidateFullReduce 验证满减条件
		ValidateFullReduce(ctx context.Context, in *model.ValidateFullReduceInput) (*model.ValidateFullReduceOutput, error)
		// CreateBargain 创建砍价活动
		CreateBargain(ctx context.Context, in *model.CreateBargainInput) (*model.CreateBargainOutput, error)
		// StartBargain 开始砍价
		StartBargain(ctx context.Context, in *model.StartBargainInput) (*model.StartBargainOutput, error)
		// HelpBargain 帮助砍价
		HelpBargain(ctx context.Context, in *model.HelpBargainInput) (*model.HelpBargainOutput, error)
	}
)

var (
	localPromotion IPromotion
)

func Promotion() IPromotion {
	if localPromotion == nil {
		panic("implement not found for interface IPromotion, forgot register?")
	}
	return localPromotion
}

func RegisterPromotion(i IPromotion) {
	localPromotion = i
}
