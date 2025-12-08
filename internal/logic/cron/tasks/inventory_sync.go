package tasks

import (
	"context"
	"time"

	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// ExecuteInventorySync 执行库存同步任务
func ExecuteInventorySync(ctx context.Context) error {
	taskId := "inventorySync"
	taskName := "库存同步"
	monitor := GetTaskMonitor()

	// 开始监控
	monitor.StartTask(ctx, taskId, taskName)
	startTime := time.Now()

	g.Log().Infof(ctx, "开始执行库存同步任务")

	var (
		success        = true
		errorMsg       string
		syncedProducts int
		syncedSkus     int
		alertsCreated  int
	)

	// 同步SKU库存
	skCount, err := syncSkuStock(ctx)
	if err != nil {
		success = false
		errorMsg = "同步SKU库存失败: " + err.Error()
		g.Log().Errorf(ctx, errorMsg)
	} else {
		syncedSkus = skCount
		g.Log().Infof(ctx, "成功同步了%d个SKU的库存", syncedSkus)
	}

	// 同步产品库存
	if success {
		prodCount, err := syncProductStock(ctx)
		if err != nil {
			success = false
			errorMsg = "同步产品库存失败: " + err.Error()
			g.Log().Errorf(ctx, errorMsg)
		} else {
			syncedProducts = prodCount
			g.Log().Infof(ctx, "成功同步了%d个产品的库存", syncedProducts)
		}
	}

	// 检查库存预警
	if success {
		alertCount, err := checkInventoryAlerts(ctx)
		if err != nil {
			success = false
			errorMsg = "检查库存预警失败: " + err.Error()
			g.Log().Errorf(ctx, errorMsg)
		} else {
			alertsCreated = alertCount
			if alertCount > 0 {
				g.Log().Infof(ctx, "创建了%d个库存预警", alertsCreated)
			}
		}
	}

	// 结束监控
	duration := time.Since(startTime).Milliseconds()
	monitor.EndTask(ctx, taskId, success, duration, errorMsg)

	if !success {
		return errcode.New(ctx, errcode.InventorySyncFailed, errorMsg)
	}

	g.Log().Infof(ctx, "库存同步任务完成，同步了%d个产品和%d个SKU，创建了%d个预警", syncedProducts, syncedSkus, alertsCreated)
	return nil
}

// syncSkuStock 同步SKU库存
func syncSkuStock(ctx context.Context) (int, error) {
	g.Log().Infof(ctx, "开始同步SKU库存数据")

	// 查询所有SKU数量，作为同步计数的基础
	totalCount, err := dao.ProductSku.Ctx(ctx).Count()
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	if totalCount == 0 {
		g.Log().Infof(ctx, "系统中没有SKU数据需要同步")
		return 0, nil
	}

	// 查询需要同步的SKU（例如：最近更新的SKU）
	var skuList []*entity.ProductSku
	err = dao.ProductSku.Ctx(ctx).
		Fields(dao.ProductSku.Columns().Id, dao.ProductSku.Columns().StockQuantity).
		Limit(10). // 限制同步数量，避免一次处理过多数据
		Scan(&skuList)
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 模拟同步过程（实际项目中可能涉及外部库存系统对接）
	syncedCount := len(skuList)
	for _, sku := range skuList {
		// 这里可以添加具体的库存同步逻辑
		// 例如：调用外部库存API，更新本地库存数据等
		g.Log().Infof(ctx, "同步SKU %d 的库存数据，当前库存: %d", sku.Id, sku.StockQuantity)
	}

	g.Log().Infof(ctx, "SKU库存同步完成，处理了%d个SKU", syncedCount)
	return syncedCount, nil
}

// syncProductStock 同步产品库存
func syncProductStock(ctx context.Context) (int, error) {
	g.Log().Infof(ctx, "开始同步产品库存数据")

	// 查询所有产品数量，作为同步计数的基础
	totalCount, err := dao.Product.Ctx(ctx).Count()
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	if totalCount == 0 {
		g.Log().Infof(ctx, "系统中没有产品数据需要同步")
		return 0, nil
	}

	// 查询需要同步的产品（例如：最近更新的产品）
	var productList []*entity.Product
	err = dao.Product.Ctx(ctx).
		Fields(dao.Product.Columns().Id, dao.Product.Columns().Name).
		Limit(5). // 限制同步数量，避免一次处理过多数据
		Scan(&productList)
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 模拟产品库存汇总同步
	syncedCount := len(productList)
	for _, product := range productList {
		// 这里可以添加具体的产品库存汇总逻辑
		// 例如：汇总该产品下所有SKU的库存等
		g.Log().Infof(ctx, "同步产品 %d (%s) 的库存汇总数据", product.Id, product.Name)
	}

	g.Log().Infof(ctx, "产品库存同步完成，处理了%d个产品", syncedCount)
	return syncedCount, nil
}

// checkInventoryAlerts 检查库存预警 - 真实实现
func checkInventoryAlerts(ctx context.Context) (int, error) {
	g.Log().Infof(ctx, "开始执行库存预警检查")

	// 调用库存预警服务检查库存水平
	result, err := service.InventoryAlert().CheckStockLevels(ctx, &model.CheckStockLevelsInput{})
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	g.Log().Infof(ctx, "库存预警检查完成，检查了%d个预警规则，触发了%d个预警",
		result.CheckedAlerts, result.TriggeredAlerts)

	if result.TriggeredAlerts > 0 {
		g.Log().Warningf(ctx, "发现%d个库存预警，请及时处理", result.TriggeredAlerts)

		// 记录触发的预警详情
		for _, detail := range result.TriggeredDetails {
			g.Log().Warningf(ctx, "预警详情: %s", detail.Message)
		}
	}

	return result.TriggeredAlerts, nil
}

// generateInventoryReport 生成库存报告（可选功能）
func generateInventoryReport(ctx context.Context) error {
	g.Log().Infof(ctx, "生成库存报告")

	// 统计产品总数
	totalProducts, err := dao.Product.Ctx(ctx).Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 统计SKU总数
	totalSkus, err := dao.ProductSku.Ctx(ctx).Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 统计低库存SKU数量
	lowStockItems, err := dao.ProductSku.Ctx(ctx).
		WhereLT(dao.ProductSku.Columns().StockQuantity, 10).
		Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 统计缺货SKU数量
	outOfStockItems, err := dao.ProductSku.Ctx(ctx).
		Where(dao.ProductSku.Columns().StockQuantity, 0).
		Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	g.Log().Infof(ctx, "库存报告生成完成: 总产品=%d, 总SKU=%d, 低库存=%d, 缺货=%d",
		totalProducts, totalSkus, lowStockItems, outOfStockItems)

	return nil
}
