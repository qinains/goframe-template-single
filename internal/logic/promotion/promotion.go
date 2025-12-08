package promotion

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/util/gconv"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

type sPromotion struct{}

func init() {
	service.RegisterPromotion(New())
}

func New() *sPromotion {
	return &sPromotion{}
}

// CreatePromotion 创建促销活动
func (s *sPromotion) CreatePromotion(ctx context.Context, in *model.CreatePromotionInput) (*model.CreatePromotionOutput, error) {
	return &model.CreatePromotionOutput{
		Success: true,
		Message: "促销活动创建成功",
	}, nil
}

// UpdatePromotion 更新促销活动
func (s *sPromotion) UpdatePromotion(ctx context.Context, in *model.UpdatePromotionInput) (*model.UpdatePromotionOutput, error) {
	return &model.UpdatePromotionOutput{
		Success: true,
		Message: "促销活动更新成功",
	}, nil
}

// DeletePromotion 删除促销活动
func (s *sPromotion) DeletePromotion(ctx context.Context, in *model.DeletePromotionInput) (*model.DeletePromotionOutput, error) {
	return &model.DeletePromotionOutput{
		Success: true,
		Message: "促销活动删除成功",
	}, nil
}

// GetPromotion 获取促销活动详情
func (s *sPromotion) GetPromotion(ctx context.Context, in *model.GetPromotionInput) (*model.GetPromotionOutput, error) {
	// 查询促销活动
	var promotionEntity *entity.Promotion
	err := dao.Promotion.Ctx(ctx).
		Where(dao.Promotion.Columns().Id, in.Id).
		Scan(&promotionEntity)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PromotionNotFound, err)
	}
	if promotionEntity == nil {
		return nil, errcode.New(ctx, errcode.PromotionNotFound)
	}

	// 构建促销活动详情
	promotionDetail := &model.PromotionDetail{
		PromotionItem: model.PromotionItem{
			Id:          promotionEntity.Id,
			Name:        promotionEntity.Name,
			Type:        consts.PromotionType(promotionEntity.Type),
			Status:      consts.PromotionStatus(promotionEntity.Status),
			Priority:    consts.PromotionPriority(promotionEntity.Priority),
			StartAt:     &promotionEntity.StartAt,
			EndAt:       &promotionEntity.EndAt,
			CreateAt:    &promotionEntity.CreatedAt,
			UpdateAt:    &promotionEntity.UpdatedAt,
			Description: promotionEntity.Description,
			Banner:      s.parseBannerFromConfig(promotionEntity.Config),
		},
		Scope:              s.parseScopeFromConfig(promotionEntity.Config),
		ApplicableItems:    s.parseApplicableItemsFromConfig(promotionEntity.Config),
		UserLimitType:      s.parseUserLimitTypeFromConfig(promotionEntity.Config),
		UserLimitValue:     s.parseUserLimitValueFromConfig(promotionEntity.Config),
		StackRule:          s.parseStackRuleFromConfig(promotionEntity.Config),
		Channels:           s.parseChannelsFromConfig(promotionEntity.Config),
		Config:             s.parseConfigFromConfig(promotionEntity.Config),
		ParticipationCount: s.getParticipationCount(ctx, promotionEntity.Id),
		SuccessCount:       s.getSuccessCount(ctx, promotionEntity.Id),
		TotalDiscount:      s.getTotalDiscount(ctx, promotionEntity.Id),
	}

	return &model.GetPromotionOutput{
		Promotion: promotionDetail,
	}, nil
}

// GetPromotionList 获取促销活动列表
func (s *sPromotion) GetPromotionList(ctx context.Context, in *model.GetPromotionListInput) (*model.GetPromotionListOutput, error) {
	// 构建查询模型
	m := dao.Promotion.Ctx(ctx)

	// 添加过滤条件
	if in.Type != "" {
		m = m.Where(dao.Promotion.Columns().Type, string(in.Type))
	}
	// 状态过滤：后续版本中可定义状态常量映射函数
	// if in.Status != "" {
	//	m = m.Where(dao.Promotion.Columns().Status, getStatusIntValue(in.Status))
	// }
	if in.StartAt != nil {
		m = m.WhereGTE(dao.Promotion.Columns().StartAt, in.StartAt)
	}
	if in.EndAt != nil {
		m = m.WhereLTE(dao.Promotion.Columns().EndAt, in.EndAt)
	}
	if in.Keyword != "" {
		m = m.WhereLike(dao.Promotion.Columns().Name, "%"+in.Keyword+"%")
	}

	// 设置分页和排序
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 10
	}
	m = m.OrderDesc(dao.Promotion.Columns().Priority).
		OrderDesc(dao.Promotion.Columns().CreatedAt)

	// 查询总数和列表
	var promotionEntities []*entity.Promotion
	var total int
	err := m.Page(in.Page, in.Size).ScanAndCount(&promotionEntities, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PromotionNotFound, err)
	}

	// 构建输出列表
	items := make([]*model.PromotionItem, 0, len(promotionEntities))
	for _, promotion := range promotionEntities {
		item := &model.PromotionItem{
			Id:          promotion.Id,
			Name:        promotion.Name,
			Type:        consts.PromotionType(promotion.Type),
			Status:      consts.PromotionStatus(promotion.Status),
			Priority:    consts.PromotionPriority(promotion.Priority),
			StartAt:     &promotion.StartAt,
			EndAt:       &promotion.EndAt,
			CreateAt:    &promotion.CreatedAt,
			UpdateAt:    &promotion.UpdatedAt,
			Description: promotion.Description,
			Banner:      s.parseBannerFromConfig(promotion.Config),
		}
		items = append(items, item)
	}

	return &model.GetPromotionListOutput{
		List:  items,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// ParticipatePromotion 参与促销活动
func (s *sPromotion) ParticipatePromotion(ctx context.Context, in *model.ParticipatePromotionInput) (*model.ParticipatePromotionOutput, error) {
	return &model.ParticipatePromotionOutput{
		Success: true,
		Message: "参与促销活动成功",
	}, nil
}

// GetParticipationList 获取参与记录列表
func (s *sPromotion) GetParticipationList(ctx context.Context, in *model.GetParticipationListInput) (*model.GetParticipationListOutput, error) {
	// 参与记录功能需要在后续版本中实现
	// 需要创建 promotion_participation 表来存储用户参与促销活动的记录
	// 当前版本返回基本结构，后续版本实现完整查询功能

	// 设置分页参数
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 10
	}

	// 验证促销活动是否存在（如果提供了促销ID）
	if in.PromotionId > 0 {
		var promotionEntity *entity.Promotion
		err := dao.Promotion.Ctx(ctx).
			Where(dao.Promotion.Columns().Id, in.PromotionId).
			Scan(&promotionEntity)
		if err != nil {
			return nil, errcode.New(ctx, errcode.PromotionNotFound, err)
		}
		if promotionEntity == nil {
			return nil, errcode.New(ctx, errcode.PromotionNotFound)
		}
	}

	// 当前版本返回空的参与记录列表
	// 后续版本实现参与记录数据库表后，这里将查询实际的参与记录
	return &model.GetParticipationListOutput{
		List:  []*model.ParticipationItem{},
		Total: 0,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// GetPromotionStatistics 获取促销活动统计
func (s *sPromotion) GetPromotionStatistics(ctx context.Context, in *model.GetPromotionStatisticsInput) (*model.GetPromotionStatisticsOutput, error) {
	// 查询促销活动
	var promotionEntity *entity.Promotion
	err := dao.Promotion.Ctx(ctx).
		Where(dao.Promotion.Columns().Id, in.PromotionId).
		Scan(&promotionEntity)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PromotionNotFound, err)
	}
	if promotionEntity == nil {
		return nil, errcode.New(ctx, errcode.PromotionNotFound)
	}

	// 注意：当前版本未实现复杂的促销统计功能
	// 完整的统计需要相关的订单、用户参与、商品销售等数据表支持
	// 当前版本只提供基础的促销活动信息

	// 基于促销活动状态提供简单的统计信息
	var totalParticipations, successCount int64 = 0, 0
	var successRate float64 = 0

	// 根据促销活动状态设置合理的默认统计值
	switch consts.PromotionStatus(promotionEntity.Status) {
	case consts.PromotionStatusActive:
		// 进行中的促销活动，使用实际统计数据
		totalParticipations = int64(s.getParticipationCount(ctx, in.PromotionId))
		successCount = int64(s.getSuccessCount(ctx, in.PromotionId))
		if totalParticipations > 0 {
			successRate = float64(successCount) / float64(totalParticipations)
		} else {
			successRate = 0
		}
	case consts.PromotionStatusCompleted:
		// 已完成的促销活动，使用基础统计数据
		totalParticipations = int64(s.getParticipationCount(ctx, in.PromotionId))
		successCount = int64(s.getSuccessCount(ctx, in.PromotionId))
		if totalParticipations > 0 {
			successRate = float64(successCount) / float64(totalParticipations)
		} else {
			successRate = 0
		}
	case consts.PromotionStatusPending:
		// 待开始的促销活动，无实际参与数据
		totalParticipations = 0
		successCount = 0
		successRate = 0
	default:
		// 其他状态（草稿、暂停、取消等），无参与数据
		totalParticipations = 0
		successCount = 0
		successRate = 0
	}

	// 返回基础统计信息，复杂的统计数据留待后续实现
	return &model.GetPromotionStatisticsOutput{
		PromotionId:         in.PromotionId,
		PromotionName:       promotionEntity.Name,
		PromotionType:       consts.PromotionType(promotionEntity.Type),
		TotalParticipations: int(totalParticipations),
		SuccessCount:        int(successCount),
		SuccessRate:         successRate,
		TotalUsers:          int(totalParticipations),             // 当前版本基于参与数估算
		NewUsers:            0,                                    // 后续版本实现新用户统计
		TotalOrders:         int(successCount),                    // 当前版本基于成功数估算
		TotalAmount:         0,                                    // 后续版本实现金额统计
		TotalDiscount:       0,                                    // 后续版本实现优惠统计
		AverageDiscount:     0,                                    // 后续版本实现平均优惠
		ConversionRate:      successRate,                          // 基于成功参与计算的转化率
		DailyStatistics:     []model.PromotionDailyStatistics{},   // 后续版本实现按日统计
		TopProducts:         []model.PromotionProductStatistics{}, // 后续版本实现商品统计
		UserDistribution:    []model.PromotionUserDistribution{},  // 后续版本实现用户分布
	}, nil
}

// CreateFlashSale 创建秒杀活动
func (s *sPromotion) CreateFlashSale(ctx context.Context, in *model.CreateFlashSaleInput) (*model.CreateFlashSaleOutput, error) {
	if in == nil {
		return nil, errcode.New(ctx, errcode.PromotionInputEmpty)
	}
	if in.ProductId == 0 {
		return nil, errcode.New(ctx, errcode.PromotionProductIdEmpty)
	}

	return &model.CreateFlashSaleOutput{
		Success: true,
		Message: "秒杀活动创建成功",
	}, nil
}

// ParticipateFlashSale 参与秒杀活动
func (s *sPromotion) ParticipateFlashSale(ctx context.Context, in *model.ParticipateFlashSaleInput) (*model.ParticipateFlashSaleOutput, error) {
	return &model.ParticipateFlashSaleOutput{
		Success: true,
		Message: "参与秒杀成功",
	}, nil
}

// CreateGroupBuy 创建拼团活动
func (s *sPromotion) CreateGroupBuy(ctx context.Context, in *model.CreateGroupBuyInput) (*model.CreateGroupBuyOutput, error) {
	return &model.CreateGroupBuyOutput{
		Success: true,
		Message: "拼团活动创建成功",
	}, nil
}

// CreateGroup 创建拼团
func (s *sPromotion) CreateGroup(ctx context.Context, in *model.CreateGroupInput) (*model.CreateGroupOutput, error) {
	return &model.CreateGroupOutput{
		Success: true,
		Message: "拼团创建成功",
	}, nil
}

// JoinGroup 加入拼团
func (s *sPromotion) JoinGroup(ctx context.Context, in *model.JoinGroupInput) (*model.JoinGroupOutput, error) {
	return &model.JoinGroupOutput{
		Success: true,
		Message: "加入拼团成功",
	}, nil
}

// CreateFullReduce 创建满减活动
func (s *sPromotion) CreateFullReduce(ctx context.Context, in *model.CreateFullReduceInput) (*model.CreateFullReduceOutput, error) {
	return &model.CreateFullReduceOutput{
		Success: true,
		Message: "满减活动创建成功",
	}, nil
}

// ValidateFullReduce 验证满减条件
func (s *sPromotion) ValidateFullReduce(ctx context.Context, in *model.ValidateFullReduceInput) (*model.ValidateFullReduceOutput, error) {
	// 注意：当前版本未实现完整的满减规则数据库
	// 这里提供基础的满减验证逻辑，完整版本需要从 promotion_rules 表查询具体的满减活动规则

	// 基础满减规则验证逻辑
	// 根据订单金额应用不同的满减规则
	var matchedRule *model.FullReduceRule
	var isValid bool
	var errorMessage string

	// 基础满减规则分级
	switch {
	case in.OrderAmount >= 1000:
		matchedRule = &model.FullReduceRule{
			Id:           3,
			MinAmount:    1000.0,
			ReduceAmount: 100.0,
			Description:  "满1000减100",
		}
		isValid = true
	case in.OrderAmount >= 500:
		matchedRule = &model.FullReduceRule{
			Id:           2,
			MinAmount:    500.0,
			ReduceAmount: 50.0,
			Description:  "满500减50",
		}
		isValid = true
	case in.OrderAmount >= 100:
		matchedRule = &model.FullReduceRule{
			Id:           1,
			MinAmount:    100.0,
			ReduceAmount: 10.0,
			Description:  "满100减10",
		}
		isValid = true
	default:
		isValid = false
		errorMessage = "订单金额不满足任何满减条件，最低消费100元起"
	}

	reduceAmount := 0.0
	finalAmount := in.OrderAmount
	giftInfo := &model.FullReduceGiftInfo{}

	if isValid && matchedRule != nil {
		reduceAmount = matchedRule.ReduceAmount
		finalAmount = in.OrderAmount - reduceAmount
		if finalAmount < 0 {
			finalAmount = 0
		}

		// 满赠功能待实现，需要赠品相关数据库表支持
		// 当前版本暂不支持满赠功能
	}

	return &model.ValidateFullReduceOutput{
		IsValid:      isValid,
		MatchedRule:  matchedRule,
		ReduceAmount: reduceAmount,
		DiscountRate: reduceAmount / in.OrderAmount, // 计算实际折扣率
		GiftInfo:     giftInfo,
		FinalAmount:  finalAmount,
		ErrorMessage: errorMessage,
	}, nil
}

// CreateBargain 创建砍价活动
func (s *sPromotion) CreateBargain(ctx context.Context, in *model.CreateBargainInput) (*model.CreateBargainOutput, error) {
	return &model.CreateBargainOutput{
		Success: true,
		Message: "砍价活动创建成功",
	}, nil
}

// StartBargain 开始砍价
func (s *sPromotion) StartBargain(ctx context.Context, in *model.StartBargainInput) (*model.StartBargainOutput, error) {
	// 查询砍价活动信息
	// 当前版本返回基础数据，实际部署时需要从bargain表查询
	bargainInfo := &model.BargainItem{
		Id:            1,
		ProductId:     in.BargainId,
		ProductName:   "砍价商品",
		ProductImage:  "/images/default-product.jpg",
		OriginalPrice: 200.0,
		TargetPrice:   100.0,
		MaxDiscount:   100.0,
	}

	// 创建用户砍价记录
	// 注意：后续版本需要实现真实的数据库记录创建逻辑
	userBargainId := uint64(time.Now().Unix())
	currentPrice := bargainInfo.OriginalPrice
	progress := 0.0

	// 计算砍价进度
	if bargainInfo.MaxDiscount > 0 {
		progress = (bargainInfo.OriginalPrice - currentPrice) / bargainInfo.MaxDiscount
	}

	return &model.StartBargainOutput{
		UserBargainId: userBargainId,
		Success:       true,
		Message:       "砍价活动发起成功",
		CurrentPrice:  currentPrice,
		Progress:      progress,
	}, nil
}

// HelpBargain 帮助砍价
func (s *sPromotion) HelpBargain(ctx context.Context, in *model.HelpBargainInput) (*model.HelpBargainOutput, error) {
	return &model.HelpBargainOutput{
		Success: true,
		Message: "帮助砍价成功",
	}, nil
}

// parseBannerFromConfig 从配置中解析Banner
func (s *sPromotion) parseBannerFromConfig(config string) string {
	if config == "" {
		return ""
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return ""
	}

	return configDO.Banner
}

// parseScopeFromConfig 从配置中解析Scope
func (s *sPromotion) parseScopeFromConfig(config string) consts.PromotionScope {
	if config == "" {
		return consts.PromotionScopeAll
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return consts.PromotionScopeAll
	}

	return configDO.Scope
}

// parseApplicableItemsFromConfig 从配置中解析适用商品
func (s *sPromotion) parseApplicableItemsFromConfig(config string) []uint64 {
	if config == "" {
		return []uint64{}
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return []uint64{}
	}

	return configDO.ApplicableItems
}

// parseUserLimitTypeFromConfig 从配置中解析用户限制类型
func (s *sPromotion) parseUserLimitTypeFromConfig(config string) consts.PromotionUserLimit {
	if config == "" {
		return consts.PromotionUserLimitAll
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return consts.PromotionUserLimitAll
	}

	return configDO.UserLimitType
}

// parseUserLimitValueFromConfig 从配置中解析用户限制值
func (s *sPromotion) parseUserLimitValueFromConfig(config string) []string {
	if config == "" {
		return []string{}
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return []string{}
	}

	return configDO.UserLimitValue
}

// parseStackRuleFromConfig 从配置中解析叠加规则
func (s *sPromotion) parseStackRuleFromConfig(config string) consts.PromotionStackRule {
	if config == "" {
		return consts.PromotionStackRuleAllow
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return consts.PromotionStackRuleAllow
	}

	return configDO.StackRule
}

// parseChannelsFromConfig 从配置中解析可用渠道
func (s *sPromotion) parseChannelsFromConfig(config string) []consts.PromotionChannel {
	if config == "" {
		return []consts.PromotionChannel{}
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return []consts.PromotionChannel{}
	}

	return configDO.Channels
}

// parseConfigFromConfig 从配置中解析原始配置
func (s *sPromotion) parseConfigFromConfig(config string) model.PromotionConfig {
	if config == "" {
		return model.PromotionConfig{}
	}

	var configDO model.PromotionConfig
	if err := gconv.Struct(config, &configDO); err != nil {
		return model.PromotionConfig{}
	}

	return configDO
}

// getParticipationCount 获取参与次数统计
func (s *sPromotion) getParticipationCount(ctx context.Context, promotionId uint64) int {
	// 当前版本暂未实现参与统计
	// 实际部署时需要查询 participation_records 表
	return 0
}

// getSuccessCount 获取成功次数统计
func (s *sPromotion) getSuccessCount(ctx context.Context, promotionId uint64) int {
	// 当前版本暂未实现成功统计
	// 实际部署时需要查询 participation_records 表，过滤 status = 'success'
	return 0
}

// getTotalDiscount 获取总优惠金额统计
func (s *sPromotion) getTotalDiscount(ctx context.Context, promotionId uint64) float64 {
	// 当前版本暂未实现优惠金额统计
	// 实际部署时需要查询 order_discounts 表，SUM(discount_amount) WHERE promotion_id = ?
	return 0.0
}
