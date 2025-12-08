package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// 定时任务列表请求
	CronListReq struct {
		g.Meta  `method:"get" path:"/cron/list" summary:"获取定时任务列表" tags:"定时任务管理"`
		Page    int    `json:"page" dc:"页码" v:"min:1"`
		Size    int    `json:"size" dc:"每页数量" v:"min:1|max:100"`
		Status  string `json:"status" dc:"任务状态: enabled/disabled"`
		Type    string `json:"type" dc:"任务类型"`
		Keyword string `json:"keyword" dc:"关键词搜索"`
	}

	// 定时任务信息
	CronTaskInfo struct {
		Id           string     `json:"id" dc:"任务ID"`
		Name         string     `json:"name" dc:"任务名称"`
		Type         string     `json:"type" dc:"任务类型"`
		CronExpr     string     `json:"cronExpr" dc:"Cron表达式"`
		Description  string     `json:"description" dc:"任务描述"`
		Status       string     `json:"status" dc:"任务状态: enabled/disabled"`
		LastRunAt    *time.Time `json:"lastRunAt" dc:"最后执行时间"`
		NextRunAt    *time.Time `json:"nextRunAt" dc:"下次执行时间"`
		RunCount     int64      `json:"runCount" dc:"执行次数"`
		SuccessCount int64      `json:"successCount" dc:"成功次数"`
		FailCount    int64      `json:"failCount" dc:"失败次数"`
		Duration     int64      `json:"duration" dc:"最后执行时长(ms)"`
		CreatedAt    time.Time  `json:"createdAt" dc:"创建时间"`
	}

	// 定时任务列表响应
	CronListRes struct {
		List  []*CronTaskInfo `json:"list" dc:"任务列表"`
		Page  int             `json:"page" dc:"页码"`
		Size  int             `json:"size" dc:"每页数量"`
		Total int             `json:"total" dc:"总数量"`
	}

	// 获取定时任务详情请求
	CronDetailReq struct {
		g.Meta `method:"get" path:"/cron/detail" summary:"获取定时任务详情" tags:"定时任务管理"`
		Id     string `json:"id" dc:"任务ID" v:"required"`
	}

	// 定时任务详情响应
	CronDetailRes struct {
		*CronTaskInfo
		RecentExecutions []*TaskExecution `json:"recentExecutions" dc:"最近执行记录"`
		Config           *TaskConfig      `json:"config" dc:"任务配置"`
	}

	// 任务执行记录
	TaskExecution struct {
		Id        string     `json:"id" dc:"执行ID"`
		TaskId    string     `json:"taskId" dc:"任务ID"`
		Status    string     `json:"status" dc:"执行状态: running/success/failed"`
		StartAt   *time.Time `json:"startAt" dc:"开始时间"`
		EndAt     *time.Time `json:"endAt" dc:"结束时间"`
		Duration  int64      `json:"duration" dc:"执行时长(ms)"`
		Message   string     `json:"message" dc:"执行消息"`
		Error     string     `json:"error" dc:"错误信息"`
		CreatedAt time.Time  `json:"createdAt" dc:"创建时间"`
	}

	// 任务配置
	TaskConfig struct {
		Timeout    int    `json:"timeout" dc:"超时时间(秒)"`
		RetryCount int    `json:"retryCount" dc:"重试次数"`
		NotifyOn   string `json:"notifyOn" dc:"通知时机: failure/always"`
		Params     string `json:"params" dc:"任务参数(JSON)"`
	}

	// 执行定时任务请求
	CronExecuteReq struct {
		g.Meta `method:"post" path:"/cron/execute" summary:"手动执行定时任务" tags:"定时任务管理"`
		Id     string `json:"id" dc:"任务ID" v:"required"`
	}

	// 执行定时任务响应
	CronExecuteRes struct {
		ExecutionId string `json:"executionId" dc:"执行ID"`
		Message     string `json:"message" dc:"执行消息"`
	}

	// 启用/禁用定时任务请求
	CronToggleReq struct {
		g.Meta `method:"post" path:"/cron/toggle" summary:"启用/禁用定时任务" tags:"定时任务管理"`
		Id     string `json:"id" dc:"任务ID" v:"required"`
		Status string `json:"status" dc:"任务状态: enabled/disabled" v:"required|in:enabled,disabled"`
	}

	// 启用/禁用定时任务响应
	CronToggleRes struct {
		Message string `json:"message" dc:"操作消息"`
	}

	// 更新定时任务配置请求
	CronUpdateReq struct {
		g.Meta `method:"post" path:"/cron/update" summary:"更新定时任务配置" tags:"定时任务管理"`
		Id     string      `json:"id" dc:"任务ID" v:"required"`
		Config *TaskConfig `json:"config" dc:"任务配置" v:"required"`
	}

	// 更新定时任务配置响应
	CronUpdateRes struct {
		Message string `json:"message" dc:"操作消息"`
	}

	// 获取任务执行日志请求
	CronLogsReq struct {
		g.Meta  `method:"get" path:"/cron/logs" summary:"获取任务执行日志" tags:"定时任务管理"`
		TaskId  string     `json:"taskId" dc:"任务ID"`
		Status  string     `json:"status" dc:"执行状态: running/success/failed"`
		Page    int        `json:"page" dc:"页码" v:"min:1"`
		Size    int        `json:"size" dc:"每页数量" v:"min:1|max:100"`
		StartAt *time.Time `json:"startAt" dc:"开始时间"`
		EndAt   *time.Time `json:"endAt" dc:"结束时间"`
	}

	// 获取任务执行日志响应
	CronLogsRes struct {
		List  []*TaskExecution `json:"list" dc:"日志列表"`
		Page  int              `json:"page" dc:"页码"`
		Size  int              `json:"size" dc:"每页数量"`
		Total int              `json:"total" dc:"总数量"`
	}

	// 获取任务统计信息请求
	CronStatsReq struct {
		g.Meta `method:"get" path:"/cron/stats" summary:"获取定时任务统计信息" tags:"定时任务管理"`
	}

	// 任务统计信息
	TaskStats struct {
		TaskId      string     `json:"taskId" dc:"任务ID"`
		TaskName    string     `json:"taskName" dc:"任务名称"`
		TotalRuns   int64      `json:"totalRuns" dc:"总执行次数"`
		SuccessRuns int64      `json:"successRuns" dc:"成功次数"`
		FailedRuns  int64      `json:"failedRuns" dc:"失败次数"`
		SuccessRate float64    `json:"successRate" dc:"成功率"`
		AvgDuration float64    `json:"avgDuration" dc:"平均执行时长(ms)"`
		LastRunAt   *time.Time `json:"lastRunAt" dc:"最后执行时间"`
		NextRunAt   *time.Time `json:"nextRunAt" dc:"下次执行时间"`
	}

	// 获取任务统计信息响应
	CronStatsRes struct {
		Summary    *SummaryStats `json:"summary" dc:"汇总统计"`
		TodayStats []*TaskStats  `json:"todayStats" dc:"今日统计"`
		WeekStats  []*TaskStats  `json:"weekStats" dc:"本周统计"`
		MonthStats []*TaskStats  `json:"monthStats" dc:"本月统计"`
	}

	// 汇总统计
	SummaryStats struct {
		TotalTasks    int64   `json:"totalTasks" dc:"总任务数"`
		EnabledTasks  int64   `json:"enabledTasks" dc:"启用的任务数"`
		DisabledTasks int64   `json:"disabledTasks" dc:"禁用的任务数"`
		TotalRuns     int64   `json:"totalRuns" dc:"总执行次数"`
		SuccessRate   float64 `json:"successRate" dc:"总体成功率"`
		RunningTasks  int64   `json:"runningTasks" dc:"正在运行的任务数"`
	}
)
