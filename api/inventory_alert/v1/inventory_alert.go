package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"goframe-template-single/internal/consts"
)

// CreateInventoryAlert 创建库存预警
type CreateInventoryAlertReq struct {
	g.Meta        `method:"POST" path:"/inventory_alert/v1/alerts" summary:"创建库存预警" tags:"库存预警"`
	Name          string                           `json:"name" dc:"预警名称" v:"required|length:1,100"`
	Type          consts.AlertType                 `json:"type" dc:"预警类型" v:"required|in:low_stock,out_of_stock,over_stock,expiry_stock,abnormal,safety_stock,sales_decline"`
	Level         consts.AlertLevel                `json:"level" dc:"预警级别" v:"required|in:info,warning,error,critical"`
	Description   string                           `json:"description" dc:"预警描述"`
	ProductId     *uint64                          `json:"productId" dc:"商品ID"`
	SkuId         *uint64                          `json:"skuId" dc:"SKU ID"`
	WarehouseId   *uint64                          `json:"warehouseId" dc:"仓库ID"`
	TriggerType   consts.AlertTriggerType          `json:"triggerType" dc:"触发条件" v:"required|in:stock_level,sales_rate,turnover,expiration,abnormal,manual,scheduled"`
	TriggerRule   interface{}                      `json:"triggerRule" dc:"触发规则" v:"required"`
	NotifyMethods []consts.AlertNotificationMethod `json:"notifyMethods" dc:"通知方式"`
	NotifyUsers   []uint64                         `json:"notifyUsers" dc:"通知用户ID列表"`
	NotifyRoles   []string                         `json:"notifyRoles" dc:"通知角色列表"`
	IsActive      bool                             `json:"isActive" dc:"是否启用" v:"default:true"`
}

type CreateInventoryAlertRes struct {
	AlertId uint64 `json:"alertId" dc:"预警ID"`
	Success bool   `json:"success" dc:"创建是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// UpdateInventoryAlert 更新库存预警
type UpdateInventoryAlertReq struct {
	g.Meta        `method:"PUT" path:"/inventory_alert/v1/alerts/{id}" summary:"更新库存预警" tags:"库存预警"`
	Id            uint64                           `json:"id" dc:"预警ID" in:"path" v:"required"`
	Name          *string                          `json:"name" dc:"预警名称"`
	Level         *consts.AlertLevel               `json:"level" dc:"预警级别"`
	Description   *string                          `json:"description" dc:"预警描述"`
	TriggerRule   *interface{}                     `json:"triggerRule" dc:"触发规则"`
	NotifyMethods []consts.AlertNotificationMethod `json:"notifyMethods" dc:"通知方式"`
	NotifyUsers   []uint64                         `json:"notifyUsers" dc:"通知用户ID列表"`
	NotifyRoles   []string                         `json:"notifyRoles" dc:"通知角色列表"`
	IsActive      *bool                            `json:"isActive" dc:"是否启用"`
}

type UpdateInventoryAlertRes struct {
	Success bool   `json:"success" dc:"更新是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// DeleteInventoryAlert 删除库存预警
type DeleteInventoryAlertReq struct {
	g.Meta `method:"DELETE" path:"/inventory_alert/v1/alerts/{id}" summary:"删除库存预警" tags:"库存预警"`
	Id     uint64 `json:"id" dc:"预警ID" in:"path" v:"required"`
}

type DeleteInventoryAlertRes struct {
	Success bool   `json:"success" dc:"删除是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// GetInventoryAlert 获取库存预警详情
type GetInventoryAlertReq struct {
	g.Meta `method:"GET" path:"/inventory_alert/v1/alerts/{id}" summary:"获取库存预警详情" tags:"库存预警"`
	Id     uint64 `json:"id" dc:"预警ID" in:"path" v:"required"`
}

type GetInventoryAlertRes struct {
	Alert *InventoryAlertDetail `json:"alert" dc:"预警详情"`
}

// GetInventoryAlertList 获取库存预警列表
type GetInventoryAlertListReq struct {
	g.Meta      `method:"GET" path:"/inventory_alert/v1/alerts" summary:"获取库存预警列表" tags:"库存预警"`
	Page        int                `json:"page" dc:"页码" in:"query" v:"required|gt:0"`
	Size        int                `json:"size" dc:"每页数量" in:"query" v:"required|gt:0|le:100"`
	Type        consts.AlertType   `json:"type" dc:"预警类型筛选" in:"query"`
	Level       consts.AlertLevel  `json:"level" dc:"预警级别筛选" in:"query"`
	Status      consts.AlertStatus `json:"status" dc:"状态筛选" in:"query"`
	ProductId   *uint64            `json:"productId" dc:"商品ID筛选" in:"query"`
	CategoryId  *uint64            `json:"categoryId" dc:"分类ID筛选" in:"query"`
	WarehouseId *uint64            `json:"warehouseId" dc:"仓库ID筛选" in:"query"`
	IsActive    *bool              `json:"isActive" dc:"是否启用筛选" in:"query"`
	StartAt     *time.Time         `json:"startAt" dc:"开始时间" in:"query"`
	EndAt       *time.Time         `json:"endAt" dc:"结束时间" in:"query"`
	Keyword     string             `json:"keyword" dc:"关键词搜索" in:"query"`
}

type GetInventoryAlertListRes struct {
	List  []*InventoryAlertItem `json:"list" dc:"库存预警列表"`
	Total int                   `json:"total" dc:"总数"`
	Page  int                   `json:"page" dc:"当前页"`
	Size  int                   `json:"size" dc:"每页数量"`
}

// TriggerInventoryAlert 手动触发库存预警
type TriggerInventoryAlertReq struct {
	g.Meta      `method:"POST" path:"/inventory_alert/v1/alerts/trigger" summary:"手动触发库存预警" tags:"库存预警"`
	AlertId     uint64      `json:"alertId" dc:"预警ID" v:"required"`
	TriggerType string      `json:"triggerType" dc:"触发类型" v:"required|in:stock_level,sales_rate,turnover,expiration,abnormal,manual,scheduled"`
	TriggerData interface{} `json:"triggerData" dc:"触发数据" v:"required"`
	ProductData interface{} `json:"productData" dc:"产品数据"`
	Message     string      `json:"message" dc:"预警消息" v:"required|length:1,500"`
}

type TriggerInventoryAlertRes struct {
	AlertHistoryId uint64 `json:"alertHistoryId" dc:"预警历史ID"`
	Success        bool   `json:"success" dc:"触发是否成功"`
	Message        string `json:"message" dc:"处理消息"`
}

// ProcessInventoryAlert 处理库存预警
type ProcessInventoryAlertReq struct {
	g.Meta      `method:"POST" path:"/inventory_alert/v1/alerts/{id}/process" summary:"处理库存预警" tags:"库存预警"`
	Id          uint64 `json:"id" dc:"预警ID" in:"path" v:"required"`
	Action      string `json:"action" dc:"处理动作" v:"required|in:acknowledge,resolve,ignore"`
	ProcessedBy uint64 `json:"processedBy" dc:"处理人ID"`
	Notes       string `json:"notes" dc:"处理备注"`
}

type ProcessInventoryAlertRes struct {
	Success     bool       `json:"success" dc:"处理是否成功"`
	Message     string     `json:"message" dc:"处理消息"`
	ActionTaken string     `json:"actionTaken" dc:"采取的动作"`
	Result      string     `json:"result" dc:"处理结果"`
	ProcessedAt *time.Time `json:"processedAt" dc:"处理时间"`
}

// BatchProcessInventoryAlerts 批量处理库存预警
type BatchProcessInventoryAlertsReq struct {
	g.Meta      `method:"POST" path:"/inventory_alert/v1/alerts/batch-process" summary:"批量处理库存预警" tags:"库存预警"`
	AlertIds    []uint64 `json:"alertIds" dc:"预警ID列表" v:"required"`
	Action      string   `json:"action" dc:"处理动作" v:"required|in:acknowledge,resolve,ignore"`
	ProcessedBy uint64   `json:"processedBy" dc:"处理人ID"`
	Notes       string   `json:"notes" dc:"处理备注"`
}

type BatchProcessInventoryAlertsRes struct {
	SuccessCount   int             `json:"successCount" dc:"成功处理数量"`
	FailedCount    int             `json:"failedCount" dc:"失败数量"`
	ProcessedCount int             `json:"processedCount" dc:"已处理数量"`
	SkippedCount   int             `json:"skippedCount" dc:"跳过数量"`
	Results        []ProcessResult `json:"results" dc:"处理结果"`
	Message        string          `json:"message" dc:"批量处理结果消息"`
}

// CheckStockLevels 检查库存水平
type CheckStockLevelsReq struct {
	g.Meta    `method:"POST" path:"/inventory_alert/v1/stock/check" summary:"检查库存水平" tags:"库存预警"`
	ProductId uint64 `json:"productId" dc:"指定产品ID，不填则检查所有产品"`
}

type CheckStockLevelsRes struct {
	CheckedAlerts    int               `json:"checkedAlerts" dc:"检查的预警数量"`
	TriggeredAlerts  int               `json:"triggeredAlerts" dc:"触发的预警数量"`
	TriggeredDetails []*TriggeredAlert `json:"triggeredDetails" dc:"触发的预警详情"`
	Message          string            `json:"message" dc:"处理结果消息"`
}

// GetInventoryOverview 获取库存概览
type GetInventoryOverviewReq struct {
	g.Meta      `method:"GET" path:"/inventory_alert/v1/overview" summary:"获取库存概览" tags:"库存预警"`
	WarehouseId *uint64    `json:"warehouseId" dc:"仓库ID筛选" in:"query"`
	CategoryId  *uint64    `json:"categoryId" dc:"分类ID筛选" in:"query"`
	SupplierId  *uint64    `json:"supplierId" dc:"供应商ID筛选" in:"query"`
	AsOfDate    *time.Time `json:"asOfDate" dc:"截至日期" in:"query"`
}

type GetInventoryOverviewRes struct {
	Overview *InventoryOverviewData `json:"overview" dc:"库存概览数据"`
}

// GetInventoryStatistics 获取库存统计
type GetInventoryStatisticsReq struct {
	g.Meta      `method:"GET" path:"/inventory_alert/v1/statistics" summary:"获取库存统计" tags:"库存预警"`
	WarehouseId *uint64 `json:"warehouseId" dc:"仓库ID筛选" in:"query"`
	CategoryId  *uint64 `json:"categoryId" dc:"分类ID筛选" in:"query"`
}

type GetInventoryStatisticsRes struct {
	Statistics *InventoryStatistics `json:"statistics" dc:"库存统计信息"`
}

// GetInventoryMetrics 获取库存指标
type GetInventoryMetricsReq struct {
	g.Meta        `method:"GET" path:"/inventory_alert/v1/metrics" summary:"获取库存指标" tags:"库存预警"`
	Metrics       []consts.InventoryMetric       `json:"metrics" dc:"指标列表" in:"query" v:"required"`
	ProductId     *uint64                        `json:"productId" dc:"商品ID筛选" in:"query"`
	CategoryId    *uint64                        `json:"categoryId" dc:"分类ID筛选" in:"query"`
	WarehouseId   *uint64                        `json:"warehouseId" dc:"仓库ID筛选" in:"query"`
	SupplierId    *uint64                        `json:"supplierId" dc:"供应商ID筛选" in:"query"`
	Period        consts.InventoryAnalysisPeriod `json:"period" dc:"分析周期" in:"query" v:"required|in:daily,weekly,monthly,quarterly,yearly"`
	StartAt       *time.Time                     `json:"startAt" dc:"开始时间" in:"query"`
	EndAt         *time.Time                     `json:"endAt" dc:"结束时间" in:"query"`
	ComparePeriod consts.InventoryAnalysisPeriod `json:"comparePeriod" dc:"对比周期" in:"query"`
}

type GetInventoryMetricsRes struct {
	MetricsData []InventoryMetricsData `json:"metricsData" dc:"指标数据"`
	Comparison  InventoryComparison    `json:"comparison" dc:"对比数据"`
}

// GetStockMovementHistory 获取库存变动历史
type GetStockMovementHistoryReq struct {
	g.Meta      `method:"GET" path:"/inventory_alert/v1/stock/movements" summary:"获取库存变动历史" tags:"库存预警"`
	Page        int                    `json:"page" dc:"页码" in:"query" v:"required|gt:0"`
	Size        int                    `json:"size" dc:"每页数量" in:"query" v:"required|gt:0|le:100"`
	ProductId   *uint64                `json:"productId" dc:"商品ID筛选" in:"query"`
	SkuId       *uint64                `json:"skuId" dc:"SKU ID筛选" in:"query"`
	WarehouseId *uint64                `json:"warehouseId" dc:"仓库ID筛选" in:"query"`
	ChangeType  consts.StockChangeType `json:"changeType" dc:"变动类型筛选" in:"query"`
	Reason      *string                `json:"reason" dc:"变动原因筛选" in:"query"`
	OperatorId  *uint64                `json:"operatorId" dc:"操作人ID筛选" in:"query"`
	StartAt     *time.Time             `json:"startAt" dc:"开始时间" in:"query"`
	EndAt       *time.Time             `json:"endAt" dc:"结束时间" in:"query"`
}

type GetStockMovementHistoryRes struct {
	List  []*StockMovementRecord `json:"list" dc:"库存变动记录列表"`
	Total int                    `json:"total" dc:"总数"`
	Page  int                    `json:"page" dc:"当前页"`
	Size  int                    `json:"size" dc:"每页数量"`
}

// =====================================================
// 辅助结构体
// =====================================================

// InventoryAlertItem 库存预警项
type InventoryAlertItem struct {
	Id            uint64                  `json:"id" dc:"预警ID"`
	Name          string                  `json:"name" dc:"预警名称"`
	Type          consts.AlertType        `json:"type" dc:"预警类型"`
	Level         consts.AlertLevel       `json:"level" dc:"预警级别"`
	Status        consts.AlertStatus      `json:"status" dc:"状态"`
	Priority      int                     `json:"priority" dc:"优先级"`
	ProductId     *uint64                 `json:"productId" dc:"商品ID"`
	ProductName   *string                 `json:"productName" dc:"商品名称"`
	CategoryId    *uint64                 `json:"categoryId" dc:"分类ID"`
	CategoryName  *string                 `json:"categoryName" dc:"分类名称"`
	SkuId         *uint64                 `json:"skuId" dc:"SKU ID"`
	SkuName       *string                 `json:"skuName" dc:"SKU 名称"`
	WarehouseId   *uint64                 `json:"warehouseId" dc:"仓库ID"`
	WarehouseName *string                 `json:"warehouseName" dc:"仓库名称"`
	TriggerType   consts.AlertTriggerType `json:"triggerType" dc:"触发类型"`
	TriggerCount  int                     `json:"triggerCount" dc:"触发次数"`
	LastTriggerAt *time.Time              `json:"lastTriggerAt" dc:"最后触发时间"`
	CreateAt      *time.Time              `json:"createAt" dc:"创建时间"`
	UpdateAt      *time.Time              `json:"updateAt" dc:"更新时间"`
	IsActive      bool                    `json:"isActive" dc:"是否启用"`
	Description   string                  `json:"description" dc:"预警描述"`
}

// InventoryAlertDetail 库存预警详情
type InventoryAlertDetail struct {
	InventoryAlertItem
	TriggerRule   interface{}                      `json:"triggerRule" dc:"触发规则"`
	NotifyMethods []consts.AlertNotificationMethod `json:"notifyMethods" dc:"通知方式"`
	NotifyUsers   []uint64                         `json:"notifyUsers" dc:"通知用户ID列表"`
	NotifyRoles   []string                         `json:"notifyRoles" dc:"通知角色列表"`
	RecentHistory []*InventoryAlertHistory         `json:"recentHistory" dc:"最近历史"`
}

// InventoryAlertHistory 库存预警历史
type InventoryAlertHistory struct {
	Id            uint64             `json:"id" dc:"历史ID"`
	AlertId       uint64             `json:"alertId" dc:"预警ID"`
	AlertName     string             `json:"alertName" dc:"预警名称"`
	Type          consts.AlertType   `json:"type" dc:"预警类型"`
	Level         consts.AlertLevel  `json:"level" dc:"预警级别"`
	Status        consts.AlertStatus `json:"status" dc:"状态"`
	TriggerType   string             `json:"triggerType" dc:"触发类型"`
	TriggerData   interface{}        `json:"triggerData" dc:"触发数据"`
	ProductData   interface{}        `json:"productData" dc:"产品数据"`
	Message       string             `json:"message"`
	ProcessRemark string             `json:"processRemark" dc:"处理备注"`
	ProcessorId   uint64             `json:"processorId" dc:"处理人ID"`
	ProcessedAt   *time.Time         `json:"processedAt" dc:"处理时间"`
	TriggerAt     *time.Time         `json:"triggerAt" dc:"触发时间"`
	CreatedAt     time.Time          `json:"createdAt" dc:"创建时间"`
	UpdatedAt     time.Time          `json:"updatedAt" dc:"更新时间"`
}

// ProcessResult 处理结果
type ProcessResult struct {
	AlertId     uint64 `json:"alertId" dc:"预警ID"`
	Status      string `json:"status" dc:"处理状态"`
	Error       string `json:"error" dc:"错误信息"`
	ActionTaken string `json:"actionTaken" dc:"采取的动作"`
}

// TriggeredAlert 触发的预警
type TriggeredAlert struct {
	AlertId     uint64                 `json:"alertId" dc:"预警ID"`
	ProductId   uint64                 `json:"productId" dc:"产品ID"`
	AlertType   string                 `json:"alertType" dc:"预警类型"`
	Message     string                 `json:"message" dc:"预警消息"`
	TriggerData map[string]interface{} `json:"triggerData" dc:"触发数据"`
	TriggerAt   *time.Time             `json:"triggerAt" dc:"触发时间"`
}

// InventoryOverviewData 库存概览数据
type InventoryOverviewData struct {
	TotalProducts      int                           `json:"totalProducts" dc:"总商品数量"`
	LowStockProducts   int                           `json:"lowStockProducts" dc:"低库存商品数"`
	OutOfStockProducts int                           `json:"outOfStockProducts" dc:"缺货商品数"`
	CategoryBreakdown  []InventoryCategoryBreakdown  `json:"categoryBreakdown" dc:"分类分布"`
	WarehouseBreakdown []InventoryWarehouseBreakdown `json:"warehouseBreakdown" dc:"仓库分布"`
	RecentAlerts       []RecentInventoryAlert        `json:"recentAlerts" dc:"最近预警"`
	TrendData          []InventoryTrendData          `json:"trendData" dc:"趋势数据"`
}

// InventoryCategoryBreakdown 库存分类分布
type InventoryCategoryBreakdown struct {
	CategoryId    uint64  `json:"categoryId" dc:"分类ID"`
	CategoryName  string  `json:"categoryName" dc:"分类名称"`
	ProductCount  int     `json:"productCount" dc:"商品数量"`
	TotalValue    float64 `json:"totalValue" dc:"总价值"`
	StockCount    int     `json:"stockCount" dc:"库存数量"`
	LowStockCount int     `json:"lowStockCount" dc:"低库存数量"`
}

// InventoryWarehouseBreakdown 库存仓库分布
type InventoryWarehouseBreakdown struct {
	WarehouseId     uint64  `json:"warehouseId" dc:"仓库ID"`
	WarehouseName   string  `json:"warehouseName" dc:"仓库名称"`
	ProductCount    int     `json:"productCount" dc:"商品数量"`
	TotalValue      float64 `json:"totalValue" dc:"总价值"`
	StockCount      int     `json:"stockCount" dc:"库存数量"`
	UtilizationRate float64 `json:"utilizationRate" dc:"利用率"`
}

// RecentInventoryAlert 最近库存预警
type RecentInventoryAlert struct {
	AlertId     uint64     `json:"alertId" dc:"预警ID"`
	AlertName   string     `json:"alertName" dc:"预警名称"`
	Type        string     `json:"type" dc:"预警类型"`
	Level       string     `json:"level" dc:"预警级别"`
	ProductInfo string     `json:"productInfo" dc:"商品信息"`
	TriggerAt   *time.Time `json:"triggerAt" dc:"触发时间"`
	Status      string     `json:"status" dc:"状态"`
}

// InventoryTrendData 库存趋势数据
type InventoryTrendData struct {
	Date       string  `json:"date" dc:"日期"`
	TotalValue float64 `json:"totalValue" dc:"总价值"`
	StockCount int     `json:"stockCount" dc:"库存数量"`
	LowStock   int     `json:"lowStock" dc:"低库存数量"`
	OutStock   int     `json:"outStock" dc:"缺货数量"`
}

// InventoryStatistics 库存统计信息
type InventoryStatistics struct {
	TotalProducts        int64     `json:"totalProducts" dc:"产品总数"`
	TotalStock           int64     `json:"totalStock" dc:"总库存量"`
	LowStockProducts     int64     `json:"lowStockProducts" dc:"低库存产品数"`
	OutOfStockProducts   int64     `json:"outOfStockProducts" dc:"缺货产品数"`
	ActiveAlerts         int64     `json:"activeAlerts" dc:"活跃预警数"`
	TodayTriggeredAlerts int64     `json:"todayTriggeredAlerts" dc:"今日触发预警数"`
	HealthScore          float64   `json:"healthScore" dc:"库存健康分数"`
	UpdatedAt            time.Time `json:"updatedAt" dc:"更新时间"`
}

// InventoryMetricsData 库存指标数据
type InventoryMetricsData struct {
	Metric        consts.InventoryMetric `json:"metric" dc:"指标"`
	MetricName    string                 `json:"metricName" dc:"指标名称"`
	CurrentValue  float64                `json:"currentValue" dc:"当前值"`
	PreviousValue float64                `json:"previousValue" dc:"上期值"`
	ChangeRate    float64                `json:"changeRate" dc:"变化率"`
	Unit          string                 `json:"unit" dc:"单位"`
	Status        string                 `json:"status" dc:"状态"`
	Description   string                 `json:"description" dc:"描述"`
}

// InventoryComparison 库存对比数据
type InventoryComparison struct {
	Period            string                               `json:"period" dc:"对比周期"`
	MetricsComparison map[string]InventoryMetricComparison `json:"metricsComparison" dc:"指标对比"`
}

// InventoryMetricComparison 指标对比
type InventoryMetricComparison struct {
	CurrentPeriod float64 `json:"currentPeriod" dc:"当期值"`
	ComparePeriod float64 `json:"comparePeriod" dc:"对比期值"`
	ChangePercent float64 `json:"changePercent" dc:"变化百分比"`
	ChangeAmount  float64 `json:"changeAmount" dc:"变化量"`
	Trend         string  `json:"trend" dc:"趋势"`
}

// StockMovementRecord 库存变动记录
type StockMovementRecord struct {
	Id            uint64                 `json:"id" dc:"记录ID"`
	ProductId     uint64                 `json:"productId" dc:"商品ID"`
	ProductName   string                 `json:"productName" dc:"商品名称"`
	SkuId         *uint64                `json:"skuId" dc:"SKU ID"`
	SkuName       *string                `json:"skuName" dc:"SKU 名称"`
	WarehouseId   uint64                 `json:"warehouseId" dc:"仓库ID"`
	WarehouseName string                 `json:"warehouseName" dc:"仓库名称"`
	ChangeType    consts.StockChangeType `json:"changeType" dc:"变动类型"`
	Quantity      int                    `json:"quantity" dc:"变动数量"`
	BeforeStock   int                    `json:"beforeStock" dc:"变动前库存"`
	AfterStock    int                    `json:"afterStock" dc:"变动后库存"`
	Reason        string                 `json:"reason" dc:"变动原因"`
	OperatorId    uint64                 `json:"operatorId" dc:"操作人ID"`
	OperatorName  string                 `json:"operatorName" dc:"操作人姓名"`
	ReferenceId   *uint64                `json:"referenceId" dc:"关联ID"`
	Remark        string                 `json:"remark" dc:"备注"`
	OperateAt     *time.Time             `json:"operateAt" dc:"操作时间"`
}
