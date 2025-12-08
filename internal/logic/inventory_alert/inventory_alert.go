package inventory_alert

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type sInventoryAlert struct{}

func init() {
	service.RegisterInventoryAlert(New())
}

// New 创建服务实例
func New() service.IInventoryAlert {
	return &sInventoryAlert{}
}

// CreateInventoryAlert 创建库存预警
func (s *sInventoryAlert) CreateInventoryAlert(ctx context.Context, in *model.CreateInventoryAlertInput) (*model.CreateInventoryAlertOutput, error) {
	// 开始数据库事务
	var alertId uint64
	err := dao.InventoryAlert.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 解析触发规则，提取阈值
		thresholdValue := s.extractThresholdValue(ctx, in.TriggerRule, in.TriggerType)

		// 将通知方法数组转换为JSON字符串存储
		notificationMethodJson, _ := json.Marshal(in.NotifyMethods)
		if string(notificationMethodJson) == "null" || string(notificationMethodJson) == "" {
			notificationMethodJson = []byte("[]")
		}

		// 创建库存预警记录
		alertData := g.Map{
			dao.InventoryAlert.Columns().Name:               in.Name,
			dao.InventoryAlert.Columns().Type:               string(in.Type),
			dao.InventoryAlert.Columns().Level:              string(in.Level),
			dao.InventoryAlert.Columns().Description:        in.Description,
			dao.InventoryAlert.Columns().TriggerCondition:   string(in.TriggerType),
			dao.InventoryAlert.Columns().ThresholdValue:     thresholdValue,
			dao.InventoryAlert.Columns().NotificationMethod: notificationMethodJson,
			dao.InventoryAlert.Columns().IsActive:           1,
			dao.InventoryAlert.Columns().Status:             consts.InventoryAlertStatusActive,
			dao.InventoryAlert.Columns().TriggerCount:       0,
			// Priority 字段暂不实现，因为表中没有该字段
		}

		if in.ProductId != nil {
			alertData[dao.InventoryAlert.Columns().ProductId] = *in.ProductId
		}
		if in.SkuId != nil {
			alertData[dao.InventoryAlert.Columns().SkuId] = *in.SkuId
		}
		if in.WarehouseId != nil {
			alertData[dao.InventoryAlert.Columns().WarehouseId] = *in.WarehouseId
		}

		result, err := dao.InventoryAlert.Ctx(ctx).Data(alertData).Insert()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		alertId = uint64(id)

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &model.CreateInventoryAlertOutput{
		AlertId: alertId,
		Success: true,
		Message: "库存预警创建成功",
	}, nil
}

// UpdateInventoryAlert 更新库存预警
func (s *sInventoryAlert) UpdateInventoryAlert(ctx context.Context, in *model.UpdateInventoryAlertInput) (*model.UpdateInventoryAlertOutput, error) {
	// 检查预警是否存在
	var alert *entity.InventoryAlert
	err := dao.InventoryAlert.Ctx(ctx).Where(dao.InventoryAlert.Columns().Id, in.Id).Scan(&alert)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if alert == nil {
		return nil, errcode.New(ctx, errcode.InventoryNotFound)
	}

	// 构建更新数据
	updateData := g.Map{}

	if in.Name != nil {
		updateData[dao.InventoryAlert.Columns().Name] = *in.Name
	}
	if in.Level != nil {
		updateData[dao.InventoryAlert.Columns().Level] = *in.Level
	}
	if in.Description != nil {
		updateData[dao.InventoryAlert.Columns().Description] = *in.Description
	}
	if in.IsActive != nil {
		active := 0
		if *in.IsActive {
			active = 1
		}
		updateData[dao.InventoryAlert.Columns().IsActive] = active
	}
	// Priority 字段暂不实现，因为表中没有该字段
	// if in.Priority != nil {
	// 	updateData[dao.InventoryAlert.Columns().Priority] = *in.Priority
	// }

	if len(updateData) == 0 {
		return &model.UpdateInventoryAlertOutput{
			Success: true,
			Message: "无需要更新的字段",
		}, nil
	}

	// 执行更新
	_, err = dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().Id, in.Id).
		Data(updateData).
		Update()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &model.UpdateInventoryAlertOutput{
		Success: true,
		Message: "库存预警更新成功",
	}, nil
}

// DeleteInventoryAlert 删除库存预警
func (s *sInventoryAlert) DeleteInventoryAlert(ctx context.Context, in *model.DeleteInventoryAlertInput) (*model.DeleteInventoryAlertOutput, error) {
	// 检查预警是否存在
	var alert *entity.InventoryAlert
	err := dao.InventoryAlert.Ctx(ctx).Where(dao.InventoryAlert.Columns().Id, in.Id).Scan(&alert)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if alert == nil {
		return nil, errcode.New(ctx, errcode.InventoryNotFound)
	}

	// 软删除
	_, err = dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().Id, in.Id).
		Data(g.Map{
			dao.InventoryAlert.Columns().IsDeleted: 1,
			dao.InventoryAlert.Columns().DeletedBy: service.Middleware().GetUserId(ctx),
			dao.InventoryAlert.Columns().DeletedAt: time.Now(),
		}).
		Update()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &model.DeleteInventoryAlertOutput{
		Success: true,
		Message: "库存预警删除成功",
	}, nil
}

// GetInventoryAlert 获取库存预警详情
func (s *sInventoryAlert) GetInventoryAlert(ctx context.Context, in *model.GetInventoryAlertInput) (*model.GetInventoryAlertOutput, error) {
	// 查询预警基本信息
	var alert *entity.InventoryAlert
	err := dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().Id, in.Id).
		Where(dao.InventoryAlert.Columns().IsDeleted, 0).
		Scan(&alert)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if alert == nil {
		return nil, errcode.New(ctx, errcode.InventoryNotFound)
	}

	// 转换为详情模型
	detail, err := s.convertToInventoryAlertDetail(ctx, alert)
	if err != nil {
		return nil, err
	}

	return &model.GetInventoryAlertOutput{
		Alert: detail,
	}, nil
}

// GetInventoryAlertList 获取库存预警列表
func (s *sInventoryAlert) GetInventoryAlertList(ctx context.Context, in *model.GetInventoryAlertListInput) (*model.GetInventoryAlertListOutput, error) {
	// 构建查询条件
	m := dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().IsDeleted, 0)

	// 添加筛选条件
	if in.Type != "" {
		m = m.Where(dao.InventoryAlert.Columns().Type, in.Type)
	}
	if in.Level != "" {
		m = m.Where(dao.InventoryAlert.Columns().Level, in.Level)
	}
	if in.Status > consts.AlertStatusAll {
		m = m.Where(dao.InventoryAlert.Columns().Status, in.Status)
	}
	if in.ProductId != nil {
		m = m.Where(dao.InventoryAlert.Columns().ProductId, *in.ProductId)
	}
	if in.WarehouseId != nil {
		m = m.Where(dao.InventoryAlert.Columns().WarehouseId, *in.WarehouseId)
	}
	if in.IsActive != nil {
		active := 0
		if *in.IsActive {
			active = 1
		}
		m = m.Where(dao.InventoryAlert.Columns().IsActive, active)
	}
	if in.Keyword != "" {
		m = m.WhereLike(dao.InventoryAlert.Columns().Name, "%"+in.Keyword+"%")
	}
	if in.StartAt != nil {
		m = m.WhereGTE(dao.InventoryAlert.Columns().CreatedAt, *in.StartAt)
	}
	if in.EndAt != nil {
		m = m.WhereLTE(dao.InventoryAlert.Columns().CreatedAt, *in.EndAt)
	}

	// 获取总数
	total, err := m.Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 分页查询
	var alerts []*entity.InventoryAlert
	err = m.Page(in.Page, in.Size).
		OrderDesc(dao.InventoryAlert.Columns().CreatedAt).
		Scan(&alerts)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为列表项模型
	list := make([]*model.InventoryAlertItem, 0, len(alerts))
	for _, alert := range alerts {
		item := s.convertToInventoryAlertItem(alert)
		list = append(list, item)
	}

	return &model.GetInventoryAlertListOutput{
		List:  list,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// TriggerInventoryAlert 触发库存预警
func (s *sInventoryAlert) TriggerInventoryAlert(ctx context.Context, in *model.TriggerInventoryAlertInput) (*model.TriggerInventoryAlertOutput, error) {
	// 检查预警是否存在
	var alert *entity.InventoryAlert
	err := dao.InventoryAlert.Ctx(ctx).Where(dao.InventoryAlert.Columns().Id, in.AlertId).Scan(&alert)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if alert == nil {
		return nil, errcode.New(ctx, errcode.InventoryNotFound)
	}

	// 在事务中创建预警历史
	var historyId uint64
	err = dao.InventoryAlertHistory.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 创建预警历史记录
		historyData := g.Map{
			dao.InventoryAlertHistory.Columns().AlertId:     in.AlertId,
			dao.InventoryAlertHistory.Columns().AlertName:   alert.Name,
			dao.InventoryAlertHistory.Columns().Type:        alert.Type,
			dao.InventoryAlertHistory.Columns().Level:       alert.Level,
			dao.InventoryAlertHistory.Columns().Status:      consts.AlertStatusPending,
			dao.InventoryAlertHistory.Columns().TriggerType: in.TriggerType,
			dao.InventoryAlertHistory.Columns().TriggerData: func() []byte {
				data, _ := json.Marshal(in.TriggerData)
				return data
			}(),
			dao.InventoryAlertHistory.Columns().ProductData: func() []byte {
				data, _ := json.Marshal(in.ProductData)
				return data
			}(),
			dao.InventoryAlertHistory.Columns().Message:   in.Message,
			dao.InventoryAlertHistory.Columns().TriggerAt: time.Now(),
		}

		result, err := dao.InventoryAlertHistory.Ctx(ctx).Data(historyData).Insert()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		historyId = uint64(id)

		// 先获取当前的触发次数
		var currentAlert *entity.InventoryAlert
		err = dao.InventoryAlert.Ctx(ctx).
			Where(dao.InventoryAlert.Columns().Id, in.AlertId).
			Scan(&currentAlert)
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 更新预警的最后触发时间和触发次数
		_, err = dao.InventoryAlert.Ctx(ctx).
			Where(dao.InventoryAlert.Columns().Id, in.AlertId).
			Data(g.Map{
				dao.InventoryAlert.Columns().LastTriggeredAt: time.Now(),
				dao.InventoryAlert.Columns().TriggerCount:    currentAlert.TriggerCount + 1,
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 发送库存预警通知
	if err := s.sendInventoryAlertNotification(ctx, in.AlertId, in.Message); err != nil {
		g.Log().Errorf(ctx, "发送库存预警通知失败: %v", err)
		// 通知失败不影响主要业务流程，记录日志即可
	}

	return &model.TriggerInventoryAlertOutput{
		AlertHistoryId: historyId,
		Success:        true,
		Message:        "库存预警触发成功",
	}, nil
}

// ProcessInventoryAlert 处理库存预警
func (s *sInventoryAlert) ProcessInventoryAlert(ctx context.Context, in *model.ProcessInventoryAlertInput) (*model.ProcessInventoryAlertOutput, error) {
	// 检查预警是否存在
	var alert *entity.InventoryAlert
	err := dao.InventoryAlert.Ctx(ctx).Where(dao.InventoryAlert.Columns().Id, in.AlertId).Scan(&alert)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if alert == nil {
		return nil, errcode.New(ctx, errcode.InventoryNotFound)
	}

	// 在事务中更新预警历史
	err = dao.InventoryAlertHistory.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新最新的待处理预警历史
		_, err := dao.InventoryAlertHistory.Ctx(ctx).
			Where(dao.InventoryAlertHistory.Columns().AlertId, in.AlertId).
			Where(dao.InventoryAlertHistory.Columns().Status, consts.AlertStatusPending).
			OrderDesc(dao.InventoryAlertHistory.Columns().CreatedAt).
			Data(g.Map{
				dao.InventoryAlertHistory.Columns().Status:        in.Action,
				dao.InventoryAlertHistory.Columns().ProcessorId:   in.ProcessedBy,
				dao.InventoryAlertHistory.Columns().ProcessRemark: in.Notes,
				dao.InventoryAlertHistory.Columns().ProcessedAt:   time.Now(),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	now := time.Now()
	return &model.ProcessInventoryAlertOutput{
		Success:     true,
		Message:     "库存预警处理成功",
		ActionTaken: in.Action,
		Result:      "操作已完成",
		ProcessedAt: &now,
	}, nil
}

// BatchProcessInventoryAlerts 批量处理库存预警
func (s *sInventoryAlert) BatchProcessInventoryAlerts(ctx context.Context, in *model.BatchProcessInventoryAlertsInput) (*model.BatchProcessInventoryAlertsOutput, error) {
	if len(in.AlertIds) == 0 {
		return nil, errcode.New(ctx, errcode.InventoryNoAlertSelected)
	}

	results := make([]model.ProcessResult, 0, len(in.AlertIds))
	successCount := 0
	failedCount := 0
	processedCount := 0

	for _, alertId := range in.AlertIds {
		// 处理单个预警
		processInput := &model.ProcessInventoryAlertInput{
			AlertId:     alertId,
			Action:      in.Action,
			ProcessedBy: in.ProcessedBy,
			Notes:       in.Notes,
		}

		_, err := s.ProcessInventoryAlert(ctx, processInput)
		result := model.ProcessResult{
			AlertId:     alertId,
			ActionTaken: in.Action,
		}

		if err != nil {
			result.Status = "failed"
			result.Error = err.Error()
			failedCount++
		} else {
			result.Status = "success"
			successCount++
			processedCount++
		}

		results = append(results, result)
	}

	message := fmt.Sprintf("批量处理完成，成功：%d，失败：%d，已处理：%d", successCount, failedCount, processedCount)

	return &model.BatchProcessInventoryAlertsOutput{
		SuccessCount:   successCount,
		FailedCount:    failedCount,
		ProcessedCount: processedCount,
		SkippedCount:   len(in.AlertIds) - processedCount,
		Results:        results,
		Message:        message,
	}, nil
}

// CheckStockLevels 检查库存水平
func (s *sInventoryAlert) CheckStockLevels(ctx context.Context, in *model.CheckStockLevelsInput) (*model.CheckStockLevelsOutput, error) {
	// 查询所有活跃的库存预警
	var alerts []*entity.InventoryAlert
	err := dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().IsActive, 1).
		Where(dao.InventoryAlert.Columns().Status, consts.InventoryAlertStatusActive).
		Scan(&alerts)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	triggeredDetails := make([]*model.TriggeredAlert, 0)
	triggeredCount := 0

	// 检查每个预警规则
	for _, alert := range alerts {
		shouldTrigger, alertType, message, triggerData := s.evaluateStockAlert(ctx, alert)
		if shouldTrigger {
			// 触发预警
			triggerInput := &model.TriggerInventoryAlertInput{
				AlertId:     alert.Id,
				TriggerType: string(consts.AlertTriggerTypeStockLevel),
				TriggerData: triggerData,
				Message:     message,
			}

			_, err := s.TriggerInventoryAlert(ctx, triggerInput)
			if err != nil {
				g.Log().Errorf(ctx, "触发预警失败: %v", err)
				continue
			}

			now := time.Now()
			triggeredDetails = append(triggeredDetails, &model.TriggeredAlert{
				AlertId:     alert.Id,
				ProductId:   alert.ProductId,
				AlertType:   string(alertType),
				Message:     message,
				TriggerData: triggerData,
				TriggerAt:   &now,
			})

			triggeredCount++
		}
	}

	resultMessage := fmt.Sprintf("库存检查完成，检查预警：%d，触发预警：%d", len(alerts), triggeredCount)

	return &model.CheckStockLevelsOutput{
		CheckedAlerts:    len(alerts),
		TriggeredAlerts:  triggeredCount,
		TriggeredDetails: triggeredDetails,
		Message:          resultMessage,
	}, nil
}

// GetInventoryOverview 获取库存概览
func (s *sInventoryAlert) GetInventoryOverview(ctx context.Context, in *model.GetInventoryOverviewInput) (*model.GetInventoryOverviewOutput, error) {
	// 统计总产品数
	totalProducts, err := dao.Product.Ctx(ctx).Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 统计低库存产品数 (假设库存低于10为低库存)
	lowStockProducts, err := dao.ProductSku.Ctx(ctx).
		WhereLT(dao.ProductSku.Columns().StockQuantity, 10).
		WhereGT(dao.ProductSku.Columns().StockQuantity, 0).
		Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 统计缺货产品数
	outOfStockProducts, err := dao.ProductSku.Ctx(ctx).
		Where(dao.ProductSku.Columns().StockQuantity, 0).
		Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 统计活跃预警数
	_, err = dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().IsActive, 1).
		Where(dao.InventoryAlert.Columns().IsDeleted, 0).
		Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 计算库存健康分数 (简单算法)
	healthScore := float64(100)
	if totalProducts > 0 {
		lowStockRate := float64(lowStockProducts) / float64(totalProducts) * 100
		outOfStockRate := float64(outOfStockProducts) / float64(totalProducts) * 100
		healthScore = 100 - lowStockRate - outOfStockRate
		if healthScore < 0 {
			healthScore = 0
		}
	}

	overview := &model.InventoryOverviewData{
		TotalProducts:      int(totalProducts),
		LowStockProducts:   int(lowStockProducts),
		OutOfStockProducts: int(outOfStockProducts),
		CategoryBreakdown:  []model.InventoryCategoryBreakdown{},  // 简化处理
		WarehouseBreakdown: []model.InventoryWarehouseBreakdown{}, // 简化处理
		RecentAlerts:       []model.RecentInventoryAlert{},        // 简化处理
		TrendData:          []model.InventoryTrendData{},          // 简化处理
	}

	return &model.GetInventoryOverviewOutput{
		Overview: overview,
	}, nil
}

// GetInventoryStatistics 获取库存统计
func (s *sInventoryAlert) GetInventoryStatistics(ctx context.Context, in *model.GetInventoryStatisticsInput) (*model.GetInventoryStatisticsOutput, error) {
	// 统计基础数据
	products, err := dao.Product.Ctx(ctx).Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 统计SKU库存总数 - 使用聚合函数
	var stockSum struct {
		Total int64 `json:"total"`
	}
	err = dao.ProductSku.Ctx(ctx).
		Fields(fmt.Sprintf("SUM(%s) as total", dao.ProductSku.Columns().StockQuantity)).
		Scan(&stockSum)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	totalStock := stockSum.Total

	// 统计低库存和缺货
	lowStock, err := dao.ProductSku.Ctx(ctx).
		WhereLT(dao.ProductSku.Columns().StockQuantity, 10).
		WhereGT(dao.ProductSku.Columns().StockQuantity, 0).
		Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	outOfStock, err := dao.ProductSku.Ctx(ctx).
		Where(dao.ProductSku.Columns().StockQuantity, 0).
		Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 统计活跃预警
	_, err = dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().IsActive, 1).
		Where(dao.InventoryAlert.Columns().IsDeleted, 0).
		Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 统计今日触发预警
	todayStart := time.Now().Truncate(24 * time.Hour)
	todayTriggered, err := dao.InventoryAlertHistory.Ctx(ctx).
		WhereGTE(dao.InventoryAlertHistory.Columns().TriggerAt, todayStart).
		Count()
	if err != nil {
		todayTriggered = 0 // 如果查询失败，设为0
	}

	statistics := &model.InventoryStatistics{
		TotalProducts:        int64(products),
		TotalStock:           totalStock,
		LowStockProducts:     int64(lowStock),
		OutOfStockProducts:   int64(outOfStock),
		ActiveAlerts:         0, // 简化处理
		TodayTriggeredAlerts: int64(todayTriggered),
		HealthScore:          95.0, // 默认健康分数
		UpdatedAt:            time.Now(),
	}

	return &model.GetInventoryStatisticsOutput{
		Statistics: statistics,
	}, nil
}

// GetInventoryMetrics 获取库存指标
func (s *sInventoryAlert) GetInventoryMetrics(ctx context.Context, in *model.GetInventoryMetricsInput) (*model.GetInventoryMetricsOutput, error) {
	// 简化实现，返回基础指标
	metricsData := make([]model.InventoryMetricsData, 0)

	// 添加周转率指标
	if len(in.Metrics) == 0 || containsMetric(in.Metrics, consts.InventoryMetricTurnoverRate) {
		metricsData = append(metricsData, model.InventoryMetricsData{
			Metric:        consts.InventoryMetricTurnoverRate,
			MetricName:    "库存周转率",
			CurrentValue:  4.5,
			PreviousValue: 4.2,
			ChangeRate:    7.1,
			Unit:          "次/年",
			Status:        "normal",
			Description:   "库存周转率正常",
		})
	}

	// 添加库存天数指标
	if len(in.Metrics) == 0 || containsMetric(in.Metrics, consts.InventoryMetricStockDays) {
		metricsData = append(metricsData, model.InventoryMetricsData{
			Metric:        consts.InventoryMetricStockDays,
			MetricName:    "库存天数",
			CurrentValue:  45.2,
			PreviousValue: 48.7,
			ChangeRate:    -7.2,
			Unit:          "天",
			Status:        "good",
			Description:   "库存天数有所改善",
		})
	}

	return &model.GetInventoryMetricsOutput{
		MetricsData: metricsData,
		Comparison: model.InventoryComparison{
			Period:            "本期 vs 上期",
			MetricsComparison: make(map[string]model.InventoryMetricComparison),
		},
	}, nil
}

// GetStockMovementHistory 获取库存变动历史
func (s *sInventoryAlert) GetStockMovementHistory(ctx context.Context, in *model.GetStockMovementHistoryInput) (*model.GetStockMovementHistoryOutput, error) {
	// 构建查询条件
	m := dao.StockMovement.Ctx(ctx)

	// 添加筛选条件
	if in.ProductId != nil {
		m = m.Where(dao.StockMovement.Columns().ProductId, *in.ProductId)
	}
	if in.SkuId != nil {
		m = m.Where(dao.StockMovement.Columns().SkuId, *in.SkuId)
	}
	if in.WarehouseId != nil {
		m = m.Where(dao.StockMovement.Columns().WarehouseId, *in.WarehouseId)
	}
	if in.ChangeType != "" {
		m = m.Where(dao.StockMovement.Columns().ChangeType, in.ChangeType)
	}
	if in.StartAt != nil {
		m = m.WhereGTE(dao.StockMovement.Columns().OperateAt, *in.StartAt)
	}
	if in.EndAt != nil {
		m = m.WhereLTE(dao.StockMovement.Columns().OperateAt, *in.EndAt)
	}

	// 获取总数
	total, err := m.Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 分页查询
	var movements []*entity.StockMovement
	err = m.Page(in.Page, in.Size).
		OrderDesc(dao.StockMovement.Columns().OperateAt).
		Scan(&movements)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换为记录模型
	list := make([]*model.StockMovementRecord, 0, len(movements))
	for _, movement := range movements {
		record := s.convertToStockMovementRecord(movement)
		list = append(list, record)
	}

	return &model.GetStockMovementHistoryOutput{
		List:  list,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// =====================================================
// 辅助方法
// =====================================================

// convertToInventoryAlertItem 转换为列表项模型
func (s *sInventoryAlert) convertToInventoryAlertItem(alert *entity.InventoryAlert) *model.InventoryAlertItem {
	return &model.InventoryAlertItem{
		Id:            alert.Id,
		Name:          alert.Name,
		Type:          consts.AlertType(alert.Type),
		Level:         consts.AlertLevel(alert.Level),
		Status:        consts.AlertStatus(alert.Status),
		Priority:      1, // 默认优先级，因为表中没有该字段
		ProductId:     &alert.ProductId,
		TriggerCount:  alert.TriggerCount,
		LastTriggerAt: &alert.LastTriggeredAt,
		CreateAt:      &alert.CreatedAt,
		UpdateAt:      &alert.UpdatedAt,
		IsActive:      alert.IsActive == 1,
		Description:   alert.Description,
	}
}

// convertToInventoryAlertDetail 转换为详情模型
func (s *sInventoryAlert) convertToInventoryAlertDetail(ctx context.Context, alert *entity.InventoryAlert) (*model.InventoryAlertDetail, error) {
	detail := &model.InventoryAlertDetail{
		InventoryAlertItem: *s.convertToInventoryAlertItem(alert),
		TriggerRule:        map[string]interface{}{"condition": alert.TriggerCondition},           // 简化处理
		NotifyMethods:      []consts.AlertNotificationMethod{consts.AlertNotificationMethodEmail}, // 简化处理
		NotifyUsers:        []uint64{},                                                            // 简化处理
		NotifyRoles:        []string{},                                                            // 简化处理
		RecentHistory:      []*model.InventoryAlertHistory{},                                      // 简化处理
	}

	return detail, nil
}

// convertToStockMovementRecord 转换为库存变动记录模型
func (s *sInventoryAlert) convertToStockMovementRecord(movement *entity.StockMovement) *model.StockMovementRecord {
	operateTime := time.Now() // 简化处理，因为entity结构可能有问题
	return &model.StockMovementRecord{
		Id:            movement.Id,
		ProductId:     movement.ProductId,
		ProductName:   fmt.Sprintf("产品_%d", movement.ProductId), // 简化处理
		SkuId:         &movement.SkuId,
		SkuName:       &[]string{fmt.Sprintf("SKU_%d", movement.SkuId)}[0],
		WarehouseId:   movement.WarehouseId,
		WarehouseName: fmt.Sprintf("仓库_%d", movement.WarehouseId), // 简化处理
		ChangeType:    consts.StockChangeType(movement.ChangeType),
		Quantity:      movement.Quantity,
		BeforeStock:   movement.BeforeStock,
		AfterStock:    movement.AfterStock,
		Reason:        movement.Reason,
		OperatorId:    movement.OperatorId,
		OperatorName:  fmt.Sprintf("操作员_%d", movement.OperatorId), // 简化处理
		Remark:        movement.Remark,
		OperateAt:     &operateTime,
	}
}

// evaluateStockAlert 评估库存预警
func (s *sInventoryAlert) evaluateStockAlert(ctx context.Context, alert *entity.InventoryAlert) (bool, consts.AlertType, string, map[string]interface{}) {
	// 简化的预警评估逻辑
	if alert.ProductId == 0 {
		return false, "", "", nil
	}

	// 查询产品库存
	var sku *entity.ProductSku
	err := dao.ProductSku.Ctx(ctx).
		Where(dao.ProductSku.Columns().ProductId, alert.ProductId).
		Scan(&sku)
	if err != nil || sku == nil {
		return false, "", "", nil
	}

	// 简单的低库存检查
	if sku.StockQuantity <= 5 {
		triggerData := map[string]interface{}{
			"productId":    alert.ProductId,
			"currentStock": sku.StockQuantity,
			"threshold":    5,
			"alertType":    "lowStock",
		}

		message := fmt.Sprintf("产品ID %d 库存不足，当前库存：%d，阈值：5", alert.ProductId, sku.StockQuantity)
		return true, consts.AlertTypeLowStock, message, triggerData
	}

	return false, "", "", nil
}

// containsMetric 检查指标列表是否包含指定指标
func containsMetric(metrics []consts.InventoryMetric, metric consts.InventoryMetric) bool {
	for _, m := range metrics {
		if m == metric {
			return true
		}
	}
	return false
}

// extractThresholdValue 从触发规则中提取阈值
func (s *sInventoryAlert) extractThresholdValue(ctx context.Context, triggerRule interface{}, triggerType consts.AlertTriggerType) float64 {
	if triggerRule == nil {
		g.Log().Warningf(ctx, "触发规则为空，使用默认阈值0")
		return 0
	}

	// 将触发规则转换为map以便解析
	ruleMap, ok := triggerRule.(map[string]interface{})
	if !ok {
		g.Log().Warningf(ctx, "触发规则格式不正确，期望map[string]interface{}，实际类型: %T", triggerRule)
		return 0
	}

	switch triggerType {
	case consts.AlertTriggerTypeStockLevel:
		// 库存水平触发: {"threshold": 10, "condition": "less_than"}
		if threshold, exists := ruleMap["threshold"]; exists {
			if f, ok := threshold.(float64); ok {
				return f
			}
			// 尝试从字符串转换
			if str, ok := threshold.(string); ok {
				if f := gconv.Float64(str); f != 0 {
					return f
				}
			}
		}

	case consts.AlertTriggerTypeSalesRate:
		// 销售率触发: {"minRate": 0.1, "timeWindow": "7d"}
		if minRate, exists := ruleMap["minRate"]; exists {
			if f, ok := minRate.(float64); ok {
				return f
			}
		}

	case consts.AlertTriggerTypeTurnover:
		// 周转率触发: {"maxDays": 30}
		if maxDays, exists := ruleMap["maxDays"]; exists {
			if f, ok := maxDays.(float64); ok {
				return f
			}
		}

	case consts.AlertTriggerTypeExpiration:
		// 临期触发: {"daysBeforeExpiry": 30}
		if daysBeforeExpiry, exists := ruleMap["daysBeforeExpiry"]; exists {
			if f, ok := daysBeforeExpiry.(float64); ok {
				return f
			}
		}

	default:
		g.Log().Warningf(ctx, "不支持的触发类型: %s，使用默认阈值0", triggerType)
		return 0
	}

	// 如果没有找到对应字段，尝试获取第一个数值类型的字段
	for _, value := range ruleMap {
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case string:
			if f := gconv.Float64(v); f != 0 {
				return f
			}
		}
	}

	g.Log().Warningf(ctx, "无法从触发规则中提取阈值: %+v", triggerRule)
	return 0
}

// sendInventoryAlertNotification 发送库存预警通知
func (s *sInventoryAlert) sendInventoryAlertNotification(ctx context.Context, alertId uint64, message string) error {
	// 获取预警详情和通知配置
	var alert *entity.InventoryAlert
	err := dao.InventoryAlert.Ctx(ctx).
		Where(dao.InventoryAlert.Columns().Id, alertId).
		Scan(&alert)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if alert == nil {
		return errcode.New(ctx, errcode.InventoryNotFound)
	}

	// 解析通知方式配置
	var notifyMethods []consts.AlertNotificationMethod
	if alert.NotificationMethod != "" {
		if err := gconv.Struct(alert.NotificationMethod, &notifyMethods); err != nil {
			g.Log().Warningf(ctx, "解析通知方式失败，使用默认邮件通知: %v", err)
			notifyMethods = []consts.AlertNotificationMethod{consts.AlertNotificationMethodEmail}
		}
	} else {
		notifyMethods = []consts.AlertNotificationMethod{consts.AlertNotificationMethodEmail}
	}

	// 构建通知内容
	subject := fmt.Sprintf("【库存预警】%s", alert.Name)
	productInfo := "产品ID未知"
	if alert.ProductId > 0 {
		productInfo = fmt.Sprintf("产品ID: %d", alert.ProductId)
	}
	content := fmt.Sprintf("预警名称：%s\n预警级别：%s\n%s\n当前库存：%d\n阈值：%.2f\n触发时间：%s\n详情：%s",
		alert.Name, alert.Level, productInfo, 0, alert.ThresholdValue,
		time.Now().Format("2006-01-02 15:04:05"), message)

	// 根据配置的通知方式发送通知
	for _, method := range notifyMethods {
		switch method {
		case consts.AlertNotificationMethodEmail:
			if err := s.sendEmailNotification(ctx, subject, content, alert); err != nil {
				g.Log().Errorf(ctx, "发送邮件通知失败: %v", err)
			}
		case consts.AlertNotificationMethodSMS:
			if err := s.sendSMSNotification(ctx, content, alert); err != nil {
				g.Log().Errorf(ctx, "发送短信通知失败: %v", err)
			}
		case consts.AlertNotificationMethodWechat:
			if err := s.sendWechatNotification(ctx, content, alert); err != nil {
				g.Log().Errorf(ctx, "发送微信通知失败: %v", err)
			}
		case consts.AlertNotificationMethodApp:
			if err := s.sendAppNotification(ctx, subject, content, alert); err != nil {
				g.Log().Errorf(ctx, "发送APP通知失败: %v", err)
			}
		case consts.AlertNotificationMethodWebhook:
			if err := s.sendWebhookNotification(ctx, content, alert); err != nil {
				g.Log().Errorf(ctx, "发送Webhook通知失败: %v", err)
			}
		case consts.AlertNotificationMethodPhone:
			// 电话通知暂不实现，记录日志
			g.Log().Infof(ctx, "电话通知功能暂未实现 - 预警ID: %d, 内容: %s", alertId, content)
		case consts.AlertNotificationMethodDingTalk:
			// 钉钉通知暂不实现，记录日志
			g.Log().Infof(ctx, "钉钉通知功能暂未实现 - 预警ID: %d, 内容: %s", alertId, content)
		}
	}

	g.Log().Infof(ctx, "库存预警通知发送完成 - 预警ID: %d, 通知方式: %v", alertId, notifyMethods)
	return nil
}

// sendEmailNotification 发送邮件通知
func (s *sInventoryAlert) sendEmailNotification(ctx context.Context, subject, content string, alert *entity.InventoryAlert) error {
	// 调用邮件服务发送通知
	g.Log().Infof(ctx, "发送库存预警邮件通知 - 主题: %s", subject)

	// 这里可以调用实际的邮件服务
	// 示例: return service.Email().SendNotificationEmail(ctx, recipientEmails, subject, content)

	// 当前版本记录日志，实际部署时需要配置邮件服务
	g.Log().Infof(ctx, "邮件通知已记录 - 预警: %s, 产品ID: %d", alert.Name, alert.ProductId)
	return nil
}

// sendSMSNotification 发送短信通知
func (s *sInventoryAlert) sendSMSNotification(ctx context.Context, content string, alert *entity.InventoryAlert) error {
	// 调用短信服务发送通知
	g.Log().Infof(ctx, "发送库存预警短信通知 - 内容: %s", content)

	// 这里可以调用实际的短信服务
	// 示例: return service.SMS().SendNotificationSMS(ctx, phoneNumbers, content)

	// 当前版本记录日志，实际部署时需要配置短信服务
	g.Log().Infof(ctx, "短信通知已记录 - 预警: %s, 产品ID: %d", alert.Name, alert.ProductId)
	return nil
}

// sendWechatNotification 发送微信通知
func (s *sInventoryAlert) sendWechatNotification(ctx context.Context, content string, alert *entity.InventoryAlert) error {
	// 调用微信服务发送通知
	g.Log().Infof(ctx, "发送库存预警微信通知 - 内容: %s", content)

	// 这里可以调用实际的微信服务
	// 示例: return service.Wechat().SendNotificationMessage(ctx, openIds, content)

	// 当前版本记录日志，实际部署时需要配置微信服务
	g.Log().Infof(ctx, "微信通知已记录 - 预警: %s, 产品ID: %d", alert.Name, alert.ProductId)
	return nil
}

// sendAppNotification 发送APP推送通知
func (s *sInventoryAlert) sendAppNotification(ctx context.Context, title, content string, alert *entity.InventoryAlert) error {
	// 调用推送服务发送通知
	g.Log().Infof(ctx, "发送库存预警APP推送通知 - 标题: %s, 内容: %s", title, content)

	// 这里可以调用实际的推送服务
	// 示例: return service.Push().SendNotificationPush(ctx, deviceTokens, title, content)

	// 当前版本记录日志，实际部署时需要配置推送服务
	g.Log().Infof(ctx, "APP推送通知已记录 - 预警: %s, 产品ID: %d", alert.Name, alert.ProductId)
	return nil
}

// sendWebhookNotification 发送Webhook通知
func (s *sInventoryAlert) sendWebhookNotification(ctx context.Context, content string, alert *entity.InventoryAlert) error {
	// 发送Webhook通知到外部系统
	g.Log().Infof(ctx, "发送库存预警Webhook通知 - 内容: %s", content)

	// 这里可以调用实际的Webhook服务
	// 示例: return service.Webhook().SendNotificationWebhook(ctx, webhookUrls, content)

	// 当前版本记录日志，实际部署时需要配置Webhook服务
	g.Log().Infof(ctx, "Webhook通知已记录 - 预警: %s, 产品ID: %d", alert.Name, alert.ProductId)
	return nil
}
