package tasks

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
)

// 任务监控器
type TaskMonitor struct {
	taskMetrics     map[string]*TaskMetrics
	mu              sync.RWMutex
	alertChannel    chan *Alert
	alertRules      []*AlertRule
	performanceData map[string][]*PerformanceRecord
	perfMu          sync.RWMutex
}

// 任务指标
type TaskMetrics struct {
	TaskId       string
	TaskName     string
	LastRunAt    *time.Time
	NextRunAt    *time.Time
	RunningCount int64
	TotalRuns    int64
	SuccessCount int64
	FailCount    int64
	AvgDuration  float64
	MaxDuration  int64
	MinDuration  int64
	LastStatus   string
	LastError    string
	LastErrorAt  *time.Time
	IsRunning    bool
	StartAt      *time.Time
	HealthScore  float64 // 健康评分 0-100
	Trend        string  // 趋势: up/down/stable
}

// 性能记录
type PerformanceRecord struct {
	Timestamp *time.Time
	Duration  int64
	Status    string
	Memory    int64
	CPU       float64
}

// 告警
type Alert struct {
	Id        string
	TaskId    string
	TaskName  string
	Level     string // info/warning/error/critical
	Title     string
	Message   string
	Timestamp *time.Time
	Data      map[string]interface{}
	IsRead    bool
	Handled   bool
}

// 告警规则
type AlertRule struct {
	Id        string
	Name      string
	TaskId    string // 空表示全局规则
	Condition string
	Threshold float64
	Duration  time.Duration
	Level     string
	Enabled   bool
	CreatedAt time.Time
}

var (
	globalMonitor *TaskMonitor
	monitorOnce   sync.Once
)

// GetMonitor 获取全局监控器实例（单例）
func GetTaskMonitor() *TaskMonitor {
	monitorOnce.Do(func() {
		globalMonitor = &TaskMonitor{
			taskMetrics:     make(map[string]*TaskMetrics),
			alertChannel:    make(chan *Alert, 1000),
			performanceData: make(map[string][]*PerformanceRecord),
			alertRules:      initDefaultAlertRules(),
		}
		go globalMonitor.startAlertProcessor()
	})
	return globalMonitor
}

// 初始化默认告警规则
func initDefaultAlertRules() []*AlertRule {
	now := time.Now()
	rules := []*AlertRule{
		{
			Id:        "task_failure_rate",
			Name:      "任务失败率过高",
			Condition: "failureRate",
			Threshold: 20.0, // 失败率超过20%
			Duration:  5 * time.Minute,
			Level:     "warning",
			Enabled:   true,
			CreatedAt: now,
		},
		{
			Id:        "taskTimeout",
			Name:      "任务执行超时",
			Condition: "timeout",
			Threshold: 300.0, // 超过5分钟
			Duration:  0,
			Level:     "error",
			Enabled:   true,
			CreatedAt: now,
		},
		{
			Id:        "task_not_running",
			Name:      "任务长时间未运行",
			Condition: "notRunning",
			Threshold: 3600.0, // 超过1小时
			Duration:  0,
			Level:     "critical",
			Enabled:   true,
			CreatedAt: now,
		},
		{
			Id:        "performance_degradation",
			Name:      "性能下降",
			Condition: "performance",
			Threshold: 50.0, // 性能下降超过50%
			Duration:  10 * time.Minute,
			Level:     "warning",
			Enabled:   true,
			CreatedAt: now,
		},
	}
	return rules
}

// StartTask 开始任务监控
func (m *TaskMonitor) StartTask(ctx context.Context, taskId, taskName string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	metrics, exists := m.taskMetrics[taskId]
	if !exists {
		metrics = &TaskMetrics{
			TaskId:      taskId,
			TaskName:    taskName,
			MinDuration: int64(^uint64(0) >> 1), // 最大值
			HealthScore: 100.0,
			Trend:       "stable",
		}
		m.taskMetrics[taskId] = metrics
	}

	now := time.Now()
	metrics.IsRunning = true
	metrics.StartAt = &now
	metrics.RunningCount++

	g.Log().Infof(ctx, "任务开始监控: %s", taskName)
}

// EndTask 结束任务监控
func (m *TaskMonitor) EndTask(ctx context.Context, taskId string, success bool, duration int64, errorMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	metrics, exists := m.taskMetrics[taskId]
	if !exists {
		return
	}

	now := time.Now()
	metrics.IsRunning = false
	metrics.LastRunAt = &now
	metrics.TotalRuns++
	metrics.LastStatus = "success"
	if success {
		metrics.SuccessCount++
	} else {
		metrics.FailCount++
		metrics.LastStatus = "failed"
		metrics.LastError = errorMsg
		now := time.Now()
		metrics.LastErrorAt = &now
	}

	// 更新性能指标
	m.updatePerformanceMetrics(metrics, duration)

	// 记录性能数据
	m.recordPerformance(taskId, duration, metrics.LastStatus)

	// 计算健康评分
	m.calculateHealthScore(metrics)

	// 检查告警
	m.checkAlerts(ctx, taskId, metrics)

	g.Log().Infof(ctx, "任务监控结束: %s, 耗时: %dms, 成功: %t", metrics.TaskName, duration, success)
}

// updatePerformanceMetrics 更新性能指标
func (m *TaskMonitor) updatePerformanceMetrics(metrics *TaskMetrics, duration int64) {
	// 更新平均耗时
	if metrics.TotalRuns == 1 {
		metrics.AvgDuration = float64(duration)
	} else {
		metrics.AvgDuration = (metrics.AvgDuration*float64(metrics.TotalRuns-1) + float64(duration)) / float64(metrics.TotalRuns)
	}

	// 更新最大最小耗时
	if duration > metrics.MaxDuration {
		metrics.MaxDuration = duration
	}
	if duration < metrics.MinDuration {
		metrics.MinDuration = duration
	}

	// 计算趋势
	if metrics.TotalRuns > 5 {
		if duration > int64(metrics.AvgDuration*1.2) {
			metrics.Trend = "up"
		} else if duration < int64(metrics.AvgDuration*0.8) {
			metrics.Trend = "down"
		} else {
			metrics.Trend = "stable"
		}
	}
}

// recordPerformance 记录性能数据
func (m *TaskMonitor) recordPerformance(taskId string, duration int64, status string) {
	m.perfMu.Lock()
	defer m.perfMu.Unlock()

	if _, exists := m.performanceData[taskId]; !exists {
		m.performanceData[taskId] = []*PerformanceRecord{}
	}

	now := time.Now()
	record := &PerformanceRecord{
		Timestamp: &now,
		Duration:  duration,
		Status:    status,
		Memory:    int64(grand.N(100, 500)),         // 模拟内存使用
		CPU:       float64(grand.N(10, 80)) / 100.0, // 模拟CPU使用率
	}

	m.performanceData[taskId] = append(m.performanceData[taskId], record)

	// 保留最近100条记录
	if len(m.performanceData[taskId]) > 100 {
		m.performanceData[taskId] = m.performanceData[taskId][1:]
	}
}

// calculateHealthScore 计算健康评分
func (m *TaskMonitor) calculateHealthScore(metrics *TaskMetrics) {
	if metrics.TotalRuns == 0 {
		metrics.HealthScore = 100.0
		return
	}

	// 成功率权重 (40%)
	successRate := float64(metrics.SuccessCount) / float64(metrics.TotalRuns) * 100
	successScore := successRate * 0.4

	// 耗时稳定性权重 (30%)
	durationScore := 100.0
	if metrics.AvgDuration > 0 {
		// 如果耗时持续增长，降低评分
		if metrics.Trend == "up" {
			durationScore = 70.0
		} else if metrics.Trend == "down" {
			durationScore = 100.0
		} else {
			durationScore = 85.0
		}
	}
	durationScore = durationScore * 0.3

	// 错误频率权重 (20%)
	errorScore := 100.0
	if metrics.TotalRuns > 10 {
		recentErrors := 0
		// 检查最近10次的错误情况
		for i := len(m.performanceData[metrics.TaskId]) - 10; i < len(m.performanceData[metrics.TaskId]) && i >= 0; i++ {
			if m.performanceData[metrics.TaskId][i].Status == "failed" {
				recentErrors++
			}
		}
		errorScore = (10.0 - float64(recentErrors)) * 10.0
	}
	errorScore = errorScore * 0.2

	// 运行状态权重 (10%)
	runningScore := 100.0
	if metrics.IsRunning {
		runningScore = 90.0 // 正在运行时略微降低评分
	}
	if time.Since(*metrics.LastRunAt) > time.Hour*24 {
		runningScore = 50.0 // 长时间未运行
	}
	runningScore = runningScore * 0.1

	metrics.HealthScore = successScore + durationScore + errorScore + runningScore
	if metrics.HealthScore < 0 {
		metrics.HealthScore = 0
	}
	if metrics.HealthScore > 100 {
		metrics.HealthScore = 100
	}
}

// checkAlerts 检查告警条件
func (m *TaskMonitor) checkAlerts(ctx context.Context, taskId string, metrics *TaskMetrics) {
	for _, rule := range m.alertRules {
		if !rule.Enabled {
			continue
		}

		// 全局规则或特定任务的规则
		if rule.TaskId != "" && rule.TaskId != taskId {
			continue
		}

		alert := m.evaluateAlertRule(rule, metrics)
		if alert != nil {
			m.sendAlert(ctx, alert)
		}
	}
}

// evaluateAlertRule 评估告警规则
func (m *TaskMonitor) evaluateAlertRule(rule *AlertRule, metrics *TaskMetrics) *Alert {
	switch rule.Condition {
	case "failureRate":
		if metrics.TotalRuns >= 10 {
			failureRate := float64(metrics.FailCount) / float64(metrics.TotalRuns) * 100
			if failureRate > rule.Threshold {
				now := time.Now()
				return &Alert{
					Id:        fmt.Sprintf("alert_%d", now.UnixNano()),
					TaskId:    metrics.TaskId,
					TaskName:  metrics.TaskName,
					Level:     rule.Level,
					Title:     rule.Name,
					Timestamp: &now,
					Message:   fmt.Sprintf("任务失败率 %.1f%% 超过阈值 %.1f%%", failureRate, rule.Threshold),
					Data: map[string]interface{}{
						"failureRate": failureRate,
						"threshold":   rule.Threshold,
					},
				}
			}
		}

	case "timeout":
		if metrics.MaxDuration > int64(rule.Threshold) {
			now := time.Now()
			return &Alert{
				Id:        fmt.Sprintf("alert_%d", now.UnixNano()),
				TaskId:    metrics.TaskId,
				TaskName:  metrics.TaskName,
				Level:     rule.Level,
				Title:     rule.Name,
				Message:   fmt.Sprintf("任务最大执行时间 %dms 超过阈值 %.0fms", metrics.MaxDuration, rule.Threshold),
				Timestamp: &now,
				Data: map[string]interface{}{
					"maxDuration": metrics.MaxDuration,
					"threshold":   rule.Threshold,
				},
			}
		}

	case "notRunning":
		if !metrics.LastRunAt.IsZero() && time.Since(*metrics.LastRunAt) > time.Duration(rule.Threshold)*time.Second {
			now := time.Now()
			return &Alert{
				Id:        fmt.Sprintf("alert_%d", time.Now().UnixNano()),
				TaskId:    metrics.TaskId,
				TaskName:  metrics.TaskName,
				Level:     rule.Level,
				Title:     rule.Name,
				Message:   fmt.Sprintf("任务已 %.0f 小时未运行", time.Since(*metrics.LastRunAt).Hours()),
				Timestamp: &now,
				Data: map[string]interface{}{
					"last_run_At": metrics.LastRunAt,
					"threshold":   rule.Threshold,
				},
			}
		}

	case "performance":
		// 检查最近性能是否有明显下降
		records := m.performanceData[metrics.TaskId]
		if len(records) >= 10 {
			recentAvg := 0.0
			for i := len(records) - 5; i < len(records); i++ {
				recentAvg += float64(records[i].Duration)
			}
			recentAvg /= 5

			olderAvg := 0.0
			for i := len(records) - 10; i < len(records)-5; i++ {
				olderAvg += float64(records[i].Duration)
			}
			olderAvg /= 5

			if olderAvg > 0 {
				degradation := (recentAvg - olderAvg) / olderAvg * 100
				if degradation > rule.Threshold {
					now := time.Now()
					return &Alert{
						Id:        fmt.Sprintf("alert_%d", now.UnixNano()),
						TaskId:    metrics.TaskId,
						TaskName:  metrics.TaskName,
						Level:     rule.Level,
						Title:     rule.Name,
						Message:   fmt.Sprintf("任务性能下降 %.1f%%", degradation),
						Timestamp: &now,
						Data: map[string]interface{}{
							"degradation": degradation,
							"recent_avg":  recentAvg,
							"older_avg":   olderAvg,
						},
					}
				}
			}
		}
	}

	return nil
}

// sendAlert 发送告警
func (m *TaskMonitor) sendAlert(ctx context.Context, alert *Alert) {
	select {
	case m.alertChannel <- alert:
		g.Log().Errorf(ctx, "告警触发: [%s] %s - %s", alert.Level, alert.Title, alert.Message)
	default:
		g.Log().Warningf(ctx, "告警队列已满，丢弃告警: %s", alert.Title)
	}
}

// startAlertProcessor 启动告警处理器
func (m *TaskMonitor) startAlertProcessor() {
	for alert := range m.alertChannel {
		// 这里可以实现告警通知逻辑，如发送邮件、短信、webhook等
		m.processAlert(alert)
	}
}

// processAlert 处理告警
func (m *TaskMonitor) processAlert(alert *Alert) {
	// 简化处理，只记录到日志
	g.Log().Errorf(context.Background(), "处理告警: %s - %s", alert.Title, alert.Message)

	// 在实际应用中，这里可以：
	// 1. 发送邮件通知
	// 2. 发送短信通知
	// 3. 发送钉钉/企业微信通知
	// 4. 调用webhook
	// 5. 存储到数据库
}

// GetMetrics 获取任务指标
func (m *TaskMonitor) GetMetrics(taskId string) *TaskMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if metrics, exists := m.taskMetrics[taskId]; exists {
		// 返回副本避免并发问题
		copy := *metrics
		return &copy
	}
	return nil
}

// GetAllMetrics 获取所有任务指标
func (m *TaskMonitor) GetAllMetrics() map[string]*TaskMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*TaskMetrics)
	for id, metrics := range m.taskMetrics {
		copy := *metrics
		result[id] = &copy
	}
	return result
}

// GetPerformanceData 获取性能数据
func (m *TaskMonitor) GetPerformanceData(taskId string, limit int) []*PerformanceRecord {
	m.perfMu.RLock()
	defer m.perfMu.RUnlock()

	records, exists := m.performanceData[taskId]
	if !exists {
		return []*PerformanceRecord{}
	}

	if limit > 0 && len(records) > limit {
		return records[len(records)-limit:]
	}

	result := make([]*PerformanceRecord, len(records))
	copy(result, records)
	return result
}

// GetAlerts 获取告警列表
func (m *TaskMonitor) GetAlerts(limit int) []*Alert {
	// 这里简化处理，实际应用中应该从数据库或存储中获取
	pastTime := time.Now().Add(-30 * time.Minute)
	alerts := []*Alert{
		{
			Id:        "sample_1",
			TaskId:    "orderAutoClose",
			TaskName:  "订单自动关闭",
			Level:     "warning",
			Title:     "任务失败率过高",
			Message:   "最近1小时任务失败率达到25%",
			Timestamp: &pastTime,
			IsRead:    false,
			Handled:   false,
		},
	}

	if limit > 0 && len(alerts) > limit {
		alerts = alerts[:limit]
	}

	return alerts
}

// GenerateReport 生成监控报告
func (m *TaskMonitor) GenerateReport(ctx context.Context) *MonitorReport {
	metrics := m.GetAllMetrics()

	now := time.Now()
	report := &MonitorReport{
		GeneratedAt:    &now,
		TotalTasks:     len(metrics),
		RunningTasks:   0,
		HealthyTasks:   0,
		WarningTasks:   0,
		CriticalTasks:  0,
		OverallHealth:  0.0,
		TaskSummary:    make([]*TaskSummary, 0),
		RecentAlerts:   m.GetAlerts(10),
		PerformanceTop: m.getTopPerformers(),
	}

	var totalHealth float64
	for _, metric := range metrics {
		summary := &TaskSummary{
			TaskId:      metric.TaskId,
			TaskName:    metric.TaskName,
			HealthScore: metric.HealthScore,
			LastRunAt:   metric.LastRunAt,
			Status:      "normal",
		}

		if metric.IsRunning {
			summary.Status = "running"
			report.RunningTasks++
		} else if metric.HealthScore >= 80 {
			summary.Status = "healthy"
			report.HealthyTasks++
		} else if metric.HealthScore >= 60 {
			summary.Status = "warning"
			report.WarningTasks++
		} else {
			summary.Status = "critical"
			report.CriticalTasks++
		}

		report.TaskSummary = append(report.TaskSummary, summary)
		totalHealth += metric.HealthScore
	}

	if len(metrics) > 0 {
		report.OverallHealth = totalHealth / float64(len(metrics))
	}

	return report
}

// MonitorReport 监控报告
type MonitorReport struct {
	GeneratedAt    *time.Time     `json:"generatedAt"`
	TotalTasks     int            `json:"totalTasks"`
	RunningTasks   int            `json:"runningTasks"`
	HealthyTasks   int            `json:"healthyTasks"`
	WarningTasks   int            `json:"warningTasks"`
	CriticalTasks  int            `json:"criticalTasks"`
	OverallHealth  float64        `json:"overallHealth"`
	TaskSummary    []*TaskSummary `json:"taskSummary"`
	RecentAlerts   []*Alert       `json:"recentAlerts"`
	PerformanceTop []*TaskSummary `json:"performanceTop"`
}

// TaskSummary 任务摘要
type TaskSummary struct {
	TaskId      string     `json:"taskId"`
	TaskName    string     `json:"taskName"`
	HealthScore float64    `json:"healthScore"`
	LastRunAt   *time.Time `json:"lastRunAt"`
	Status      string     `json:"status"`
}

// getTopPerformers 获取性能最佳的任务
func (m *TaskMonitor) getTopPerformers() []*TaskSummary {
	metrics := m.GetAllMetrics()

	var performers []*TaskSummary
	for _, metric := range metrics {
		if metric.TotalRuns >= 5 { // 至少执行过5次
			performers = append(performers, &TaskSummary{
				TaskId:      metric.TaskId,
				TaskName:    metric.TaskName,
				HealthScore: metric.HealthScore,
				LastRunAt:   metric.LastRunAt,
				Status:      "top",
			})
		}
	}

	// 按健康评分排序，取前5名
	for i := 0; i < len(performers)-1; i++ {
		for j := i + 1; j < len(performers); j++ {
			if performers[i].HealthScore < performers[j].HealthScore {
				performers[i], performers[j] = performers[j], performers[i]
			}
		}
	}

	if len(performers) > 5 {
		performers = performers[:5]
	}

	return performers
}
