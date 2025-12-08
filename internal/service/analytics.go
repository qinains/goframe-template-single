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
	IAnalytics interface {
		// 占位方法以避免编译错误
		CreateReport(ctx context.Context, in interface{}) (interface{}, error)
		UpdateReport(ctx context.Context, in interface{}) (interface{}, error)
		DeleteReport(ctx context.Context, in interface{}) (interface{}, error)
		GetReport(ctx context.Context, in interface{}) (interface{}, error)
		GetReportList(ctx context.Context, in interface{}) (interface{}, error)
		GenerateReport(ctx context.Context, in interface{}) (interface{}, error)
		ExportReport(ctx context.Context, in interface{}) (interface{}, error)
		ScheduleReport(ctx context.Context, in interface{}) (interface{}, error)
		CreateMetric(ctx context.Context, in interface{}) (interface{}, error)
		UpdateMetric(ctx context.Context, in interface{}) (interface{}, error)
		DeleteMetric(ctx context.Context, in interface{}) (interface{}, error)
		GetMetric(ctx context.Context, in interface{}) (interface{}, error)
		GetMetricList(ctx context.Context, in interface{}) (interface{}, error)
		CalculateMetric(ctx context.Context, in interface{}) (interface{}, error)
		GetSalesOverview(ctx context.Context, in interface{}) (interface{}, error)
		GetSalesTrend(ctx context.Context, in interface{}) (interface{}, error)
		GetSalesRanking(ctx context.Context, in interface{}) (interface{}, error)
		GetSalesRegionAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetSalesChannelAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetSalesPerformanceAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		TrackUserBehavior(ctx context.Context, in interface{}) (interface{}, error)
		GetUserBehaviorOverview(ctx context.Context, in interface{}) (interface{}, error)
		GetUserSegmentAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetUserJourneyAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetUserConversionFunnel(ctx context.Context, in interface{}) (interface{}, error)
		GetUserRetentionAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetUserCohortAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetUserLifetimeValue(ctx context.Context, in interface{}) (interface{}, error)
		GetProductSalesAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetProductProfitAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetProductInventoryAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetProductPriceAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetProductCorrelationAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetProductMarketBasketAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetProductRecommendationAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		GetProductPerformanceAnalysis(ctx context.Context, in interface{}) (interface{}, error)
		CreateDataSource(ctx context.Context, in interface{}) (interface{}, error)
		UpdateDataSource(ctx context.Context, in interface{}) (interface{}, error)
		DeleteDataSource(ctx context.Context, in interface{}) (interface{}, error)
		GetDataSource(ctx context.Context, in interface{}) (interface{}, error)
		GetDataSourceList(ctx context.Context, in interface{}) (interface{}, error)
		TestDataSource(ctx context.Context, in interface{}) (interface{}, error)
		RefreshDataSource(ctx context.Context, in interface{}) (interface{}, error)
		GetRealtimeMetrics(ctx context.Context, in interface{}) (interface{}, error)
		GetRealtimeDashboard(ctx context.Context, in interface{}) (interface{}, error)
		GetRealtimeAlerts(ctx context.Context, in interface{}) (interface{}, error)
		GetSalesForecast(ctx context.Context, in interface{}) (interface{}, error)
		GetDemandForecast(ctx context.Context, in interface{}) (interface{}, error)
		GetInventoryForecast(ctx context.Context, in interface{}) (interface{}, error)
		GetCustomerChurnPrediction(ctx context.Context, in interface{}) (interface{}, error)
		ExportData(ctx context.Context, in interface{}) (interface{}, error)
		GetExportStatus(ctx context.Context, in interface{}) (interface{}, error)
		DownloadExport(ctx context.Context, in interface{}) (interface{}, error)
		CreateDashboard(ctx context.Context, in interface{}) (interface{}, error)
		UpdateDashboard(ctx context.Context, in interface{}) (interface{}, error)
		DeleteDashboard(ctx context.Context, in interface{}) (interface{}, error)
		GetDashboard(ctx context.Context, in interface{}) (interface{}, error)
		GetDashboardList(ctx context.Context, in interface{}) (interface{}, error)
		GetDashboardData(ctx context.Context, in interface{}) (interface{}, error)
		CreateVisualization(ctx context.Context, in interface{}) (interface{}, error)
		UpdateVisualization(ctx context.Context, in interface{}) (interface{}, error)
		DeleteVisualization(ctx context.Context, in interface{}) (interface{}, error)
		GetVisualization(ctx context.Context, in interface{}) (interface{}, error)
		GetVisualizationList(ctx context.Context, in interface{}) (interface{}, error)
		CreateAlert(ctx context.Context, in interface{}) (interface{}, error)
		UpdateAlert(ctx context.Context, in interface{}) (interface{}, error)
		DeleteAlert(ctx context.Context, in interface{}) (interface{}, error)
		GetAlert(ctx context.Context, in interface{}) (interface{}, error)
		GetAlertList(ctx context.Context, in interface{}) (interface{}, error)
		ProcessAlert(ctx context.Context, in interface{}) (interface{}, error)
		CheckDataQuality(ctx context.Context, in interface{}) (interface{}, error)
		GetDataQualityReport(ctx context.Context, in interface{}) (interface{}, error)
		FixDataQualityIssues(ctx context.Context, in interface{}) (interface{}, error)
		GrantAnalyticsPermission(ctx context.Context, in interface{}) (interface{}, error)
		RevokeAnalyticsPermission(ctx context.Context, in interface{}) (interface{}, error)
		HasAnalyticsPermission(ctx context.Context, in interface{}) (interface{}, error)
		GetUserPermissions(ctx context.Context, in interface{}) (interface{}, error)
	}
	IDataQuality interface {
		// CheckDataQuality 检查数据质量
		CheckDataQuality(ctx context.Context, in *model.CheckDataQualityInput) (*model.CheckDataQualityOutput, error)
		// FixDataQualityIssues 修复数据质量问题
		FixDataQualityIssues(ctx context.Context, in *model.FixDataQualityIssuesInput) (*model.FixDataQualityIssuesOutput, error)
		// GetProductViewCount 获取产品浏览次数
		GetProductViewCount(ctx context.Context, productId uint64) (int, error)
	}
)

var (
	localAnalytics   IAnalytics
	localDataQuality IDataQuality
)

func Analytics() IAnalytics {
	if localAnalytics == nil {
		panic("implement not found for interface IAnalytics, forgot register?")
	}
	return localAnalytics
}

func RegisterAnalytics(i IAnalytics) {
	localAnalytics = i
}

func DataQuality() IDataQuality {
	if localDataQuality == nil {
		panic("implement not found for interface IDataQuality, forgot register?")
	}
	return localDataQuality
}

func RegisterDataQuality(i IDataQuality) {
	localDataQuality = i
}
