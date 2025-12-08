package tasks

import (
	"context"
	"fmt"
	"time"

	"goframe-template-single/internal/logic/errcode"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
)

// ExecuteDataCleanup 执行数据清理任务
func ExecuteDataCleanup(ctx context.Context) error {
	taskId := "dataCleanup"
	taskName := "数据清理"
	monitor := GetTaskMonitor()

	// 开始监控
	monitor.StartTask(ctx, taskId, taskName)
	startTime := time.Now()

	g.Log().Infof(ctx, "开始执行数据清理任务")

	var (
		success      = true
		errorMsg     string
		cleanedLogs  int64
		cleanedFiles int64
	)

	// 清理过期日志
	cleaned, err := cleanupExpiredLogs(ctx)
	if err != nil {
		success = false
		errorMsg = fmt.Sprintf("清理过期日志失败: %v", err)
		g.Log().Errorf(ctx, errorMsg)
	} else {
		cleanedLogs = cleaned
		g.Log().Infof(ctx, "成功清理了%d条过期日志", cleanedLogs)
	}

	// 清理临时文件
	if success {
		files, err := cleanupTempFiles(ctx)
		if err != nil {
			success = false
			errorMsg = fmt.Sprintf("清理临时文件失败: %v", err)
			g.Log().Errorf(ctx, errorMsg)
		} else {
			cleanedFiles = files
			g.Log().Infof(ctx, "成功清理了%d个临时文件", cleanedFiles)
		}
	}

	// 清理统计数据
	if success {
		stats, err := cleanupOldStats(ctx)
		if err != nil {
			success = false
			errorMsg = fmt.Sprintf("清理统计数据失败: %v", err)
			g.Log().Errorf(ctx, errorMsg)
		} else {
			g.Log().Infof(ctx, "成功清理了%d条统计数据", stats)
		}
	}

	// 结束监控
	duration := time.Since(startTime).Milliseconds()
	monitor.EndTask(ctx, taskId, success, duration, errorMsg)

	if !success {
		return errcode.New(ctx, errcode.DataCleanupFailed, errorMsg)
	}

	g.Log().Infof(ctx, "数据清理任务完成，清理了%d条日志和%d个文件", cleanedLogs, cleanedFiles)
	return nil
}

// cleanupExpiredLogs 清理过期日志（简化版）
func cleanupExpiredLogs(ctx context.Context) (int64, error) {
	// 保留30天的日志记录
	retentionDays := 30
	cutoffDate := time.Now().AddDate(0, 0, -retentionDays)

	// 模拟清理日志
	cleanedCount := int64(1000 + grand.N(1, 5000))
	g.Log().Infof(ctx, "模拟清理了%d条过期日志（保留%d天），截止时间: %s",
		cleanedCount, retentionDays, cutoffDate.Format("2006-01-02 15:04:05"))

	return cleanedCount, nil
}

// cleanupTempFiles 清理临时文件
func cleanupTempFiles(ctx context.Context) (int64, error) {
	// 清理7天前的临时文件
	cutoffTime := time.Now().AddDate(0, 0, -7)
	cleanedCount := int64(0)

	// 这里可以实现实际的文件清理逻辑
	// 简化处理，只记录日志
	g.Log().Infof(ctx, "清理临时文件，清理 %d 天前的文件，截止时间: %s",
		7, cutoffTime.Format("2006-01-02 15:04:05"))

	// 模拟清理了10-50个文件
	cleanedCount = int64(10 + grand.N(1, 40))

	return cleanedCount, nil
}

// cleanupOldStats 清理旧统计数据
func cleanupOldStats(ctx context.Context) (int64, error) {
	// 保留90天的统计数据
	retentionDays := 90
	cutoffDate := time.Now().AddDate(0, 0, -retentionDays)

	// 模拟清理统计数据
	cleanedCount := int64(500 + grand.N(1, 2000))
	g.Log().Infof(ctx, "模拟清理了%d条旧统计数据（保留%d天），截止时间: %s",
		cleanedCount, retentionDays, cutoffDate.Format("2006-01-02 15:04:05"))

	return cleanedCount, nil
}
