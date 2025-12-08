package model

import (
	"goframe-template-single/internal/consts"
	"time"
)

// =====================================================
// 库存预警相关模型
// =====================================================

// CreateInventoryAlertInput 创建库存预警输入
type CreateInventoryAlertInput struct {
	Name          string                           `json:"name" dc:"预警名称" v:"required"`
	Type          consts.AlertType                 `json:"type" dc:"预警类型" v:"required|in:low_stock,out_of_stock,over_stock,expiry_stock,abnormal,safety_stock,sales_decline"`
	Level         consts.AlertLevel                `json:"level" dc:"预警级别" v:"required|in:info,warning,error,critical"`
	Description   string                           `json:"description" dc:"预警描述"`
	ProductId     *uint64                          `json:"productId" dc:"商品ID"`
	CategoryId    *uint64                          `json:"categoryId" dc:"分类ID"`
	SkuId         *uint64                          `json:"skuId" dc:"SKU ID"`
	WarehouseId   *uint64                          `json:"warehouseId" dc:"仓库ID"`
	TriggerType   consts.AlertTriggerType          `json:"triggerType" dc:"触发条件" v:"required|in:stock_level,sales_rate,turnover,expiration,abnormal,manual,scheduled"`
	TriggerRule   interface{}                      `json:"triggerRule" dc:"触发规则" v:"required"`
	NotifyMethods []consts.AlertNotificationMethod `json:"notifyMethods" dc:"通知方式"`
	NotifyUsers   []uint64                         `json:"notifyUsers" dc:"通知用户ID列表"`
	NotifyRoles   []string                         `json:"notifyRoles" dc:"通知角色列表"`
	IsActive      bool                             `json:"isActive" dc:"是否启用"`
	Priority      int                              `json:"priority" dc:"优先级" v:"required|gte:1|lte:10"`
}

// CreateInventoryAlertOutput 创建库存预警输出
type CreateInventoryAlertOutput struct {
	AlertId uint64 `json:"alertId" dc:"预警ID"`
	Success bool   `json:"success" dc:"创建是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// UpdateInventoryAlertInput 更新库存预警输入
type UpdateInventoryAlertInput struct {
	Id            uint64                           `json:"id" dc:"预警ID" v:"required"`
	Name          *string                          `json:"name" dc:"预警名称"`
	Level         *consts.AlertLevel               `json:"level" dc:"预警级别"`
	Description   *string                          `json:"description" dc:"预警描述"`
	TriggerRule   *interface{}                     `json:"triggerRule" dc:"触发规则"`
	NotifyMethods []consts.AlertNotificationMethod `json:"notifyMethods" dc:"通知方式"`
	NotifyUsers   []uint64                         `json:"notifyUsers" dc:"通知用户ID列表"`
	NotifyRoles   []string                         `json:"notifyRoles" dc:"通知角色列表"`
	IsActive      *bool                            `json:"isActive" dc:"是否启用"`
	Priority      *int                             `json:"priority" dc:"优先级"`
}

// UpdateInventoryAlertOutput 更新库存预警输出
type UpdateInventoryAlertOutput struct {
	Success bool   `json:"success" dc:"更新是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// DeleteInventoryAlertInput 删除库存预警输入
type DeleteInventoryAlertInput struct {
	Id uint64 `json:"id" dc:"预警ID" v:"required"`
}

// DeleteInventoryAlertOutput 删除库存预警输出
type DeleteInventoryAlertOutput struct {
	Success bool   `json:"success" dc:"删除是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// GetInventoryAlertInput 获取库存预警输入
type GetInventoryAlertInput struct {
	Id uint64 `json:"id" dc:"预警ID" v:"required"`
}

// GetInventoryAlertOutput 获取库存预警输出
type GetInventoryAlertOutput struct {
	Alert *InventoryAlertDetail `json:"alert" dc:"预警详情"`
}

// GetInventoryAlertListInput 获取库存预警列表输入
type GetInventoryAlertListInput struct {
	Page        int                `json:"page" dc:"页码" v:"required|gt:0"`
	Size        int                `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	Type        consts.AlertType   `json:"type" dc:"预警类型筛选"`
	Level       consts.AlertLevel  `json:"level" dc:"预警级别筛选"`
	Status      consts.AlertStatus `json:"status" dc:"状态筛选"`
	ProductId   *uint64            `json:"productId" dc:"商品ID筛选"`
	CategoryId  *uint64            `json:"categoryId" dc:"分类ID筛选"`
	WarehouseId *uint64            `json:"warehouseId" dc:"仓库ID筛选"`
	IsActive    *bool              `json:"isActive" dc:"是否启用筛选"`
	StartAt     *time.Time         `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time         `json:"endAt" dc:"结束时间"`
	Keyword     string             `json:"keyword" dc:"关键词搜索"`
}

// GetInventoryAlertListOutput 获取库存预警列表输出
type GetInventoryAlertListOutput struct {
	List  []*InventoryAlertItem `json:"list" dc:"库存预警列表"`
	Total int                   `json:"total" dc:"总数"`
	Page  int                   `json:"page" dc:"当前页"`
	Size  int                   `json:"size" dc:"每页数量"`
}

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

// TriggerInventoryAlertInput 触发库存预警输入
type TriggerInventoryAlertInput struct {
	AlertId     uint64      `json:"alertId" dc:"预警ID" v:"required"`
	TriggerType string      `json:"triggerType" dc:"触发类型" v:"required"`
	TriggerData interface{} `json:"triggerData" dc:"触发数据" v:"required"`
	ProductData interface{} `json:"productData" dc:"产品数据"`
	Message     string      `json:"message" dc:"预警消息"`
}

// TriggerInventoryAlertOutput 触发库存预警输出
type TriggerInventoryAlertOutput struct {
	AlertHistoryId uint64 `json:"alertHistoryId" dc:"预警历史ID"`
	Success        bool   `json:"success" dc:"触发是否成功"`
	Message        string `json:"message" dc:"处理消息"`
}

// ProcessInventoryAlertInput 处理库存预警输入
type ProcessInventoryAlertInput struct {
	AlertId     uint64 `json:"alertId" dc:"预警ID" v:"required"`
	Action      string `json:"action" dc:"处理动作" v:"required|in:acknowledge,resolve,ignore"`
	ProcessedBy uint64 `json:"processedBy" dc:"处理人ID"`
	Notes       string `json:"notes" dc:"处理备注"`
}

// ProcessInventoryAlertOutput 处理库存预警输出
type ProcessInventoryAlertOutput struct {
	Success     bool       `json:"success" dc:"处理是否成功"`
	Message     string     `json:"message" dc:"处理消息"`
	ActionTaken string     `json:"actionTaken" dc:"采取的动作"`
	Result      string     `json:"result" dc:"处理结果"`
	ProcessedAt *time.Time `json:"processedAt" dc:"处理时间"`
}

// BatchProcessInventoryAlertsInput 批量处理库存预警输入
type BatchProcessInventoryAlertsInput struct {
	AlertIds    []uint64 `json:"alertIds" dc:"预警ID列表" v:"required"`
	Action      string   `json:"action" dc:"处理动作" v:"required|in:acknowledge,resolve,ignore"`
	ProcessedBy uint64   `json:"processedBy" dc:"处理人ID"`
	Notes       string   `json:"notes" dc:"处理备注"`
}

// BatchProcessInventoryAlertsOutput 批量处理库存预警输出
type BatchProcessInventoryAlertsOutput struct {
	SuccessCount   int             `json:"successCount" dc:"成功处理数量"`
	FailedCount    int             `json:"failedCount" dc:"失败数量"`
	ProcessedCount int             `json:"processedCount" dc:"已处理数量"`
	SkippedCount   int             `json:"skippedCount" dc:"跳过数量"`
	Results        []ProcessResult `json:"results" dc:"处理结果"`
	Message        string          `json:"message" dc:"批量处理结果消息"`
}

// ProcessResult 处理结果
type ProcessResult struct {
	AlertId     uint64 `json:"alertId" dc:"预警ID"`
	Status      string `json:"status" dc:"处理状态"`
	Error       string `json:"error" dc:"错误信息"`
	ActionTaken string `json:"actionTaken" dc:"采取的动作"`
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
	Message       string             `json:"message" dc:"预警消息"`
	ProcessRemark string             `json:"processRemark" dc:"处理备注"`
	ProcessorId   uint64             `json:"processorId" dc:"处理人ID"`
	ProcessedAt   *time.Time         `json:"processedAt" dc:"处理时间"`
	TriggerAt     *time.Time         `json:"triggerAt" dc:"触发时间"`
	CreatedAt     time.Time          `json:"createdAt" dc:"创建时间"`
	UpdatedAt     time.Time          `json:"updatedAt" dc:"更新时间"`
}

// =====================================================
// 补货管理相关模型
// =====================================================

// CreateReplenishmentInput 创建补货记录输入
type CreateReplenishmentInput struct {
	ProductId         uint64                       `json:"productId" dc:"商品ID" v:"required"`
	SkuId             *uint64                      `json:"skuId" dc:"SKU ID"`
	WarehouseId       uint64                       `json:"warehouseId" dc:"仓库ID" v:"required"`
	ReplenishmentType consts.ReplenishmentStrategy `json:"replenishmentType" dc:"补货策略" v:"required|in:manual,auto,scheduled,predictive,vendor"`
	Quantity          int                          `json:"quantity" dc:"补货数量" v:"required|gt:0"`
	SupplierId        *uint64                      `json:"supplierId" dc:"供应商ID"`
	EstimatedCost     float64                      `json:"estimatedCost" dc:"预估成本"`
	Priority          int                          `json:"priority" dc:"优先级" v:"required|gte:1|lte:10"`
	ExpectedDate      *time.Time                   `json:"expectedDate" dc:"预计到货日期"`
	LeadTime          int                          `json:"leadTime" dc:"前置时间(天)" v:"required|gt:0"`
	Reason            string                       `json:"reason" dc:"补货原因"`
	InternalRemark    string                       `json:"internalRemark" dc:"内部备注"`
}

// CreateReplenishmentOutput 创建补货记录输出
type CreateReplenishmentOutput struct {
	ReplenishmentId uint64 `json:"replenishmentId" dc:"补货记录ID"`
	Success         bool   `json:"success" dc:"创建是否成功"`
	Message         string `json:"message" dc:"处理消息"`
}

// UpdateReplenishmentInput 更新补货记录输入
type UpdateReplenishmentInput struct {
	Id               uint64                      `json:"id" dc:"补货记录ID" v:"required"`
	Status           *consts.ReplenishmentStatus `json:"status" dc:"状态"`
	Quantity         *int                        `json:"quantity" dc:"补货数量"`
	SupplierId       *uint64                     `json:"supplierId" dc:"供应商ID"`
	EstimatedCost    *float64                    `json:"estimatedCost" dc:"预估成本"`
	Priority         *int                        `json:"priority" dc:"优先级"`
	ExpectedDate     *time.Time                  `json:"expectedDate" dc:"预计到货日期"`
	ActualDate       *time.Time                  `json:"actualDate" dc:"实际到货日期"`
	ReceivedQuantity *int                        `json:"receivedQuantity" dc:"实际收货数量"`
	Reason           *string                     `json:"reason" dc:"补货原因"`
	InternalRemark   *string                     `json:"internalRemark" dc:"内部备注"`
	ExternalRemark   *string                     `json:"externalRemark" dc:"外部备注"`
}

// UpdateReplenishmentOutput 更新补货记录输出
type UpdateReplenishmentOutput struct {
	Success bool   `json:"success" dc:"更新是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// GetReplenishmentInput 获取补货记录输入
type GetReplenishmentInput struct {
	Id uint64 `json:"id" dc:"补货记录ID" v:"required"`
}

// GetReplenishmentOutput 获取补货记录输出
type GetReplenishmentOutput struct {
	Replenishment *ReplenishmentDetail `json:"replenishment" dc:"补货记录详情"`
}

// GetReplenishmentListInput 获取补货记录列表输入
type GetReplenishmentListInput struct {
	Page              int                          `json:"page" dc:"页码" v:"required|gt:0"`
	Size              int                          `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	ProductId         *uint64                      `json:"productId" dc:"商品ID筛选"`
	SkuId             *uint64                      `json:"skuId" dc:"SKU ID筛选"`
	WarehouseId       *uint64                      `json:"warehouseId" dc:"仓库ID筛选"`
	SupplierId        *uint64                      `json:"supplierId" dc:"供应商ID筛选"`
	Status            consts.ReplenishmentStatus   `json:"status" dc:"状态筛选"`
	ReplenishmentType consts.ReplenishmentStrategy `json:"replenishmentType" dc:"补货策略筛选"`
	Priority          int                          `json:"priority" dc:"优先级筛选"`
	StartAt           *time.Time                   `json:"startAt" dc:"开始时间"`
	EndAt             *time.Time                   `json:"endAt" dc:"结束时间"`
}

// GetReplenishmentListOutput 获取补货记录列表输出
type GetReplenishmentListOutput struct {
	List  []*ReplenishmentItem `json:"list" dc:"补货记录列表"`
	Total int                  `json:"total" dc:"总数"`
	Page  int                  `json:"page" dc:"当前页"`
	Size  int                  `json:"size" dc:"每页数量"`
}

// ReplenishmentItem 补货记录项
type ReplenishmentItem struct {
	Id                uint64                       `json:"id" dc:"补货记录ID"`
	ProductId         uint64                       `json:"productId" dc:"商品ID"`
	ProductName       string                       `json:"productName" dc:"商品名称"`
	SkuId             *uint64                      `json:"skuId" dc:"SKU ID"`
	SkuName           *string                      `json:"skuName" dc:"SKU 名称"`
	WarehouseId       uint64                       `json:"warehouseId" dc:"仓库ID"`
	WarehouseName     string                       `json:"warehouseName" dc:"仓库名称"`
	ReplenishmentType consts.ReplenishmentStrategy `json:"replenishmentType" dc:"补货策略"`
	Status            consts.ReplenishmentStatus   `json:"status" dc:"状态"`
	Quantity          int                          `json:"quantity" dc:"补货数量"`
	ReceivedQuantity  int                          `json:"receivedQuantity" dc:"实际收货数量"`
	SupplierId        *uint64                      `json:"supplierId" dc:"供应商ID"`
	SupplierName      *string                      `json:"supplierName" dc:"供应商名称"`
	EstimatedCost     float64                      `json:"estimatedCost" dc:"预估成本"`
	ActualCost        float64                      `json:"actualCost" dc:"实际成本"`
	Priority          int                          `json:"priority" dc:"优先级"`
	ExpectedDate      *time.Time                   `json:"expectedDate" dc:"预计到货日期"`
	ActualDate        *time.Time                   `json:"actualDate" dc:"实际到货日期"`
	LeadTime          int                          `json:"leadTime" dc:"前置时间"`
	Reason            string                       `json:"reason" dc:"补货原因"`
	InternalRemark    string                       `json:"internalRemark" dc:"内部备注"`
	ExternalRemark    string                       `json:"externalRemark" dc:"外部备注"`
	CreateAt          *time.Time                   `json:"createAt" dc:"创建时间"`
	UpdateAt          *time.Time                   `json:"updateAt" dc:"更新时间"`
}

// ReplenishmentDetail 补货记录详情
type ReplenishmentDetail struct {
	ReplenishmentItem
	OrderNumber     string                 `json:"orderNumber" dc:"采购订单号"`
	TrackingNumbers []string               `json:"trackingNumbers" dc:"物流跟踪号"`
	Documents       []ReplenishmentDoc     `json:"documents" dc:"相关文档"`
	History         []ReplenishmentHistory `json:"history" dc:"操作历史"`
}

// ReplenishmentDoc 补货相关文档
type ReplenishmentDoc struct {
	Id       uint64     `json:"id" dc:"文档ID"`
	Type     string     `json:"type" dc:"文档类型"`
	Name     string     `json:"name" dc:"文档名称"`
	Url      string     `json:"url" dc:"文档地址"`
	FileSize int64      `json:"fileSize" dc:"文件大小"`
	UploadAt *time.Time `json:"uploadAt" dc:"上传时间"`
}

// ReplenishmentHistory 补货操作历史
type ReplenishmentHistory struct {
	Id           uint64      `json:"id" dc:"历史ID"`
	Action       string      `json:"action" dc:"操作动作"`
	Status       string      `json:"status" dc:"状态变更"`
	OldValue     interface{} `json:"oldValue" dc:"旧值"`
	NewValue     interface{} `json:"newValue" dc:"新值"`
	OperatorId   uint64      `json:"operatorId" dc:"操作人ID"`
	OperatorName string      `json:"operatorName" dc:"操作人姓名"`
	Remark       string      `json:"remark" dc:"备注"`
	OperateAt    *time.Time  `json:"operateAt" dc:"操作时间"`
}

// =====================================================
// 库存分析相关模型
// =====================================================

// CreateInventoryAnalysisInput 创建库存分析输入
type CreateInventoryAnalysisInput struct {
	Name        string                         `json:"name" dc:"分析名称" v:"required"`
	Type        consts.InventoryAnalysisPeriod `json:"type" dc:"分析周期" v:"required|in:daily,weekly,monthly,quarterly,yearly"`
	StartAt     *time.Time                     `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time                     `json:"endAt" dc:"结束时间"`
	Metrics     []consts.InventoryMetric       `json:"metrics" dc:"分析指标" v:"required"`
	ProductId   *uint64                        `json:"productId" dc:"商品ID"`
	SkuId       *uint64                        `json:"skuId" dc:"SKU ID"`
	CategoryId  *uint64                        `json:"categoryId" dc:"分类ID"`
	WarehouseId *uint64                        `json:"warehouseId" dc:"仓库ID"`
	SupplierId  *uint64                        `json:"supplierId" dc:"供应商ID"`
	Description string                         `json:"description" dc:"分析描述"`
	Parameters  interface{}                    `json:"parameters" dc:"分析参数"`
}

// CreateInventoryAnalysisOutput 创建库存分析输出
type CreateInventoryAnalysisOutput struct {
	AnalysisId uint64 `json:"analysisId" dc:"分析ID"`
	Success    bool   `json:"success" dc:"创建是否成功"`
	Message    string `json:"message" dc:"处理消息"`
}

// GetInventoryAnalysisInput 获取库存分析输入
type GetInventoryAnalysisInput struct {
	Id uint64 `json:"id" dc:"分析ID" v:"required"`
}

// GetInventoryAnalysisOutput 获取库存分析输出
type GetInventoryAnalysisOutput struct {
	Analysis *InventoryAnalysisDetail `json:"analysis" dc:"分析详情"`
}

// GetInventoryAnalysisListInput 获取库存分析列表输入
type GetInventoryAnalysisListInput struct {
	Page        int                            `json:"page" dc:"页码" v:"required|gt:0"`
	Size        int                            `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	Type        consts.InventoryAnalysisPeriod `json:"type" dc:"分析周期筛选"`
	Status      string                         `json:"status" dc:"状态筛选"`
	ProductId   *uint64                        `json:"productId" dc:"商品ID筛选"`
	SkuId       *uint64                        `json:"skuId" dc:"SKU ID筛选"`
	CategoryId  *uint64                        `json:"categoryId" dc:"分类ID筛选"`
	WarehouseId *uint64                        `json:"warehouseId" dc:"仓库ID筛选"`
	SupplierId  *uint64                        `json:"supplierId" dc:"供应商ID筛选"`
	StartAt     *time.Time                     `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time                     `json:"endAt" dc:"结束时间"`
	Keyword     string                         `json:"keyword" dc:"关键词搜索"`
}

// GetInventoryAnalysisListOutput 获取库存分析列表输出
type GetInventoryAnalysisListOutput struct {
	List  []*InventoryAnalysisItem `json:"list" dc:"库存分析列表"`
	Total int                      `json:"total" dc:"总数"`
	Page  int                      `json:"page" dc:"当前页"`
	Size  int                      `json:"size" dc:"每页数量"`
}

// InventoryAnalysisItem 库存分析项
type InventoryAnalysisItem struct {
	Id            uint64                         `json:"id" dc:"分析ID"`
	Name          string                         `json:"name" dc:"分析名称"`
	Type          consts.InventoryAnalysisPeriod `json:"type" dc:"分析周期"`
	Status        string                         `json:"status" dc:"状态"`
	StartAt       *time.Time                     `json:"startAt" dc:"开始时间"`
	EndAt         *time.Time                     `json:"endAt" dc:"结束时间"`
	ProductId     *uint64                        `json:"productId" dc:"商品ID"`
	ProductName   *string                        `json:"productName" dc:"商品名称"`
	CategoryId    *uint64                        `json:"categoryId" dc:"分类ID"`
	CategoryName  *string                        `json:"categoryName" dc:"分类名称"`
	WarehouseId   *uint64                        `json:"warehouseId" dc:"仓库ID"`
	WarehouseName *string                        `json:"warehouseName" dc:"仓库名称"`
	SupplierId    *uint64                        `json:"supplierId" dc:"供应商ID"`
	SupplierName  *string                        `json:"supplierName" dc:"供应商名称"`
	Description   string                         `json:"description" dc:"分析描述"`
	CreateAt      *time.Time                     `json:"createAt" dc:"创建时间"`
	UpdateAt      *time.Time                     `json:"updateAt" dc:"更新时间"`
	Progress      float64                        `json:"progress" dc:"分析进度"`
	ResultData    interface{}                    `json:"resultData" dc:"分析结果"`
}

// InventoryAnalysisDetail 库存分析详情
type InventoryAnalysisDetail struct {
	InventoryAnalysisItem
	Metrics    []consts.InventoryMetric   `json:"metrics" dc:"分析指标"`
	Parameters interface{}                `json:"parameters" dc:"分析参数"`
	Charts     []InventoryAnalysisChart   `json:"charts" dc:"分析图表"`
	Summary    InventoryAnalysisSummary   `json:"summary" dc:"分析摘要"`
	Insights   []InventoryAnalysisInsight `json:"insights" dc:"分析洞察"`
}

// InventoryAnalysisChart 库存分析图表
type InventoryAnalysisChart struct {
	Id     string      `json:"id" dc:"图表ID"`
	Title  string      `json:"title" dc:"图表标题"`
	Type   string      `json:"type" dc:"图表类型"`
	Data   interface{} `json:"data" dc:"图表数据"`
	Config interface{} `json:"config" dc:"图表配置"`
}

// InventoryAnalysisSummary 库存分析摘要
type InventoryAnalysisSummary struct {
	TotalProducts   int     `json:"totalProducts" dc:"总商品数"`
	TotalValue      float64 `json:"totalValue" dc:"总库存价值"`
	AverageTurnover float64 `json:"averageTurnover" dc:"平均周转率"`
	LowStockCount   int     `json:"lowStockCount" dc:"低库存数量"`
	OverstockCount  int     `json:"overstockCount" dc:"积压库存数量"`
	DeadStockCount  int     `json:"deadStockCount" dc:"呆滞库存数量"`
	ServiceLevel    float64 `json:"serviceLevel" dc:"服务水平"`
}

// InventoryAnalysisInsight 库存分析洞察
type InventoryAnalysisInsight struct {
	Type        string `json:"type" dc:"洞察类型"`
	Title       string `json:"title" dc:"洞察标题"`
	Description string `json:"description" dc:"洞察描述"`
	Suggestion  string `json:"suggestion" dc:"建议"`
	Priority    int    `json:"priority" dc:"优先级"`
	Impact      string `json:"impact" dc:"影响程度"`
}

// GenerateInventoryReportInput 生成库存报表输入
type GenerateInventoryReportInput struct {
	AnalysisId uint64                 `json:"analysisId" dc:"分析ID" v:"required"`
	ReportType string                 `json:"reportType" dc:"报表类型" v:"required|in:pdf,excel,csv"`
	Format     string                 `json:"format" dc:"报表格式"`
	Template   string                 `json:"template" dc:"报表模板"`
	Parameters map[string]interface{} `json:"parameters" dc:"报表参数"`
}

// GenerateInventoryReportOutput 生成库存报表输出
type GenerateInventoryReportOutput struct {
	ReportId  string `json:"reportId" dc:"报表ID"`
	ReportUrl string `json:"reportUrl" dc:"报表地址"`
	Success   bool   `json:"success" dc:"生成是否成功"`
	Message   string `json:"message" dc:"处理消息"`
}

// =====================================================
// 安全库存管理相关模型
// =====================================================

// CreateSafetyStockInput 创建安全库存输入
type CreateSafetyStockInput struct {
	ProductId       uint64                   `json:"productId" dc:"商品ID" v:"required"`
	SkuId           *uint64                  `json:"skuId" dc:"SKU ID"`
	WarehouseId     uint64                   `json:"warehouseId" dc:"仓库ID" v:"required"`
	Method          consts.SafetyStockMethod `json:"method" dc:"计算方法" v:"required|in:fixed,percentage,statistical,min_max,service_level,demand"`
	MinLevel        int                      `json:"minLevel" dc:"最低库存" v:"required|gte:0"`
	MaxLevel        int                      `json:"maxLevel" dc:"最高库存" v:"required|gte:0"`
	ReorderPoint    int                      `json:"reorderPoint" dc:"再订货点" v:"required|gte:0"`
	ReorderQuantity int                      `json:"reorderQuantity" dc:"再订货量" v:"required|gt:0"`
	LeadTime        int                      `json:"leadTime" dc:"前置时间" v:"required|gt:0"`
	ServiceLevel    float64                  `json:"serviceLevel" dc:"服务水平" v:"required|gt:0|lte:1"`
	SafetyFactor    float64                  `json:"safetyFactor" dc:"安全系数"`
	DemandForecast  interface{}              `json:"demandForecast" dc:"需求预测"`
	IsActive        bool                     `json:"isActive" dc:"是否启用"`
	Description     string                   `json:"description" dc:"描述"`
}

// CreateSafetyStockOutput 创建安全库存输出
type CreateSafetyStockOutput struct {
	SafetyStockId uint64 `json:"safetyStockId" dc:"安全库存ID"`
	Success       bool   `json:"success" dc:"创建是否成功"`
	Message       string `json:"message" dc:"处理消息"`
}

// UpdateSafetyStockInput 更新安全库存输入
type UpdateSafetyStockInput struct {
	Id              uint64                    `json:"id" dc:"安全库存ID" v:"required"`
	Method          *consts.SafetyStockMethod `json:"method" dc:"计算方法"`
	MinLevel        *int                      `json:"minLevel" dc:"最低库存"`
	MaxLevel        *int                      `json:"maxLevel" dc:"最高库存"`
	ReorderPoint    *int                      `json:"reorderPoint" dc:"再订货点"`
	ReorderQuantity *int                      `json:"reorderQuantity" dc:"再订货量"`
	LeadTime        *int                      `json:"leadTime" dc:"前置时间"`
	ServiceLevel    *float64                  `json:"serviceLevel" dc:"服务水平"`
	SafetyFactor    *float64                  `json:"safetyFactor" dc:"安全系数"`
	DemandForecast  *interface{}              `json:"demandForecast" dc:"需求预测"`
	IsActive        *bool                     `json:"isActive" dc:"是否启用"`
	Description     *string                   `json:"description" dc:"描述"`
}

// UpdateSafetyStockOutput 更新安全库存输出
type UpdateSafetyStockOutput struct {
	Success bool   `json:"success" dc:"更新是否成功"`
	Message string `json:"message" dc:"处理消息"`
}

// GetSafetyStockInput 获取安全库存输入
type GetSafetyStockInput struct {
	Id uint64 `json:"id" dc:"安全库存ID" v:"required"`
}

// GetSafetyStockOutput 获取安全库存输出
type GetSafetyStockOutput struct {
	SafetyStock *SafetyStockDetail `json:"safetyStock" dc:"安全库存详情"`
}

// OptimizeSafetyStockInput 优化安全库存输入
type OptimizeSafetyStockInput struct {
	ProductId   uint64                           `json:"productId" dc:"商品ID" v:"required"`
	SkuId       *uint64                          `json:"skuId" dc:"SKU ID"`
	WarehouseId uint64                           `json:"warehouseId" dc:"仓库ID" v:"required"`
	Goal        consts.InventoryOptimizationGoal `json:"goal" dc:"优化目标" v:"required|in:minimize_cost,maximize_service,balance,reduce_waste,improve_turnover"`
	Period      consts.InventoryAnalysisPeriod   `json:"period" dc:"分析周期" v:"required|in:daily,weekly,monthly,quarterly,yearly"`
	Parameters  map[string]interface{}           `json:"parameters" dc:"优化参数"`
}

// OptimizeSafetyStockOutput 优化安全库存输出
type OptimizeSafetyStockOutput struct {
	Success         bool                        `json:"success" dc:"优化是否成功"`
	Message         string                      `json:"message" dc:"处理消息"`
	OptimizedLevel  int                         `json:"optimizedLevel" dc:"优化后库存水平"`
	Recommendations []SafetyStockRecommendation `json:"recommendations" dc:"优化建议"`
}

// SafetyStockDetail 安全库存详情
type SafetyStockDetail struct {
	Id                  uint64                    `json:"id" dc:"安全库存ID"`
	ProductId           uint64                    `json:"productId" dc:"商品ID"`
	ProductName         string                    `json:"productName" dc:"商品名称"`
	SkuId               *uint64                   `json:"skuId" dc:"SKU ID"`
	SkuName             *string                   `json:"skuName" dc:"SKU 名称"`
	WarehouseId         uint64                    `json:"warehouseId" dc:"仓库ID"`
	WarehouseName       string                    `json:"warehouseName" dc:"仓库名称"`
	Method              consts.SafetyStockMethod  `json:"method" dc:"计算方法"`
	MinLevel            int                       `json:"minLevel" dc:"最低库存"`
	MaxLevel            int                       `json:"maxLevel" dc:"最高库存"`
	CurrentStock        int                       `json:"currentStock" dc:"当前库存"`
	ReorderPoint        int                       `json:"reorderPoint" dc:"再订货点"`
	ReorderQuantity     int                       `json:"reorderQuantity" dc:"再订货量"`
	LeadTime            int                       `json:"leadTime" dc:"前置时间"`
	ServiceLevel        float64                   `json:"serviceLevel" dc:"服务水平"`
	SafetyFactor        float64                   `json:"safetyFactor" dc:"安全系数"`
	DemandForecast      interface{}               `json:"demandForecast" dc:"需求预测"`
	IsActive            bool                      `json:"isActive" dc:"是否启用"`
	Description         string                    `json:"description" dc:"描述"`
	CreateAt            *time.Time                `json:"createAt" dc:"创建时间"`
	UpdateAt            *time.Time                `json:"updateAt" dc:"更新时间"`
	LastOptimizedAt     *time.Time                `json:"lastOptimizedAt" dc:"最后优化时间"`
	OptimizationHistory []SafetyStockOptimization `json:"optimizationHistory" dc:"优化历史"`
}

// SafetyStockRecommendation 安全库存建议
type SafetyStockRecommendation struct {
	Type        string `json:"type" dc:"建议类型"`
	Title       string `json:"title" dc:"建议标题"`
	Description string `json:"description" dc:"建议描述"`
	Reason      string `json:"reason" dc:"建议原因"`
	Action      string `json:"action" dc:"建议操作"`
	Benefit     string `json:"benefit" dc:"预期收益"`
	Priority    int    `json:"priority" dc:"优先级"`
}

// SafetyStockOptimization 安全库存优化记录
type SafetyStockOptimization struct {
	Id                 uint64     `json:"id" dc:"优化ID"`
	OldLevel           int        `json:"oldLevel" dc:"原库存水平"`
	NewLevel           int        `json:"newLevel" dc:"新库存水平"`
	OptimizationType   string     `json:"optimizationType" dc:"优化类型"`
	CostSavings        float64    `json:"costSavings" dc:"成本节约"`
	ServiceImprovement float64    `json:"serviceImprovement" dc:"服务提升"`
	OptimizedAt        *time.Time `json:"optimizedAt" dc:"优化时间"`
}

// =====================================================
// 库存监控和概览相关模型
// =====================================================

// GetInventoryOverviewInput 获取库存概览输入
type GetInventoryOverviewInput struct {
	WarehouseId *uint64    `json:"warehouseId" dc:"仓库ID筛选"`
	CategoryId  *uint64    `json:"categoryId" dc:"分类ID筛选"`
	SupplierId  *uint64    `json:"supplierId" dc:"供应商ID筛选"`
	AsOfDate    *time.Time `json:"asOfDate" dc:"截至日期"`
}

// GetInventoryOverviewOutput 获取库存概览输出
type GetInventoryOverviewOutput struct {
	Overview *InventoryOverviewData `json:"overview" dc:"库存概览数据"`
}

// InventoryOverviewData 库存概览数据
type InventoryOverviewData struct {
	TotalProducts      int                           `json:"totalProducts" dc:"总商品数量"`
	TotalValue         float64                       `json:"totalValue" dc:"总库存价值"`
	AvailableStock     int                           `json:"availableStock" dc:"可用库存"`
	ReservedStock      int                           `json:"reservedStock" dc:"预留库存"`
	OnOrderStock       int                           `json:"onOrderStock" dc:"在途库存"`
	LowStockProducts   int                           `json:"lowStockProducts" dc:"低库存商品数"`
	OutOfStockProducts int                           `json:"outOfStockProducts" dc:"缺货商品数"`
	OverstockProducts  int                           `json:"overstockProducts" dc:"积压商品数"`
	ExpiredProducts    int                           `json:"expiredProducts" dc:"过期商品数"`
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

// GetInventoryMetricsInput 获取库存指标输入
type GetInventoryMetricsInput struct {
	Metrics       []consts.InventoryMetric       `json:"metrics" dc:"指标列表" v:"required"`
	ProductId     *uint64                        `json:"productId" dc:"商品ID筛选"`
	CategoryId    *uint64                        `json:"categoryId" dc:"分类ID筛选"`
	WarehouseId   *uint64                        `json:"warehouseId" dc:"仓库ID筛选"`
	SupplierId    *uint64                        `json:"supplierId" dc:"供应商ID筛选"`
	Period        consts.InventoryAnalysisPeriod `json:"period" dc:"分析周期" v:"required|in:daily,weekly,monthly,quarterly,yearly"`
	StartAt       *time.Time                     `json:"startAt" dc:"开始时间"`
	EndAt         *time.Time                     `json:"endAt" dc:"结束时间"`
	ComparePeriod consts.InventoryAnalysisPeriod `json:"comparePeriod" dc:"对比周期"`
}

// GetInventoryMetricsOutput 获取库存指标输出
type GetInventoryMetricsOutput struct {
	MetricsData []InventoryMetricsData `json:"metricsData" dc:"指标数据"`
	Comparison  InventoryComparison    `json:"comparison" dc:"对比数据"`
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

// GetStockMovementHistoryInput 获取库存变动历史输入
type GetStockMovementHistoryInput struct {
	Page        int                    `json:"page" dc:"页码" v:"required|gt:0"`
	Size        int                    `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	ProductId   *uint64                `json:"productId" dc:"商品ID筛选"`
	SkuId       *uint64                `json:"skuId" dc:"SKU ID筛选"`
	WarehouseId *uint64                `json:"warehouseId" dc:"仓库ID筛选"`
	ChangeType  consts.StockChangeType `json:"changeType" dc:"变动类型筛选"`
	Reason      *string                `json:"reason" dc:"变动原因筛选"`
	OperatorId  *uint64                `json:"operatorId" dc:"操作人ID筛选"`
	StartAt     *time.Time             `json:"startAt" dc:"开始时间"`
	EndAt       *time.Time             `json:"endAt" dc:"结束时间"`
}

// GetStockMovementHistoryOutput 获取库存变动历史输出
type GetStockMovementHistoryOutput struct {
	List  []*StockMovementRecord `json:"list" dc:"库存变动记录列表"`
	Total int                    `json:"total" dc:"总数"`
	Page  int                    `json:"page" dc:"当前页"`
	Size  int                    `json:"size" dc:"每页数量"`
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

// CheckStockLevelsInput 检查库存水平输入
type CheckStockLevelsInput struct {
	ProductId uint64 `json:"productId" dc:"指定产品ID，不填则检查所有产品"`
}

// CheckStockLevelsOutput 检查库存水平输出
type CheckStockLevelsOutput struct {
	CheckedAlerts    int               `json:"checkedAlerts" dc:"检查的预警数量"`
	TriggeredAlerts  int               `json:"triggeredAlerts" dc:"触发的预警数量"`
	TriggeredDetails []*TriggeredAlert `json:"triggeredDetails" dc:"触发的预警详情"`
	Message          string            `json:"message" dc:"处理结果消息"`
}

// GetInventoryStatisticsInput 获取库存统计输入
type GetInventoryStatisticsInput struct {
	WarehouseId *uint64 `json:"warehouseId" dc:"仓库ID筛选"`
	CategoryId  *uint64 `json:"categoryId" dc:"分类ID筛选"`
}

// GetInventoryStatisticsOutput 获取库存统计输出
type GetInventoryStatisticsOutput struct {
	Statistics *InventoryStatistics `json:"statistics" dc:"库存统计信息"`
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

// TriggeredAlert 触发的预警
type TriggeredAlert struct {
	AlertId     uint64                 `json:"alertId" dc:"预警ID"`
	ProductId   uint64                 `json:"productId" dc:"产品ID"`
	AlertType   string                 `json:"alertType" dc:"预警类型"`
	Message     string                 `json:"message" dc:"预警消息"`
	TriggerData map[string]interface{} `json:"triggerData" dc:"触发数据"`
	TriggerAt   *time.Time             `json:"triggerAt" dc:"触发时间"`
}
