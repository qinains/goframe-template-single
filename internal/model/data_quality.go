package model

import "time"

// CheckDataQualityInput 数据质量检查输入
type CheckDataQualityInput struct {
	TargetType string                 `json:"targetType" dc:"检查目标类型:users,products,orders,general" v:"required#检查目标类型不能为空"`
	Tables     []string               `json:"tables" dc:"指定检查的表名列表"`
	Options    map[string]interface{} `json:"options" dc:"检查选项配置"`
}

// CheckDataQualityOutput 数据质量检查输出
type CheckDataQualityOutput struct {
	TargetType   string                   `json:"targetType" dc:"检查目标类型"`
	CheckAt      *time.Time               `json:"checkAt" dc:"检查时间"`
	OverallScore float64                  `json:"overallScore" dc:"总体评分(0-100)"`
	Results      []DataQualityCheckResult `json:"results" dc:"检查结果列表"`
	TotalIssues  int                      `json:"totalIssues" dc:"问题总数"`
	Message      string                   `json:"message" dc:"检查结果消息"`
}

// DataQualityCheckResult 数据质量检查结果
type DataQualityCheckResult struct {
	Metric      string   `json:"metric" dc:"检查指标"`
	Description string   `json:"description" dc:"检查描述"`
	Score       float64  `json:"score" dc:"评分(0-100)"`
	Status      string   `json:"status" dc:"状态:excellent=优秀,good=良好,warning=警告,critical=严重"`
	Issues      []string `json:"issues" dc:"发现的问题列表"`
	RecordCount int      `json:"recordCount" dc:"检查的记录数"`
}

// FixDataQualityIssuesInput 修复数据质量问题输入
type FixDataQualityIssuesInput struct {
	Issues  []DataQualityIssue `json:"issues" dc:"需要修复的数据质量问题列表" v:"required#问题列表不能为空"`
	AutoFix bool               `json:"autoFix" dc:"是否自动修复"`
	DryRun  bool               `json:"dryRun" dc:"是否只预演不实际修复"`
}

// FixDataQualityIssuesOutput 修复数据质量问题输出
type FixDataQualityIssuesOutput struct {
	FixedCount  int        `json:"fixedCount" dc:"修复成功的数量"`
	FailedCount int        `json:"failedCount" dc:"修复失败的数量"`
	TotalIssues int        `json:"totalIssues" dc:"问题总数"`
	FixAt       *time.Time `json:"fixAt" dc:"修复时间"`
	Message     string     `json:"message" dc:"修复结果消息"`
}

// DataQualityIssue 数据质量问题
type DataQualityIssue struct {
	Type           string                 `json:"type" dc:"问题类型:missing_data,invalid_format,inconsistent_data,duplicate_data"`
	Table          string                 `json:"table" dc:"问题所在表名"`
	RecordId       string                 `json:"recordId" dc:"问题记录ID"`
	Field          string                 `json:"field" dc:"问题字段名"`
	Description    string                 `json:"description" dc:"问题描述"`
	CurrentValue   interface{}            `json:"currentValue" dc:"当前值"`
	SuggestedValue interface{}            `json:"suggestedValue" dc:"建议值"`
	Severity       string                 `json:"severity" dc:"严重程度:low,medium,high,critical"`
	Metadata       map[string]interface{} `json:"metadata" dc:"附加元数据"`
}

// GetDataQualityReportInput 获取数据质量报告输入
type GetDataQualityReportInput struct {
	TargetType string `json:"targetType" dc:"报告目标类型"`
	StartDate  string `json:"startDate" dc:"开始日期"`
	EndDate    string `json:"endDate" dc:"结束日期"`
	Format     string `json:"format" dc:"报告格式:json,csv,excel"`
}

// GetDataQualityReportOutput 获取数据质量报告输出
type GetDataQualityReportOutput struct {
	ReportId    string      `json:"reportId" dc:"报告ID"`
	ReportData  interface{} `json:"reportData" dc:"报告数据"`
	DownloadUrl string      `json:"downloadUrl" dc:"下载链接"`
	GeneratedAt *time.Time  `json:"generatedAt" dc:"生成时间"`
	Message     string      `json:"message" dc:"响应消息"`
}
