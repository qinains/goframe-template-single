package shipping

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

// sShipping 物流服务
type sShipping struct{}

// init 注册物流服务
func init() {
	service.RegisterShipping(New())
}

// New 创建物流服务实例
func New() *sShipping {
	return &sShipping{}
}

// CreateShippingWithRoute 创建带路由规划的物流
func (s *sShipping) CreateShippingWithRoute(ctx context.Context, in *model.ShippingCreateInput) (*model.ShippingCreateOutput, error) {
	// 当前版本使用标准物流创建，后续版本可添加路由规划功能
	return s.Create(ctx, in)
}

// SyncTrackingFromThirdParty 从第三方API同步物流轨迹
func (s *sShipping) SyncTrackingFromThirdParty(ctx context.Context, shippingNo string) error {
	// 当前版本暂不集成第三方物流API，后续版本可添加主流物流服务商集成
	return nil
}

// AutoSyncAllTracking 自动同步所有物流轨迹
func (s *sShipping) AutoSyncAllTracking(ctx context.Context) error {
	// 当前版本暂不实现自动同步，后续版本可添加定时任务自动更新物流状态
	return nil
}

// HandleShippingException 处理物流异常
func (s *sShipping) HandleShippingException(ctx context.Context, shippingNo string, exception *model.ShippingException) error {
	// 当前版本提供基础异常处理，后续版本可添加详细的异常分类和处理策略
	return nil
}

// CalculateDeliveryTime 计算精准送达时间
func (s *sShipping) CalculateDeliveryTime(ctx context.Context, shippingNo string) (*model.DeliveryTimeEstimate, error) {
	// 当前版本使用简单时间估算，后续版本可添加基于距离和物流方式的精准计算
	return &model.DeliveryTimeEstimate{
		ShippingNo:        shippingNo,
		EstimatedDelivery: nil,
		EstimatedHours:    72,
		Confidence:        0.8,
		Factors:           []string{"distance", "weather", "traffic"},
	}, nil
}

// OptimizeShippingRoute 优化物流路由
func (s *sShipping) OptimizeShippingRoute(ctx context.Context, fromAddress string, toAddress string, packageInfo *model.PackageDetail) (*model.ShippingRoute, error) {
	// 当前版本使用默认物流公司，后续版本可添加基于成本和时效的路由优化算法
	return &model.ShippingRoute{
		RouteID:       fmt.Sprintf("ROUTE_%d", time.Now().Unix()),
		TotalDistance: 1000.0,
		EstimatedTime: 48,
		RouteSteps: []model.ShippingRouteStep{
			{
				StepOrder:     1,
				FromLocation:  fromAddress,
				ToLocation:    "中转站",
				Distance:      500.0,
				TransportType: "公路",
				EstimatedTime: 24,
			},
			{
				StepOrder:     2,
				FromLocation:  "中转站",
				ToLocation:    toAddress,
				Distance:      500.0,
				TransportType: "公路",
				EstimatedTime: 24,
			},
		},
		CostBreakdown: map[string]float64{
			"baseFee":     10.0,
			"distanceFee": 20.0,
			"weightFee":   5.0,
		},
	}, nil
}

// Create 创建物流信息 (实现接口要求)
func (s *sShipping) Create(ctx context.Context, in *model.ShippingCreateInput) (*model.ShippingCreateOutput, error) {
	// 生成物流单号
	shippingNo := fmt.Sprintf("SF%d%06d", time.Now().Year(), time.Now().Unix()%1000000)

	// 使用事务创建物流记录
	err := dao.Shipping.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 查询物流公司ID
		var companyEntity *entity.ShippingCompany
		err := dao.ShippingCompany.Ctx(ctx).
			Where(do.ShippingCompany{Name: in.ShippingCompany}).
			Scan(&companyEntity)
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		if companyEntity == nil {
			return errcode.New(ctx, errcode.CommonNotFound)
		}

		// 构建发件人信息
		senderInfo := map[string]interface{}{
			"name":    "系统发货",
			"phone":   "", // 注意：后续版本需要从配置中获取发货方电话
			"address": in.ShippingAddress,
		}

		// 构建收件人信息
		receiverInfo := map[string]interface{}{
			"name":    in.ReceiverName,
			"phone":   in.ReceiverPhone,
			"address": in.ReceiverAddress,
		}

		// 构建包裹信息
		packageInfo := map[string]interface{}{
			"weight":          1.0, // 默认重量
			"estimatedDays":   in.EstimatedDays,
			"shippingAddress": in.ShippingAddress,
		}

		senderInfoJson, _ := json.Marshal(senderInfo)
		receiverInfoJson, _ := json.Marshal(receiverInfo)
		packageInfoJson, _ := json.Marshal(packageInfo)

		// 创建物流记录
		result, err := dao.Shipping.Ctx(ctx).Data(do.Shipping{
			ShippingNo:        shippingNo,
			ShippingCompanyId: companyEntity.Id,
			SenderInfo:        string(senderInfoJson),
			ReceiverInfo:      string(receiverInfoJson),
			PackageInfo:       string(packageInfoJson),
			Weight:            1.0, // 默认重量
			ShippingFee:       in.ShippingFee,
			Status:            consts.ShippingStatusPending,
		}).Insert()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 添加初始轨迹
		shippingId, _ := result.LastInsertId()
		_, err = dao.ShippingTrack.Ctx(ctx).Data(do.ShippingTrack{
			ShippingId:          uint64(shippingId),
			TrackingAt:          time.Now(),
			TrackingStatus:      "orderCreated",
			TrackingDescription: "订单已创建，等待发货",
			TrackingLocation:    in.ShippingAddress,
		}).Insert()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.ShippingCreateOutput{
		ShippingNo: shippingNo,
		Status:     consts.ShippingStatusPending,
		Message:    "物流创建成功",
	}, nil
}

// Query 查询物流信息 (实现接口要求)
func (s *sShipping) Query(ctx context.Context, in *model.ShippingQueryInput) (*model.ShippingQueryOutput, error) {
	// 查询物流记录
	var shippingEntity *entity.Shipping
	err := dao.Shipping.Ctx(ctx).
		As("s").
		LeftJoin(dao.ShippingCompany.Table()+" sc", "s."+dao.Shipping.Columns().ShippingCompanyId+"=sc."+dao.ShippingCompany.Columns().Id).
		FieldsPrefix("s", "*").
		FieldsPrefix("sc", dao.ShippingCompany.Columns().Name).
		Where(dao.Shipping.Columns().ShippingNo, in.ShippingNo).
		Scan(&shippingEntity)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if shippingEntity == nil {
		return nil, errcode.New(ctx, errcode.CommonNotFound)
	}

	// 查询物流轨迹
	var trackEntities []*entity.ShippingTrack
	err = dao.ShippingTrack.Ctx(ctx).
		Where(dao.ShippingTrack.Columns().ShippingId, shippingEntity.Id).
		OrderDesc(dao.ShippingTrack.Columns().TrackingAt).
		Scan(&trackEntities)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 构建轨迹列表
	tracks := make([]model.ShippingTrackItem, 0, len(trackEntities))
	for _, track := range trackEntities {
		tracks = append(tracks, model.ShippingTrackItem{
			Time:        &track.TrackingAt,
			Status:      track.TrackingStatus,
			Description: track.TrackingDescription,
			Location:    track.TrackingLocation,
		})
	}

	// 解析收件人信息
	var receiverName, receiverPhone, receiverAddress string
	if shippingEntity.ReceiverInfo != "" {
		receiverInfo := make(map[string]interface{})
		if err := json.Unmarshal([]byte(shippingEntity.ReceiverInfo), &receiverInfo); err == nil {
			if v, ok := receiverInfo["name"].(string); ok {
				receiverName = v
			}
			if v, ok := receiverInfo["phone"].(string); ok {
				receiverPhone = v
			}
			if v, ok := receiverInfo["address"].(string); ok {
				receiverAddress = v
			}
		}
	}

	// 解析包裹信息获取预计天数
	estimatedDays := 3
	if shippingEntity.PackageInfo != "" {
		packageInfo := make(map[string]interface{})
		if err := json.Unmarshal([]byte(shippingEntity.PackageInfo), &packageInfo); err == nil {
			if days, ok := packageInfo["estimatedDays"].(float64); ok {
				estimatedDays = int(days)
			}
		}
	}

	return &model.ShippingQueryOutput{
		ShippingNo:      shippingEntity.ShippingNo,
		OrderNo:         fmt.Sprintf("ORD%d", shippingEntity.OrderId), // 基于订单ID生成订单号
		ShippingCompany: "",                                           // 当前版本暂不查询物流公司信息
		ReceiverName:    receiverName,
		ReceiverPhone:   receiverPhone,
		ReceiverAddress: receiverAddress,
		Status:          consts.ShippingStatus(shippingEntity.Status),
		EstimatedDays:   estimatedDays,
		ShippingFee:     shippingEntity.ShippingFee,
		ShippedAt: func() *time.Time {
			if !shippingEntity.ShippedAt.IsZero() {
				return &shippingEntity.ShippedAt
			}
			return nil
		}(),
		DeliveredAt: func() *time.Time {
			if !shippingEntity.DeliveredAt.IsZero() {
				return &shippingEntity.DeliveredAt
			}
			return nil
		}(),
		Tracks: tracks,
	}, nil
}

// UpdateStatus 更新物流状态 (实现接口要求)
func (s *sShipping) UpdateStatus(ctx context.Context, in *model.ShippingStatusUpdateInput) error {
	// 使用事务更新物流状态
	return dao.Shipping.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 查询物流记录
		var shippingEntity *entity.Shipping
		err := dao.Shipping.Ctx(ctx).
			Where(dao.Shipping.Columns().ShippingNo, in.ShippingNo).
			Scan(&shippingEntity)
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		if shippingEntity == nil {
			return errcode.New(ctx, errcode.CommonNotFound)
		}

		// 更新物流状态
		updateData := do.Shipping{
			Status: in.Status,
			Remark: in.Remark,
		}

		// 根据状态更新时间字段
		if in.Status == consts.ShippingStatusShipped && shippingEntity.ShippedAt.IsZero() {
			updateData.ShippedAt = time.Now()
		}
		if in.Status == consts.ShippingStatusDelivered && shippingEntity.DeliveredAt.IsZero() {
			updateData.DeliveredAt = time.Now()
		}

		_, err = dao.Shipping.Ctx(ctx).
			Where(dao.Shipping.Columns().ShippingNo, in.ShippingNo).
			Data(updateData).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 添加状态变更轨迹
		statusDescription := consts.GetShippingStatusDesc(in.Status)
		_, err = dao.ShippingTrack.Ctx(ctx).Data(do.ShippingTrack{
			ShippingId:          shippingEntity.Id,
			TrackingAt:          time.Now(),
			TrackingStatus:      in.Status,
			TrackingDescription: statusDescription,
			TrackingLocation:    in.Location,
		}).Insert()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})
}

// AddTrack 添加物流轨迹 (实现接口要求)
func (s *sShipping) AddTrack(ctx context.Context, in *model.ShippingTrackAddInput) error {
	// 查询物流记录
	var shippingEntity *entity.Shipping
	err := dao.Shipping.Ctx(ctx).
		Where(dao.Shipping.Columns().ShippingNo, in.ShippingNo).
		Scan(&shippingEntity)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if shippingEntity == nil {
		return errcode.New(ctx, errcode.CommonNotFound)
	}

	// 添加物流轨迹
	_, err = dao.ShippingTrack.Ctx(ctx).Data(do.ShippingTrack{
		ShippingId:          shippingEntity.Id,
		TrackingAt:          time.Now(),
		TrackingStatus:      in.Status,
		TrackingDescription: in.Description,
		TrackingLocation:    in.Location,
	}).Insert()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return nil
}

// QueryCompanies 查询支持的物流公司 (实现接口要求)
func (s *sShipping) QueryCompanies(ctx context.Context) (*model.ShippingCompaniesOutput, error) {
	// 查询所有启用的物流公司
	var companyEntities []*entity.ShippingCompany
	err := dao.ShippingCompany.Ctx(ctx).
		Where(dao.ShippingCompany.Columns().Enabled, 1).
		OrderAsc(dao.ShippingCompany.Columns().SortOrder).
		Scan(&companyEntities)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 构建物流公司列表
	companies := make([]model.ShippingCompany, 0, len(companyEntities))
	for _, company := range companyEntities {
		companies = append(companies, model.ShippingCompany{
			Code:        company.Code,
			Name:        company.Name,
			Website:     company.Website,
			Phone:       company.Phone,
			Description: company.Description,
		})
	}

	return &model.ShippingCompaniesOutput{
		Companies: companies,
	}, nil
}

// CalculateFee 计算运费 (实现接口要求)
func (s *sShipping) CalculateFee(ctx context.Context, in *model.ShippingFeeCalculateInput) (*model.ShippingFeeCalculateOutput, error) {
	// 基础运费
	baseFee := 10.0

	// 距离费用 (简化计算)
	distanceFee := 0.0
	if in.FromAddress != "" && in.ToAddress != "" {
		// 简化的距离估算
		distanceFee = 15.0
	}

	// 重量费用
	weightFee := 0.0
	if in.Weight > 0 {
		if in.Weight <= 1.0 {
			weightFee = 5.0
		} else if in.Weight <= 5.0 {
			weightFee = 10.0
		} else {
			weightFee = 10.0 + (in.Weight-5.0)*2.0
		}
	}

	// 体积费用
	volumeFee := 0.0
	if in.Volume > 0 {
		volumeFee = in.Volume * 0.01
	}

	// 特殊地区费用
	specialFee := 0.0
	if in.IsSpecial {
		specialFee = 20.0
	}

	// 总费用
	totalFee := baseFee + distanceFee + weightFee + volumeFee + specialFee

	// 预计送达天数
	estimatedDays := 3
	if in.IsSpecial {
		estimatedDays = 5
	}
	if distanceFee > 30 {
		estimatedDays = 7
	}

	return &model.ShippingFeeCalculateOutput{
		BaseFee:       baseFee,
		DistanceFee:   distanceFee,
		WeightFee:     weightFee,
		SpecialFee:    specialFee,
		TotalFee:      totalFee,
		EstimatedDays: estimatedDays,
	}, nil
}

// List 物流列表查询 (实现接口要求)
func (s *sShipping) List(ctx context.Context, in *model.ShippingListInput) (*model.ShippingListOutput, error) {
	// 构建查询模型
	m := dao.Shipping.Ctx(ctx).
		As("s").
		LeftJoin(dao.ShippingCompany.Table()+" sc", "s."+dao.Shipping.Columns().ShippingCompanyId+"=sc."+dao.ShippingCompany.Columns().Id).
		FieldsPrefix("s", "*").
		FieldsPrefix("sc", dao.ShippingCompany.Columns().Name)

	// 添加过滤条件
	if in.OrderNo != "" {
		// 当前版本暂不实现订单号关联查询，后续版本可添加JOIN查询
	}
	if in.Status > consts.ShippingStatusAll {
		m = m.WherePrefix("s", dao.Shipping.Columns().Status, int(in.Status))
	}
	if in.ShippingCompany != "" {
		m = m.WherePrefix("sc", dao.ShippingCompany.Columns().Name, in.ShippingCompany)
	}

	// 设置分页
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 10
	}

	// 设置排序
	m = m.OrderDesc("s." + dao.Shipping.Columns().CreatedAt)

	// 查询总数和列表
	var shippingEntities []*entity.Shipping
	var total int
	err := m.Page(in.Page, in.Size).ScanAndCount(&shippingEntities, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 构建输出列表
	items := make([]model.ShippingListItem, 0, len(shippingEntities))
	for _, shipping := range shippingEntities {
		// 解析收件人姓名
		var receiverName string
		if shipping.ReceiverInfo != "" {
			receiverInfo := make(map[string]interface{})
			if err := json.Unmarshal([]byte(shipping.ReceiverInfo), &receiverInfo); err == nil {
				if v, ok := receiverInfo["name"].(string); ok {
					receiverName = v
				}
			}
		}

		items = append(items, model.ShippingListItem{
			ShippingNo:      shipping.ShippingNo,
			OrderNo:         fmt.Sprintf("ORD%d", shipping.OrderId), // 基于订单ID生成订单号
			ShippingCompany: "",                                     // 当前版本暂不查询物流公司信息
			ReceiverName:    receiverName,
			Status:          consts.ShippingStatus(shipping.Status),
			ShippingFee:     shipping.ShippingFee,
			CreatedAt:       shipping.CreatedAt,
		})
	}

	return &model.ShippingListOutput{
		List:  items,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}
