# GoFrame 错误追踪与监控

## 核心原则

- **统一错误处理**：使用errcode.New创建支持国际化的错误
- **结构化日志**：使用g.Log记录结构化的错误信息
- **错误分级**：区分错误级别（info, warning, error, fatal）
- **上下文追踪**：使用request-id追踪请求链路
- **监控告警**：集成监控系统实现实时告警

## 1. 错误处理模式

### 标准错误处理
```go
// Service层错误处理
func (s *sUserService) sCreateUser(ctx context.Context, in *model.CreateUserInput) (*model.CreateUserOutput, error) {
    // 1. 参数验证
    if in.Username == "" {
        return nil, errcode.New(ctx, errcode.ParameterRequired, "username")
    }

    // 2. 业务逻辑检查
    exists, err := s.checkUsernameExists(ctx, in.Username)
    if err != nil {
        // 记录系统错误
        g.Log().Errorf(ctx, "[RequestID:%s] 检查用户名失败: %v", getRequestID(ctx), err)
        return nil, gerror.Wrap(err, "检查用户名失败")
    }
    if exists {
        // 返回业务错误
        return nil, errcode.New(ctx, errcode.UserDuplicate)
    }

    // 3. 数据库操作
    userId, err := dao.User().Create(ctx, &entity.User{
        Username:  in.Username,
        Email:     in.Email,
        Status:    consts.UserStatusActive,
        CreatedAt: gtime.Now(),
    })
    if err != nil {
        // 记录数据库错误
        g.Log().Errorf(ctx, "[RequestID:%s] 创建用户失败: username=%s, error=%v",
            getRequestID(ctx), in.Username, err)
        return nil, gerror.Wrap(err, "创建用户失败")
    }

    // 4. 记录成功日志
    g.Log().Infof(ctx, "[RequestID:%s] 创建用户成功: userId=%d, username=%s",
        getRequestID(ctx), userId, in.Username)

    return &model.CreateUserOutput{UserId: userId}, nil
}

// 获取请求ID
func getRequestID(ctx context.Context) string {
    if requestId := ctx.Value("requestId"); requestId != nil {
        return requestId.(string)
    }
    return ""
}
```

### 错误包装模式
```go
// 包装底层错误
func (s *sPaymentService) sProcessPayment(ctx context.Context, in *model.ProcessPaymentInput) error {
    // 调用第三方支付接口
    result, err := s.paymentGateway.Process(ctx, &PaymentRequest{
        OrderId: in.OrderId,
        Amount:  in.Amount,
    })
    if err != nil {
        // 包装错误，保留原始错误信息
        return gerror.Wrapf(err, "支付网关处理失败: orderId=%d", in.OrderId)
    }

    // 检查支付结果
    if !result.Success {
        // 创建业务错误
        return errcode.New(ctx, errcode.PaymentFailed, result.Message)
    }

    return nil
}

// 错误链追踪
func (s *sOrderService) sCancelOrder(ctx context.Context, orderId uint64) error {
    // 1. 查询订单
    order, err := dao.Order().GetById(ctx, orderId)
    if err != nil {
        return gerror.Wrap(err, "查询订单失败")
    }
    if order == nil {
        return errcode.New(ctx, errcode.OrderNotFound)
    }

    // 2. 检查订单状态
    if order.Status != consts.OrderStatusPending {
        return errcode.New(ctx, errcode.OrderStatusInvalid)
    }

    // 3. 调用支付退款
    err = s.paymentService.Refund(ctx, order.PaymentId)
    if err != nil {
        // 记录错误但不中断流程
        g.Log().Errorf(ctx, "[RequestID:%s] 订单[%d]退款失败: %v",
            getRequestID(ctx), orderId, err)

        // 可以选择是否继续取消订单
        if !config.CanCancelWithoutRefund {
            return gerror.Wrap(err, "退款失败，取消订单终止")
        }
    }

    // 4. 更新订单状态
    err = dao.Order().UpdateStatus(ctx, orderId, consts.OrderStatusCancelled)
    if err != nil {
        return gerror.Wrap(err, "更新订单状态失败")
    }

    return nil
}
```

## 2. 日志记录规范

### 结构化日志
```go
// 定义日志字段
const (
    LogFieldRequestID = "requestId"
    LogFieldUserID    = "userId"
    LogFieldAction    = "action"
    LogFieldResource  = "resource"
    LogFieldIP        = "ip"
    LogFieldUserAgent = "userAgent"
    LogFieldCost      = "cost"
    LogFieldError     = "error"
)

// 记录用户操作日志
func logUserAction(ctx context.Context, action string, resource string, details g.Map) {
    g.Log().Infof(ctx, g.Map{
        LogFieldRequestID: getRequestID(ctx),
        LogFieldUserID:    getUserID(ctx),
        LogFieldAction:    action,
        LogFieldResource:  resource,
        LogFieldIP:        getClientIP(ctx),
        LogFieldUserAgent: getUserAgent(ctx),
        "details":         details,
    })
}

// 记录API调用日志
func logAPICall(ctx context.Context, method, path string, params interface{}, result interface{}, cost time.Duration) {
    g.Log().Infof(ctx, g.Map{
        LogFieldRequestID: getRequestID(ctx),
        "method":          method,
        "path":            path,
        "params":          params,
        "result":          result,
        LogFieldCost:      cost.Milliseconds(),
    })
}

// 记录错误日志
func logError(ctx context.Context, err error, context g.Map) {
    g.Log().Errorf(ctx, g.Map{
        LogFieldRequestID: getRequestID(ctx),
        LogFieldError:     err.Error(),
        "stack":           debug.Stack(),
        "context":         context,
    })
}

// 使用示例
func (c *ControllerV1) UpdateUser(ctx context.Context, req *v1.UpdateUserReq) (res *v1.UpdateUserRes, err error) {
    start := time.Now()
    defer func() {
        logAPICall(ctx, "PUT", "/user/"+req.Id, req, res, time.Since(start))
    }()

    result, err := service.User().sUpdateUser(ctx, &model.UpdateUserInput{
        UserId:   req.Id,
        Nickname: req.Nickname,
    })
    if err != nil {
        logError(ctx, err, g.Map{
            "userId":   req.Id,
            "nickname": req.Nickname,
        })
        return nil, err
    }

    // 记录操作日志
    logUserAction(ctx, "update", "user", g.Map{
        "userId":   req.Id,
        "nickname": req.Nickname,
    })

    return &v1.UpdateUserRes{
        Success: true,
    }, nil
}
```

### 分级日志
```go
// Debug日志（开发环境）
func debugLog(ctx context.Context, message string, data interface{}) {
    if g.Cfg().GetBool("debug") {
        g.Log().Debugf(ctx, "[DEBUG] %s: %+v", message, data)
    }
}

// Info日志（重要信息）
func infoLog(ctx context.Context, message string, data interface{}) {
    g.Log().Infof(ctx, g.Map{
        "level":   "info",
        "message": message,
        "data":    data,
    })
}

// Warning日志（警告信息）
func warningLog(ctx context.Context, message string, data interface{}) {
    g.Log().Warningf(ctx, g.Map{
        "level":   "warning",
        "message": message,
        "data":    data,
    })
}

// Error日志（错误信息）
func errorLog(ctx context.Context, message string, err error, data interface{}) {
    g.Log().Errorf(ctx, g.Map{
        "level":   "error",
        "message": message,
        "error":   err.Error(),
        "stack":   debug.Stack(),
        "data":    data,
    })
}

// Fatal日志（致命错误）
func fatalLog(ctx context.Context, message string, err error) {
    g.Log().Fatalf(ctx, g.Map{
        "level":   "fatal",
        "message": message,
        "error":   err.Error(),
        "stack":   debug.Stack(),
    })
}
```

## 3. 错误监控集成

### Prometheus指标
```go
// metrics/errors.go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

// 错误计数器
var (
    ErrorCounter = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "goframe_errors_total",
        Help: "Total number of errors",
    }, []string{"code", "module", "method"})
)

// 错误延迟直方图
var (
    ErrorDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "goframe_error_duration_seconds",
        Help:    "Duration of error handling",
        Buckets: prometheus.DefBuckets,
    }, []string{"module", "method"})
)

// 记录错误指标
func RecordError(code string, module string, method string) {
    ErrorCounter.WithLabelValues(code, module, method).Inc()
}

// 记录错误处理耗时
func RecordErrorDuration(module string, method string, duration time.Duration) {
    ErrorDuration.WithLabelValues(module, method).Observe(duration.Seconds())
}
```

### 错误监控中间件
```go
// middleware/error_monitor.go
package middleware

import (
    "context"
    "time"

    "github.com/gogf/gf/v2/frame/g"
    "项目名/internal/metrics"
)

func ErrorMonitor() HandlerFunc {
    return func(c *ghttp.Request) {
        start := time.Now()

        // 执行请求
        c.Middleware.Next()

        // 检查是否有错误
        if err := c.GetError(); err != nil {
            // 获取错误码
            code := "unknown"
            if gerror.HasCode(err) {
                code = gerror.Code(err).Code().String()
            }

            // 获取路由信息
            router := c.GetRouter()
            module := "unknown"
            method := "unknown"
            if router != nil {
                module = router.Group
                method = router.Name
            }

            // 记录指标
            metrics.RecordError(code, module, method)
            metrics.RecordErrorDuration(module, method, time.Since(start))

            // 记录错误日志
            g.Log().Errorf(c.Context(), g.Map{
                "type":     "api_error",
                "code":     code,
                "module":   module,
                "method":   method,
                "path":     c.URL.Path,
                "error":    err.Error(),
                "duration": time.Since(start).Milliseconds(),
            })
        }
    }
}
```

### Sentry集成
```go
// internal/sentry/sentry.go
package sentry

import (
    "context"
    "time"

    "github.com/getsentry/sentry-go"
    "github.com/gogf/gf/v2/frame/g"
)

// 初始化Sentry
func Init() error {
    return sentry.Init(sentry.ClientOptions{
        Dsn:              g.Cfg().Get("sentry.dsn").String(),
        Environment:      g.Cfg().Get("app.env").String(),
        Release:          g.Cfg().Get("app.version").String(),
        SampleRate:       g.Cfg().GetFloat64("sentry.sampleRate", 0.1),
        TracesSampleRate: g.Cfg().GetFloat64("sentry.tracesSampleRate", 0.01),
    })
}

// 发送错误到Sentry
func CaptureError(ctx context.Context, err error, extra map[string]interface{}) {
    if sentry.CurrentHub().Client() == nil {
        return
    }

    // 配置作用域
    sentry.ConfigureScope(func(scope *sentry.Scope) {
        // 添加标签
        scope.SetTag("requestId", getRequestID(ctx))
        if userId := getUserID(ctx); userId > 0 {
            scope.SetTag("userId", fmt.Sprintf("%d", userId))
        }

        // 添加额外信息
        for k, v := range extra {
            scope.SetExtra(k, v)
        }

        // 添加用户信息
        if user := getCurrentUser(ctx); user != nil {
            scope.SetUser(sentry.User{
                ID:       fmt.Sprintf("%d", user.Id),
                Username: user.Username,
                Email:    user.Email,
            })
        }
    })

    // 发送错误
    sentry.CaptureException(err)
}

// 发送消息到Sentry
func CaptureMessage(ctx context.Context, message string, level sentry.Level) {
    if sentry.CurrentHub().Client() == nil {
        return
    }

    sentry.ConfigureScope(func(scope *sentry.Scope) {
        scope.SetTag("requestId", getRequestID(ctx))
    })

    sentry.CaptureMessage(message)
}

// 性能监控
func StartTransaction(ctx context.Context, name string) *sentry.Span {
    if sentry.CurrentHub().Client() == nil {
        return nil
    }

    transaction := sentry.StartTransaction(ctx, name)
    sentry.ConfigureScope(func(scope *sentry.Scope) {
        scope.SetSpan(transaction)
    })

    return transaction
}
```

## 4. 定时任务错误处理

### 定时任务错误模板
```go
// internal/task/job.go
package task

import (
    "context"
    "time"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/os/gcron"
    "项目名/internal/sentry"
)

// 基础任务结构
type BaseJob struct {
    Name     string
    Interval time.Duration
    Handler  func(ctx context.Context) error
}

// 运行任务
func (j *BaseJob) Run() {
    // 注册定时任务
    _, err := gcron.AddSingleton(j.Interval, func(ctx context.Context) {
        j.runWithRecovery(ctx)
    }, j.Name)

    if err != nil {
        g.Log().Fatalf(context.Background(), "注册定时任务失败: %s, error: %v", j.Name, err)
    }
}

// 带恢复的运行
func (j *BaseJob) runWithRecovery(ctx context.Context) {
    start := time.Now()

    // 创建任务上下文
    taskCtx := context.WithValue(ctx, "taskId", generateTaskID())

    // 记录开始
    g.Log().Infof(taskCtx, "[%s] 任务开始执行", j.Name)

    // 使用Sentry追踪
    transaction := sentry.StartTransaction(taskCtx, j.Name)
    if transaction != nil {
        defer transaction.Finish()
    }

    defer func() {
        if r := recover(); r != nil {
            // 记录panic
            err := fmt.Errorf("任务panic: %v", r)

            g.Log().Errorf(taskCtx, g.Map{
                "type":   "job_panic",
                "job":    j.Name,
                "error":  err,
                "stack":  debug.Stack(),
                "cost":   time.Since(start).Milliseconds(),
            })

            // 发送到Sentry
            sentry.CaptureError(taskCtx, err, map[string]interface{}{
                "job":  j.Name,
                "cost": time.Since(start).Milliseconds(),
            })
        }
    }()

    // 执行任务
    err := j.Handler(taskCtx)
    if err != nil {
        // 记录错误
        g.Log().Errorf(taskCtx, g.Map{
            "type":   "job_error",
            "job":    j.Name,
            "error":  err.Error(),
            "cost":   time.Since(start).Milliseconds(),
        })

        // 发送到Sentry
        sentry.CaptureError(taskCtx, err, map[string]interface{}{
            "job":  j.Name,
            "cost": time.Since(start).Milliseconds(),
        })

        return
    }

    // 记录成功
    g.Log().Infof(taskCtx, "[%s] 任务执行成功，耗时: %dms",
        j.Name, time.Since(start).Milliseconds())
}

// 清理过期订单任务
func CleanExpiredOrdersJob() *BaseJob {
    return &BaseJob{
        Name:     "clean_expired_orders",
        Interval: time.Hour,
        Handler: func(ctx context.Context) error {
            // 查询过期订单
            expiredOrders, err := dao.Order().GetExpired(ctx)
            if err != nil {
                return gerror.Wrap(err, "查询过期订单失败")
            }

            // 批量更新状态
            if len(expiredOrders) > 0 {
                orderIds := make([]uint64, len(expiredOrders))
                for i, order := range expiredOrders {
                    orderIds[i] = order.Id
                }

                err = dao.Order().BatchUpdateStatus(ctx, orderIds, consts.OrderStatusExpired)
                if err != nil {
                    return gerror.Wrap(err, "批量更新订单状态失败")
                }

                g.Log().Infof(ctx, "清理过期订单: %d个", len(orderIds))
            }

            return nil
        },
    }
}

// 同步用户数据任务
func SyncUserDataJob() *BaseJob {
    return &BaseJob{
        Name:     "sync_user_data",
        Interval: 6 * time.Hour,
        Handler: func(ctx context.Context) error {
            // 从第三方系统同步用户数据
            users, err := service.ThirdParty().GetUserList(ctx)
            if err != nil {
                return gerror.Wrap(err, "获取第三方用户列表失败")
            }

            // 批量同步
            count := 0
            for _, user := range users {
                err = service.User().SyncFromThirdParty(ctx, user)
                if err != nil {
                    g.Log().Warningf(ctx, "同步用户失败: userId=%s, error=%v", user.ID, err)
                    continue
                }
                count++
            }

            g.Log().Infof(ctx, "同步用户数据完成: %d/%d", count, len(users))

            return nil
        },
    }
}
```

## 5. 数据库性能监控

### 慢查询监控
```go
// internal/database/slow_query.go
package database

import (
    "context"
    "time"

    "github.com/gogf/gf/v2/database/gdb"
    "github.com/gogf/gf/v2/frame/g"
)

// 慢查询阈值（可配置）
var slowQueryThreshold = time.Duration(g.Cfg().GetInt("database.slowQueryThreshold", 1000)) * time.Millisecond

// 慢查询拦截器
func SlowQueryInterceptor(ctx context.Context, in gdb.SqlEventInput) gdb.SqlEventReturn {
    start := time.Now()

    // 执行SQL
    result := in.Next(ctx)

    // 计算耗时
    duration := time.Since(start)

    // 检查是否为慢查询
    if duration > slowQueryThreshold {
        g.Log().Warningf(ctx, g.Map{
            "type":     "slow_query",
            "sql":      in.Sql,
            "args":     in.Args,
            "duration": duration.Milliseconds(),
            "rows":     result.Rows,
        })

        // 发送到监控系统
        metrics.RecordSlowQuery(in.Sql, duration)
    }

    return result
}

// 注册慢查询监控
func InitSlowQueryMonitor() {
    // 为所有数据库注册拦截器
    gdb.AddInterceptor(SlowQueryInterceptor)
}
```

## 6. 告警规则

### 告警规则配置（Prometheus）
```yaml
# alerts.yml
groups:
  - name: goframe_errors
    rules:
      # 错误率告警
      - alert: HighErrorRate
        expr: rate(goframe_errors_total[5m]) > 0.1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value }} errors per second"

      # 致命错误告警
      - alert: CriticalError
        expr: increase(goframe_errors_total{code=~"5.."}[5m]) > 0
        for: 0m
        labels:
          severity: critical
        annotations:
          summary: "Critical error detected"
          description: "Critical error occurred: {{ $labels.code }}"

      # 任务失败告警
      - alert: JobFailed
        expr: increase(goframe_job_errors_total[5m]) > 0
        for: 0m
        labels:
          severity: warning
        annotations:
          summary: "Job failed"
          description: "Job {{ $labels.job }} failed"
```

## 7. 最佳实践

1. **错误处理原则**：
   - 不要忽略错误
   - 提供有意义的错误信息
   - 保留错误堆栈
   - 区分系统和业务错误

2. **日志记录原则**：
   - 使用结构化日志
   - 包含足够的上下文
   - 选择合适的日志级别
   - 避免记录敏感信息

3. **监控原则**：
   - 监控关键指标
   - 设置合理的告警阈值
   - 及时响应告警
   - 定期优化监控规则

4. **性能考虑**：
   - 异步记录日志
   - 批量发送监控数据
   - 避免过度监控
   - 合理采样

违反这些规则的代码将不会被接受！