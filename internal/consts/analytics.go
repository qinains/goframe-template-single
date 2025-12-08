package consts

// =====================================================
// 数据统计分析系统相关常量
// =====================================================

// 报表类型常量
type ReportType string

const (
	ReportTypeSales       ReportType = "sales"       // 销售报表
	ReportTypeUser        ReportType = "user"        // 用户报表
	ReportTypeProduct     ReportType = "product"     // 商品报表
	ReportTypeOrder       ReportType = "order"       // 订单报表
	ReportTypeRevenue     ReportType = "revenue"     // 收入报表
	ReportTypeInventory   ReportType = "inventory"   // 库存报表
	ReportTypeFinancial   ReportType = "financial"   // 财务报表
	ReportTypeMarketing   ReportType = "marketing"   // 营销报表
	ReportTypeOperational ReportType = "operational" // 运营报表
	ReportTypeCustomer    ReportType = "customer"    // 客户报表
	ReportTypeTraffic     ReportType = "traffic"     // 流量报表
	ReportTypeConversion  ReportType = "conversion"  // 转化报表
	ReportTypePerformance ReportType = "performance" // 性能报表
)

// 分析状态常量
type AnalysisStatus int8

const (
	AnalysisStatusAll       AnalysisStatus = 0  // 全部
	AnalysisStatusPending   AnalysisStatus = 10 // 待处理
	AnalysisStatusRunning   AnalysisStatus = 20 // 进行中
	AnalysisStatusFailed    AnalysisStatus = 40 // 失败
	AnalysisStatusCancelled AnalysisStatus = 60 // 已取消
	AnalysisStatusCompleted AnalysisStatus = 80 // 已完成
)

// 报表周期常量
type ReportPeriod string

const (
	ReportPeriodDaily     ReportPeriod = "daily"     // 每日
	ReportPeriodWeekly    ReportPeriod = "weekly"    // 每周
	ReportPeriodMonthly   ReportPeriod = "monthly"   // 每月
	ReportPeriodQuarterly ReportPeriod = "quarterly" // 每季度
	ReportPeriodYearly    ReportPeriod = "yearly"    // 每年
	ReportPeriodCustom    ReportPeriod = "custom"    // 自定义
	ReportPeriodRealtime  ReportPeriod = "realtime"  // 实时
)

// 分析指标类型常量
type MetricType string

const (
	MetricTypeCount        MetricType = "count"        // 计数指标
	MetricTypeSum          MetricType = "sum"          // 求和指标
	MetricTypeAverage      MetricType = "average"      // 平均值指标
	MetricTypeMax          MetricType = "max"          // 最大值指标
	MetricTypeMin          MetricType = "min"          // 最小值指标
	MetricTypeRate         MetricType = "rate"         // 比率指标
	MetricTypePercentage   MetricType = "percentage"   // 百分比指标
	MetricTypeGrowth       MetricType = "growth"       // 增长率指标
	MetricTypeDistribution MetricType = "distribution" // 分布指标
	MetricTypeTrend        MetricType = "trend"        // 趋势指标
)

// 数据维度常量
type DataDimension string

const (
	DataDimensionTime      DataDimension = "time"      // 时间维度
	DataDimensionProduct   DataDimension = "product"   // 商品维度
	DataDimensionCategory  DataDimension = "category"  // 分类维度
	DataDimensionUser      DataDimension = "user"      // 用户维度
	DataDimensionRegion    DataDimension = "region"    // 地区维度
	DataDimensionChannel   DataDimension = "channel"   // 渠道维度
	DataDimensionDevice    DataDimension = "device"    // 设备维度
	DataDimensionSource    DataDimension = "source"    // 来源维度
	DataDimensionCampaign  DataDimension = "campaign"  // 活动维度
	DataDimensionPayment   DataDimension = "payment"   // 支付方式维度
	DataDimensionWarehouse DataDimension = "warehouse" // 仓库维度
	DataDimensionVendor    DataDimension = "vendor"    // 供应商维度
)

// 用户行为类型常量
type UserBehaviorType string

const (
	UserBehaviorTypePageView       UserBehaviorType = "pageView"       // 页面浏览
	UserBehaviorTypeClick          UserBehaviorType = "click"          // 点击事件
	UserBehaviorTypeAddToCart      UserBehaviorType = "addToCart"      // 加入购物车
	UserBehaviorTypeRemoveFromCart UserBehaviorType = "removeFromCart" // 移出购物车
	UserBehaviorTypeViewProduct    UserBehaviorType = "viewProduct"    // 商品浏览
	UserBehaviorTypeSearch         UserBehaviorType = "search"         // 搜索
	UserBehaviorTypeFavorite       UserBehaviorType = "favorite"       // 收藏
	UserBehaviorTypeShare          UserBehaviorType = "share"          // 分享
	UserBehaviorTypeComment        UserBehaviorType = "comment"        // 评论
	UserBehaviorTypeRate           UserBehaviorType = "rate"           // 评分
	UserBehaviorTypeSubscribe      UserBehaviorType = "subscribe"      // 订阅
	UserBehaviorTypeLogin          UserBehaviorType = "login"          // 登录
	UserBehaviorTypeLogout         UserBehaviorType = "logout"         // 登出
	UserBehaviorTypeRegister       UserBehaviorType = "register"       // 注册
	UserBehaviorTypeDownload       UserBehaviorType = "download"       // 下载
	UserBehaviorTypePurchase       UserBehaviorType = "purchase"       // 购买
	UserBehaviorTypeCheckout       UserBehaviorType = "checkout"       // 结账
	UserBehaviorTypePayment        UserBehaviorType = "payment"        // 支付
)

// 用户分群类型常量
type UserSegmentType string

const (
	UserSegmentTypeNewUsers        UserSegmentType = "newUsers"        // 新用户
	UserSegmentTypeActiveUsers     UserSegmentType = "activeUsers"     // 活跃用户
	UserSegmentTypeInactiveUsers   UserSegmentType = "inactiveUsers"   // 非活跃用户
	UserSegmentTypeVIPUsers        UserSegmentType = "vipUsers"        // VIP用户
	UserSegmentTypeHighValue       UserSegmentType = "highValue"       // 高价值用户
	UserSegmentTypeChurnedUsers    UserSegmentType = "churnedUsers"    // 流失用户
	UserSegmentTypeAtRisk          UserSegmentType = "atRisk"          // 流失风险用户
	UserSegmentTypeRepeatCustomers UserSegmentType = "repeatCustomers" // 复购客户
	UserSegmentTypeFirstTime       UserSegmentType = "firstTime"       // 首次购买
	UserSegmentTypeSeasonal        UserSegmentType = "seasonal"        // 季节性用户
	UserSegmentTypeRegular         UserSegmentType = "regular"         // 常规用户
	UserSegmentTypePremium         UserSegmentType = "premium"         // 高端用户
	UserSegmentTypeBargain         UserSegmentType = "bargain"         // 价格敏感用户
)

// 商品分析类型常量
type ProductAnalysisType string

const (
	ProductAnalysisTypeSalesRanking      ProductAnalysisType = "salesRanking"      // 销售排行
	ProductAnalysisTypeProfitAnalysis    ProductAnalysisType = "profitAnalysis"    // 利润分析
	ProductAnalysisTypeInventoryTurnover ProductAnalysisType = "inventoryTurnover" // 库存周转
	ProductAnalysisTypePriceElasticity   ProductAnalysisType = "priceElasticity"   // 价格弹性
	ProductAnalysisTypeSeasonalPattern   ProductAnalysisType = "seasonalPattern"   // 季节性模式
	ProductAnalysisTypeCorrelation       ProductAnalysisType = "correlation"       // 关联分析
	ProductAnalysisTypeMarketBasket      ProductAnalysisType = "marketBasket"      // 购物篮分析
	ProductAnalysisTypeProductLift       ProductAnalysisType = "productLift"       // 产品提升
	ProductAnalysisTypeCannibalization   ProductAnalysisType = "cannibalization"   // 侵蚀分析
	ProductAnalysisTypeAffinity          ProductAnalysisType = "affinity"          // 亲和度分析
)

// 销售指标常量
type SalesMetric string

const (
	SalesMetricGMV            SalesMetric = "gmv"            // 商品交易总额
	SalesMetricRevenue        SalesMetric = "revenue"        // 营业收入
	SalesMetricProfit         SalesMetric = "profit"         // 利润
	SalesMarginRate           SalesMetric = "marginRate"     // 利润率
	SalesMetricOrders         SalesMetric = "orders"         // 订单数
	SalesMetricCustomers      SalesMetric = "customers"      // 客户数
	SalesMetricAOV            SalesMetric = "aov"            // 平均订单价值
	SalesMetricARPU           SalesMetric = "arpu"           // 平均用户收入
	SalesMetricConversionRate SalesMetric = "conversionRate" // 转化率
	SalesMetricRepeatRate     SalesMetric = "repeatRate"     // 复购率
	SalesMetricRetentionRate  SalesMetric = "retentionRate"  // 留存率
	SalesMetricChurnRate      SalesMetric = "churnRate"      // 流失率
	SalesMetricLTV            SalesMetric = "ltv"            // 客户生命周期价值
	SalesMetricCAC            SalesMetric = "cac"            // 客户获取成本
)

// 用户分析指标常量
type UserAnalysisMetric string

const (
	UserAnalysisMetricTotalUsers       UserAnalysisMetric = "totalUsers"       // 总用户数
	UserAnalysisMetricActiveUsers      UserAnalysisMetric = "activeUsers"      // 活跃用户数
	UserAnalysisMetricNewUsers         UserAnalysisMetric = "newUsers"         // 新用户数
	UserAnalysisMetricDAU              UserAnalysisMetric = "dau"              // 日活跃用户
	UserAnalysisMetricMAU              UserAnalysisMetric = "mau"              // 月活跃用户
	UserAnalysisMetricRetention        UserAnalysisMetric = "retention"        // 留存率
	UserAnalysisMetricEngagement       UserAnalysisMetric = "engagement"       // 参与度
	UserAnalysisMetricSessionDuration  UserAnalysisMetric = "sessionDuration"  // 会话时长
	UserAnalysisMetricPageViews        UserAnalysisMetric = "pageViews"        // 页面浏览量
	UserAnalysisMetricBounceRate       UserAnalysisMetric = "bounceRate"       // 跳出率
	UserAnalysisMetricConversionPath   UserAnalysisMetric = "conversionPath"   // 转化路径
	UserAnalysisMetricUserJourney      UserAnalysisMetric = "userJourney"      // 用户旅程
	UserAnalysisMetricUserSegmentation UserAnalysisMetric = "userSegmentation" // 用户分群
	UserAnalysisMetricUserLifetime     UserAnalysisMetric = "userLifetime"     // 用户生命周期
)

// 商品分析指标常量
type ProductAnalysisMetric string

const (
	ProductAnalysisMetricSalesVolume         ProductAnalysisMetric = "salesVolume"         // 销量
	ProductAnalysisMetricSalesRevenue        ProductAnalysisMetric = "salesRevenue"        // 销售额
	ProductAnalysisMetricProfitMargin        ProductAnalysisMetric = "profitMargin"        // 利润率
	ProductAnalysisMetricInventoryLevel      ProductAnalysisMetric = "inventoryLevel"      // 库存水平
	ProductAnalysisMetricTurnoverRate        ProductAnalysisMetric = "turnoverRate"        // 周转率
	ProductAnalysisMetricReturnRate          ProductAnalysisMetric = "returnRate"          // 退货率
	ProductAnalysisMetricRating              ProductAnalysisMetric = "rating"              // 评分
	ProductAnalysisMetricReviewCount         ProductAnalysisMetric = "reviewCount"         // 评论数
	ProductAnalysisMetricViewCount           ProductAnalysisMetric = "viewCount"           // 浏览量
	ProductAnalysisMetricConversionRate      ProductAnalysisMetric = "conversionRate"      // 转化率
	ProductAnalysisMetricPricePerformance    ProductAnalysisMetric = "pricePerformance"    // 价格表现
	ProductAnalysisMetricMarketShare         ProductAnalysisMetric = "marketShare"         // 市场份额
	ProductAnalysisMetricCompetitivePosition ProductAnalysisMetric = "competitivePosition" // 竞争地位
)

// 对比基准类型常量
type ComparisonBaseline string

const (
	BaselinePreviousPeriod     ComparisonBaseline = "previousPeriod"     // 上期对比
	BaselineSamePeriodLastYear ComparisonBaseline = "samePeriodLastYear" // 去年同期
	BaselineTarget             ComparisonBaseline = "target"             // 目标对比
	BaselineIndustryAverage    ComparisonBaseline = "industryAverage"    // 行业平均
	BaselineTopPerformer       ComparisonBaseline = "topPerformer"       // 最佳表现
	BaselineCustom             ComparisonBaseline = "custom"             // 自定义基准
)

// 数据源类型常量
type DataSourceType string

const (
	DataSourceTypeDatabase DataSourceType = "database" // 数据库
	DataSourceTypeAPI      DataSourceType = "api"      // API接口
	DataSourceTypeFile     DataSourceType = "file"     // 文件
	DataSourceTypeStream   DataSourceType = "stream"   // 流数据
	DataSourceTypeCache    DataSourceType = "cache"    // 缓存
	DataSourceTypeExternal DataSourceType = "external" // 外部数据
	DataSourceTypeRealtime DataSourceType = "realtime" // 实时数据
	DataSourceTypeBatch    DataSourceType = "batch"    // 批处理数据
)

// 报表格式常量
type ReportFormat string

const (
	ReportFormatJSON       ReportFormat = "json"       // JSON格式
	ReportFormatCSV        ReportFormat = "csv"        // CSV格式
	ReportFormatExcel      ReportFormat = "excel"      // Excel格式
	ReportFormatPDF        ReportFormat = "pdf"        // PDF格式
	ReportFormatHTML       ReportFormat = "html"       // HTML格式
	ReportFormatImage      ReportFormat = "image"      // 图片格式
	ReportFormatWord       ReportFormat = "word"       // Word格式
	ReportFormatPowerPoint ReportFormat = "powerpoint" // PowerPoint格式
)

// 可视化图表类型常量
type ChartType string

const (
	ChartTypeLine      ChartType = "line"      // 折线图
	ChartTypeBar       ChartType = "bar"       // 柱状图
	ChartTypePie       ChartType = "pie"       // 饼图
	ChartTypeArea      ChartType = "area"      // 面积图
	ChartTypeScatter   ChartType = "scatter"   // 散点图
	ChartTypeHeatmap   ChartType = "heatmap"   // 热力图
	ChartTypeTreemap   ChartType = "treemap"   // 树状图
	ChartTypeGauge     ChartType = "gauge"     // 仪表盘
	ChartTypeFunnel    ChartType = "funnel"    // 漏斗图
	ChartTypeRadar     ChartType = "radar"     // 雷达图
	ChartTypeTable     ChartType = "table"     // 表格
	ChartTypeKPI       ChartType = "kpi"       // KPI指标
	ChartTypeGantt     ChartType = "gantt"     // 甘特图
	ChartTypeSankey    ChartType = "sankey"    // 桑基图
	ChartTypeWordCloud ChartType = "wordCloud" // 词云图
	ChartTypeGeoMap    ChartType = "geoMap"    // 地图
	ChartTypeBubble    ChartType = "bubble"    // 气泡图
)

// 数据聚合粒度常量
type AggregationGranularity string

const (
	GranularityMinute   AggregationGranularity = "minute"   // 分钟
	GranularityHour     AggregationGranularity = "hour"     // 小时
	GranularityDay      AggregationGranularity = "day"      // 天
	GranularityWeek     AggregationGranularity = "week"     // 周
	GranularityMonth    AggregationGranularity = "month"    // 月
	GranularityQuarter  AggregationGranularity = "quarter"  // 季度
	GranularityYear     AggregationGranularity = "year"     // 年
	GranularityLifetime AggregationGranularity = "lifetime" // 生命周期
)

// 数据质量指标常量
type DataQualityMetric string

const (
	DataQualityCompleteness DataQualityMetric = "completeness" // 完整性
	DataQualityAccuracy     DataQualityMetric = "accuracy"     // 准确性
	DataQualityConsistency  DataQualityMetric = "consistency"  // 一致性
	DataQualityTimeliness   DataQualityMetric = "timeliness"   // 及时性
	DataQualityUniqueness   DataQualityMetric = "uniqueness"   // 唯一性
	DataQualityValidity     DataQualityMetric = "validity"     // 有效性
	DataQualityReliability  DataQualityMetric = "reliability"  // 可靠性
	DataQualityRelevance    DataQualityMetric = "relevance"    // 相关性
)

// 预测模型类型常量
type PredictionModelType string

const (
	ModelTypeLinearRegression   PredictionModelType = "linearRegression"   // 线性回归
	ModelTypeLogisticRegression PredictionModelType = "logisticRegression" // 逻辑回归
	ModelTypeDecisionTree       PredictionModelType = "decisionTree"       // 决策树
	ModelTypeRandomForest       PredictionModelType = "randomForest"       // 随机森林
	ModelTypeNeuralNetwork      PredictionModelType = "neuralNetwork"      // 神经网络
	ModelTypeTimeSeries         PredictionModelType = "timeSeries"         // 时间序列
	ModelTypeClustering         PredictionModelType = "clustering"         // 聚类分析
	ModelTypeAssociation        PredictionModelType = "association"        // 关联规则
	ModelTypeClassification     PredictionModelType = "classification"     // 分类模型
	ModelTypeAnomalyDetection   PredictionModelType = "anomalyDetection"   // 异常检测
)

// 告警级别常量
type AnalyticsAlertLevel string

const (
	AnalyticsAlertLevelInfo     AnalyticsAlertLevel = "info"     // 信息
	AnalyticsAlertLevelWarning  AnalyticsAlertLevel = "warning"  // 警告
	AnalyticsAlertLevelError    AnalyticsAlertLevel = "error"    // 错误
	AnalyticsAlertLevelCritical AnalyticsAlertLevel = "critical" // 严重
)

// 数据导出状态常量
type ExportStatus int8

const (
	ExportStatusAll        ExportStatus = 0  // 全部
	ExportStatusPending    ExportStatus = 10 // 待处理
	ExportStatusProcessing ExportStatus = 20 // 处理中
	ExportStatusFailed     ExportStatus = 40 // 失败
	ExportStatusCancelled  ExportStatus = 60 // 已取消
	ExportStatusCompleted  ExportStatus = 80 // 已完成
)
