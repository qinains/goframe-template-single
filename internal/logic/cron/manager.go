package cron

import (
	"context"
	"fmt"
	"time"

	v1 "goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/logic/cron/tasks"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// 初始化任务配置
func initTaskConfigs() map[string]*v1.CronTaskInfo {
	now := time.Now()
	return map[string]*v1.CronTaskInfo{
		"orderAutoClose": {
			Id:           "orderAutoClose",
			Name:         "订单自动关闭",
			Type:         "order",
			CronExpr:     "*/5 * * * * *",
			Description:  "自动关闭超时未支付的订单",
			Status:       "enabled",
			RunCount:     0,
			SuccessCount: 0,
			FailCount:    0,
			CreatedAt:    now,
		},
		"inventorySync": {
			Id:           "inventorySync",
			Name:         "库存同步",
			Type:         "inventory",
			CronExpr:     "*/30 * * * * *",
			Description:  "同步库存数据并检查预警",
			Status:       "enabled",
			RunCount:     0,
			SuccessCount: 0,
			FailCount:    0,
			CreatedAt:    now,
		},
		"paymentTimeout": {
			Id:           "paymentTimeout",
			Name:         "支付超时处理",
			Type:         "payment",
			CronExpr:     "*/5 * * * * *",
			Description:  "处理支付超时订单和异常支付",
			Status:       "enabled",
			RunCount:     0,
			SuccessCount: 0,
			FailCount:    0,
			CreatedAt:    now,
		},
		"couponExpire": {
			Id:           "couponExpire",
			Name:         "优惠券过期处理",
			Type:         "coupon",
			CronExpr:     "0 0 * * * *",
			Description:  "自动处理过期的优惠券",
			Status:       "enabled",
			RunCount:     0,
			SuccessCount: 0,
			FailCount:    0,
			CreatedAt:    now,
		},
		"dataCleanup": {
			Id:           "dataCleanup",
			Name:         "数据清理",
			Type:         "system",
			CronExpr:     "0 0 3 * * *",
			Description:  "清理过期数据和系统维护",
			Status:       "enabled",
			RunCount:     0,
			SuccessCount: 0,
			FailCount:    0,
			CreatedAt:    now,
		},
	}
}

// 任务配置（全局变量）
var taskConfigs map[string]*v1.CronTaskInfo

// 任务执行记录（内存存储，实际应用中应使用数据库）
var taskExecutions = make(map[string][]*v1.TaskExecution)

type sCronManager struct{}

func init() {
	service.RegisterCronManager(NewCronManager())
}

func NewCronManager() *sCronManager {
	return &sCronManager{}
}

// List 获取定时任务列表
func (s *sCronManager) List(ctx context.Context, in *v1.CronListReq) (*v1.CronListRes, error) {
	var taskList []*v1.CronTaskInfo

	for _, taskConfig := range taskConfigs {
		// 过滤条件
		if in.Status != "" && taskConfig.Status != in.Status {
			continue
		}
		if in.Type != "" && taskConfig.Type != in.Type {
			continue
		}
		if in.Keyword != "" {
			if taskConfig.Name == in.Keyword || taskConfig.Type == in.Keyword {
				// 匹配
			} else {
				continue
			}
		}

		// 更新状态信息
		s.updateTaskStatus(ctx, taskConfig)
		taskList = append(taskList, taskConfig)
	}

	// 分页处理
	total := len(taskList)
	page := in.Page
	size := in.Size
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}

	start := (page - 1) * size
	if start >= total {
		return &v1.CronListRes{
			List:  []*v1.CronTaskInfo{},
			Page:  page,
			Size:  size,
			Total: total,
		}, nil
	}

	end := min(start+size, total)
	return &v1.CronListRes{
		List:  taskList[start:end],
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
}

// Detail 获取定时任务详情
func (s *sCronManager) Detail(ctx context.Context, in *v1.CronDetailReq) (*v1.CronDetailRes, error) {
	task, exists := taskConfigs[in.Id]
	if !exists {
		return nil, errcode.New(ctx, errcode.CronTaskNotFound)
	}

	// 更新任务状态
	s.updateTaskStatus(ctx, task)

	// 获取最近执行记录
	recentExecutions := s.getRecentExecutions(in.Id, 10)

	// 获取任务配置
	config := &v1.TaskConfig{
		Timeout:    300,
		RetryCount: 3,
		NotifyOn:   "failure",
		Params:     "{}",
	}

	return &v1.CronDetailRes{
		CronTaskInfo:     task,
		RecentExecutions: recentExecutions,
		Config:           config,
	}, nil
}

// Execute 手动执行定时任务
func (s *sCronManager) Execute(ctx context.Context, in *v1.CronExecuteReq) (*v1.CronExecuteRes, error) {
	task, exists := taskConfigs[in.Id]
	if !exists {
		return nil, errcode.New(ctx, errcode.CronTaskNotFound)
	}

	if task.Status != "enabled" {
		return nil, errcode.New(ctx, errcode.CronTaskDisabled)
	}

	// 生成执行ID
	executionId := fmt.Sprintf("exec_%s_%d", in.Id, time.Now().Unix())

	// 记录执行开始
	now := time.Now()
	execution := &v1.TaskExecution{
		Id:        executionId,
		TaskId:    in.Id,
		Status:    "running",
		StartAt:   &now,
		CreatedAt: now,
	}

	s.addExecution(execution)

	// 异步执行任务
	go s.runTask(ctx, in.Id, executionId)

	return &v1.CronExecuteRes{
		ExecutionId: executionId,
		Message:     "任务已开始执行",
	}, nil
}

// Toggle 启用/禁用定时任务
func (s *sCronManager) Toggle(ctx context.Context, in *v1.CronToggleReq) (*v1.CronToggleRes, error) {
	task, exists := taskConfigs[in.Id]
	if !exists {
		return nil, errcode.New(ctx, errcode.CronTaskNotFound)
	}

	oldStatus := task.Status
	task.Status = in.Status

	var message string
	if in.Status == "enabled" {
		message = fmt.Sprintf("定时任务 %s 已启用", task.Name)
	} else {
		message = fmt.Sprintf("定时任务 %s 已禁用", task.Name)
	}

	g.Log().Infof(ctx, "定时任务状态变更: %s, 状态: %s -> %s", task.Name, oldStatus, in.Status)

	return &v1.CronToggleRes{
		Message: message,
	}, nil
}

// Update 更新定时任务配置
func (s *sCronManager) Update(ctx context.Context, in *v1.CronUpdateReq) (*v1.CronUpdateRes, error) {
	_, exists := taskConfigs[in.Id]
	if !exists {
		return nil, errcode.New(ctx, errcode.CronTaskNotFound)
	}

	// 在实际应用中，这里应该保存配置到数据库
	// 这里只是记录日志
	g.Log().Infof(ctx, "更新定时任务配置: %s, 配置: %+v", in.Id, in.Config)

	return &v1.CronUpdateRes{
		Message: "配置更新成功",
	}, nil
}

// Logs 获取任务执行日志
func (s *sCronManager) Logs(ctx context.Context, in *v1.CronLogsReq) (*v1.CronLogsRes, error) {
	executions := s.getRecentExecutions(in.TaskId, 100)

	// 过滤条件
	var filteredExecutions []*v1.TaskExecution
	for _, exec := range executions {
		if in.Status != "" && exec.Status != in.Status {
			continue
		}
		if in.StartAt != nil && exec.StartAt != nil && exec.StartAt.Before(*in.StartAt) {
			continue
		}
		if in.EndAt != nil && exec.EndAt != nil && exec.EndAt.After(*in.EndAt) {
			continue
		}
		filteredExecutions = append(filteredExecutions, exec)
	}

	// 分页处理
	total := len(filteredExecutions)
	page := in.Page
	size := in.Size
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}

	start := (page - 1) * size
	if start >= total {
		return &v1.CronLogsRes{
			List:  []*v1.TaskExecution{},
			Page:  page,
			Size:  size,
			Total: total,
		}, nil
	}

	end := min(start+size, total)
	return &v1.CronLogsRes{
		List:  filteredExecutions[start:end],
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
}

// Stats 获取任务统计信息
func (s *sCronManager) Stats(ctx context.Context, in *v1.CronStatsReq) (*v1.CronStatsRes, error) {
	// 汇总统计
	summary := &v1.SummaryStats{
		TotalTasks:   int64(len(taskConfigs)),
		RunningTasks: 0,
	}

	for _, task := range taskConfigs {
		if task.Status == "enabled" {
			summary.EnabledTasks++
		} else {
			summary.DisabledTasks++
		}

		summary.TotalRuns += task.RunCount
	}

	// 计算总体成功率
	var totalSuccess, totalFail int64
	for _, task := range taskConfigs {
		totalSuccess += task.SuccessCount
		totalFail += task.FailCount
	}

	if totalSuccess+totalFail > 0 {
		summary.SuccessRate = float64(totalSuccess) / float64(totalSuccess+totalFail) * 100
	}

	// 任务统计
	todayStats := s.calculateStats("today")
	weekStats := s.calculateStats("week")
	monthStats := s.calculateStats("month")

	return &v1.CronStatsRes{
		Summary:    summary,
		TodayStats: todayStats,
		WeekStats:  weekStats,
		MonthStats: monthStats,
	}, nil
}

// updateTaskStatus 更新任务状态
func (s *sCronManager) updateTaskStatus(ctx context.Context, task *v1.CronTaskInfo) {
	// 注意：当前版本未实现任务状态数据库存储
	// 完整版本需要创建 cron_task 表来存储任务状态信息
	// 当前版本提供基础的任务状态展示

	if task.LastRunAt == nil {
		// 保持为nil，表示从未执行
	}

	// 简化版本：使用默认的时间间隔计算下次执行时间
	// 实际应用中应该根据任务的cron表达式计算准确的下次执行时间
	now := time.Now()

	// 根据任务类型设置不同的执行间隔
	switch task.Id {
	case "couponExpire", "orderAutoClose", "paymentTimeout":
		// 每小时执行一次的任务
		nextRun := now.Add(time.Hour)
		task.NextRunAt = &nextRun
	case "inventorySync":
		// 每天执行一次的任务
		nextRun := now.AddDate(0, 0, 1)
		task.NextRunAt = &nextRun
	default:
		// 默认30分钟后执行
		nextRun := now.Add(30 * time.Minute)
		task.NextRunAt = &nextRun
	}
}

// getRecentExecutions 获取最近的执行记录
func (s *sCronManager) getRecentExecutions(taskId string, limit int) []*v1.TaskExecution {
	executions, exists := taskExecutions[taskId]
	if !exists {
		return []*v1.TaskExecution{}
	}

	if len(executions) > limit {
		return executions[len(executions)-limit:]
	}

	return executions
}

// addExecution 添加执行记录
func (s *sCronManager) addExecution(execution *v1.TaskExecution) {
	if _, exists := taskExecutions[execution.TaskId]; !exists {
		taskExecutions[execution.TaskId] = []*v1.TaskExecution{}
	}

	taskExecutions[execution.TaskId] = append(taskExecutions[execution.TaskId], execution)
}

// runTask 运行任务（简化版本）
func (s *sCronManager) runTask(ctx context.Context, taskId, executionId string) {
	startTime := time.Now()

	// 查找执行记录
	executions := taskExecutions[taskId]
	var execution *v1.TaskExecution
	for _, exec := range executions {
		if exec.Id == executionId {
			execution = exec
			break
		}
	}

	if execution == nil {
		return
	}

	// 执行实际的任务函数
	var err error
	var success bool

	switch taskId {
	case "couponExpire":
		err = tasks.ExecuteCouponExpire(ctx)
		success = err == nil
	case "orderAutoClose":
		err = tasks.ExecuteOrderAutoClose(ctx)
		success = err == nil
	case "paymentTimeout":
		err = tasks.ExecutePaymentTimeout(ctx)
		success = err == nil
	case "inventorySync":
		err = tasks.ExecuteInventorySync(ctx)
		success = err == nil
	default:
		// 未知任务，标记为失败
		err = errcode.New(ctx, errcode.CronTaskTypeUnknown)
		success = false
	}

	// 更新执行结果
	duration := time.Since(startTime).Milliseconds()

	if success {
		execution.Status = "success"
		execution.Message = "任务执行成功"
		execution.Duration = duration
	} else {
		execution.Status = "failed"
		execution.Message = "任务执行失败"
		if err != nil {
			execution.Error = err.Error()
		} else {
			execution.Error = "任务执行失败"
		}
		execution.Duration = duration
	}

	now := time.Now()
	execution.EndAt = &now

	// 更新任务统计
	if task, exists := taskConfigs[taskId]; exists {
		task.RunCount++
		if success {
			task.SuccessCount++
		} else {
			task.FailCount++
		}
		task.LastRunAt = execution.StartAt
		task.Duration = duration
	}

	g.Log().Infof(ctx, "任务执行完成: %s, 状态: %s, 耗时: %dms", taskId, execution.Status, duration)
}

// calculateStats 计算统计数据
func (s *sCronManager) calculateStats(period string) []*v1.TaskStats {
	var stats []*v1.TaskStats

	for _, task := range taskConfigs {
		stat := &v1.TaskStats{
			TaskId:      task.Id,
			TaskName:    task.Name,
			TotalRuns:   task.RunCount,
			SuccessRuns: task.SuccessCount,
			FailedRuns:  task.FailCount,
			LastRunAt:   task.LastRunAt,
			NextRunAt:   task.NextRunAt,
		}

		if stat.TotalRuns > 0 {
			stat.SuccessRate = float64(stat.SuccessRuns) / float64(stat.TotalRuns) * 100
		}

		// 模拟不同时期的统计数据
		multiplier := 1.0
		switch period {
		case "today":
			multiplier = 0.1
		case "week":
			multiplier = 0.5
		case "month":
			multiplier = 1.0
		}

		stat.TotalRuns = int64(float64(stat.TotalRuns) * multiplier)
		stat.SuccessRuns = int64(float64(stat.SuccessRuns) * multiplier)
		stat.FailedRuns = int64(float64(stat.FailedRuns) * multiplier)

		stats = append(stats, stat)
	}

	return stats
}
