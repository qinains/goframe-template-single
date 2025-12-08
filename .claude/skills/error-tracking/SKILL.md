---
name: error-tracking
description: GoFrame项目的错误追踪和性能监控指南。使用此技能处理错误处理、创建控制器、监控定时任务、追踪数据库性能。所有错误必须被正确捕获和记录。
triggers:
  keywords:
    - "错误处理"
    - "日志记录"
    - "异常捕获"
    - "性能监控"
    - "错误追踪"
    - "Sentry"
  file_patterns:
    - "internal/controller/*"
    - "internal/logic/*"
    - "internal/dao/*"
    - "internal/cmd/*"
  intent_patterns:
    - "错误.*处理"
    - "如何记录.*"
    - "监控.*性能"
    - "捕获.*异常"
enforcement_level: block
---

# GoFrame 错误追踪和性能监控

## 目标
本技能强制执行全面的错误追踪和性能监控，确保所有错误都被正确捕获和处理。

## 何时使用此技能
- 添加错误处理到任何代码
- 创建新的控制器或路由
- 监控定时任务
- 追踪数据库性能
- 添加性能监控
- 处理工作流错误

## 🚨 关键规则

**所有错误必须被记录** - 无例外。不要只使用 fmt.Println。

## GoFrame 错误处理模式

### 1. Controller 错误处理

```go
// ✅ 正确 - 使用统一错误处理
package user

import (
    "context"
    "github.com/gogf/gf/v2/errors/gerror"
    "github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
    // 参数验证
    if err := g.Validator().Data(req).Run(ctx); err != nil {
        g.Log().Errorf(ctx, "参数验证失败: %v", err)
        return nil, gerror.Wrap(err, "参数验证失败")
    }

    // 调用业务逻辑
    result, err := c.userService.Create(ctx, req)
    if err != nil {
        g.Log().Errorf(ctx, "创建用户失败: req=%+v, error=%v", req, err)
        return nil, err
    }

    g.Log().Infof(ctx, "创建用户成功: userId=%d", result.UserId)
    return result, nil
}
```

### 2. Logic 错误处理

```go
// ✅ 正确 - 使用 gerror 包装错误
package user

import (
    "context"
    "github.com/gogf/gf/v2/errors/gerror"
    "github.com/gogf/gf/v2/frame/g"
)

func (s *sUser) Create(ctx context.Context, in *CreateInput) (*CreateOutput, error) {
    // 检查用户名是否已存在
    exists, err := s.dao.ExistsByUsername(ctx, in.Username)
    if err != nil {
        g.Log().Errorf(ctx, "检查用户名失败: username=%s, error=%v", in.Username, err)
        return nil, gerror.Wrap(err, "检查用户名失败")
    }
    if exists {
        g.Log().Warnf(ctx, "用户名已存在: username=%s", in.Username)
        return nil, gerror.New("用户名已存在")
    }

    // 加密密码
    passwordHash, err := s.encryptPassword(in.Password)
    if err != nil {
        g.Log().Errorf(ctx, "密码加密失败: error=%v", err)
        return nil, gerror.Wrap(err, "密码加密失败")
    }

    // 创建用户
    userId, err := s.dao.Create(ctx, &User{
        Username:     in.Username,
        PasswordHash: passwordHash,
        Email:        in.Email,
        Status:      1,
        CreatedAt:    gtime.Now(),
    })
    if err != nil {
        g.Log().Errorf(ctx, "创建用户记录失败: error=%v", err)
        return nil, gerror.Wrap(err, "创建用户记录失败")
    }

    g.Log().Infof(ctx, "用户创建成功: userId=%d, username=%s", userId, in.Username)
    return &CreateOutput{UserId: userId}, nil
}
```

### 3. DAO 错误处理

```go
// ✅ 正确 - 数据库操作错误处理
package user

import (
    "context"
    "github.com/gogf/gf/v2/errors/gerror"
    "github.com/gogf/gf/v2/frame/g"
)

func (d *DaoUser) Create(ctx context.Context, user *User) (uint64, error) {
    result, err := g.DB().Model("user").Insert(user)
    if err != nil {
        g.Log().Errorf(ctx, "插入用户记录失败: user=%+v, error=%v", user, err)
        return 0, gerror.Wrap(err, "插入用户记录失败")
    }

    id, err := result.LastInsertId()
    if err != nil {
        g.Log().Errorf(ctx, "获取插入ID失败: error=%v", err)
        return 0, gerror.Wrap(err, "获取插入ID失败")
    }

    return id, nil
}
```

### 4. 定时任务错误处理

```go
// ✅ 正确 - 定时任务错误处理
package task

import (
    "context"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/os/gcron"
)

func init() {
    // 每天凌晨2点清理过期会话
    _, err := gcron.AddSingleton("0 0 2 * * *", func(ctx context.Context) {
        if err := CleanExpiredSessions(ctx); err != nil {
            g.Log().Errorf(ctx, "清理过期会话失败: %v", err)
        }
    })

    if err != nil {
        g.Log().Errorf(ctx, "注册定时任务失败: %v", err)
    }
}

func CleanExpiredSessions(ctx context.Context) error {
    // 查找过期会话
    expiredCount, err := g.DB().Model("session").
        Where("expire_time < ?", gtime.Now()).
        Delete()

    if err != nil {
        return gerror.Wrap(err, "清理过期会话失败")
    }

    g.Log().Infof(ctx, "清理了 %d 个过期会话", expiredCount)
    return nil
}
```

## 性能监控

### 1. 数据库查询监控

```go
// 添加查询性能监控
package dao

import (
    "context"
    "time"
    "github.com/gogf/gf/v2/frame/g"
)

func (d *DaoUser) GetUsersWithStats(ctx context.Context, page, size int) ([]*User, int, error) {
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        if duration > time.Millisecond*500 {
            g.Log().Warnf(ctx, "慢查询: GetUsersWithStats 耗时 %v", duration)
        }
    }()

    // 查询逻辑
    var users []*User
    count, err := g.DB().Model("user").
        OrderDesc("id").
        Page(page, size).
        ScanAndCount(&users)

    if err != nil {
        return nil, 0, gerror.Wrap(err, "查询用户列表失败")
    }

    return users, count, nil
}
```

### 2. API 响应时间监控

```go
// 添加响应时间中间件
package middleware

import (
    "context"
    "time"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/gogf/gf/v2/frame/g"
)

func ResponseTime() ghttp.HandlerFunc {
    return func(r *ghttp.Request) {
        start := time.Now()

        // 执行下一个中间件
        r.Middleware.Next()

        // 记录慢请求
        duration := time.Since(start)
        if duration > time.Second*2 {
            g.Log().Warnf(r.Context(),
                "慢请求: %s %s 耗时 %v",
                r.Method,
                r.URL.Path,
                duration,
            )
        }
    }
}
```

## 错误分类和代码

### 标准错误代码

```go
// 错误代码常量
package errors

import (
    "github.com/gogf/gf/v2/errors/gcode"
    "github.com/gogf/gf/v2/errors/gerror"
)

// 业务错误
var (
    ErrUserNotFound     = gerror.NewCode(gcode.CodeNotFound, "用户不存在")
    ErrUserExists      = gerror.NewCode(gcode.CodeValidationFailed, "用户已存在")
    ErrInvalidPassword  = gerror.NewCode(gcode.CodeValidationFailed, "密码不正确")
    ErrTokenExpired     = gerror.NewCode(gcode.CodeUnauthorized, "令牌已过期")
    ErrPermissionDenied = gerror.NewCode(gcode.CodeForbidden, "权限不足")
)

// 系统错误
func WrapError(err error, message string) error {
    return gerror.Wrap(err, message)
}
```

### 结构化错误响应

```go
// 统一错误响应
type ErrorResponse struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Details interface{} `json:"details,omitempty"`
    TraceID string      `json:"trace_id,omitempty"`
}

// 创建错误响应
func NewErrorResponse(ctx context.Context, err error) *ErrorResponse {
    traceID := ctx.Value("trace-id")

    return &ErrorResponse{
        Code:    gerror.Code(err),
        Message: gerror.Message(err),
        Details: nil,
        TraceID: traceID.(string),
    }
}
```

## 日志最佳实践

### 1. 结构化日志

```go
// 使用结构化字段
g.Log().WithFields(g.Map{
    "user_id":    12345,
    "action":     "create_order",
    "order_id":   "ORD_001",
    "amount":     199.99,
}).Infof(ctx, "订单创建成功")
```

### 2. 上下文传递

```go
// 在整个调用链中传递上下文
func (s *sOrder) ProcessOrder(ctx context.Context, order *Order) error {
    // 添加跟踪信息
    ctx = context.WithValue(ctx, "order_id", order.ID)
    ctx = context.WithValue(ctx, "user_id", order.UserID)

    // 执行逻辑
    return s.processPayment(ctx, order)
}
```

## 监控集成

### 1. Sentry 集成

```go
// 安装: go get github.com/getsentry/sentry-go
package main

import (
    "github.com/getsentry/sentry-go"
    "github.com/gogf/gf/v2/frame/g"
)

func init() {
    // 初始化 Sentry
    sentry.Init(sentry.ClientOptions{
        Dsn: "YOUR_SENTRY_DSN",
    })
}

func main() {
    defer sentry.Flush()

    // 设置全局错误处理
    g.CatchPanic(func() {
        s.Start()
    })
}
```

### 2. Prometheus 指标

```go
// 安装: go get github.com/prometheus/client_golang
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
    "github.com/gogf/gf/v2/frame/g"
)

var (
    requestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "HTTP请求持续时间",
        },
        []string{"method", "path"},
    )
)

func recordMetrics(method, path string, duration time.Duration) {
    requestDuration.WithLabelValues(method, path).Observe(duration.Seconds())
}
```

## 调试技巧

### 1. 错误堆栈

```go
// 添加堆栈信息到错误
g.Log().Errorf(ctx, "操作失败: %v\n堆栈:\n%s", err, debug.Stack())
```

### 2. 环境变量

```go
// 根据环境调整日志级别
debug := g.Cfg().GetBool("debug", false)
if debug {
    g.Log().SetLevel(g.LevelDebug)
}
```

## 常见错误模式

### 1. 忘记记录错误

```go
// ❌ 错误 - 只返回错误
if err != nil {
    return err
}

// ✅ 正确 - 记录并返回错误
if err != nil {
    g.Log().Errorf(ctx, "操作失败: %v", err)
    return gerror.Wrap(err, "操作失败")
}
```

### 2. 不使用 fmt.Println

```go
// ❌ 错误 - 直接输出
if err != nil {
    fmt.Println("Error:", err)
}

// ✅ 正确 - 使用日志系统
if err != nil {
    g.Log().Errorf(ctx, "操作失败: %v", err)
}
```

### 3. 错误信息过于简单

```go
// ❌ 错误 - 信息不明确
return errors.New("error")

// ✅ 正确 - 提供上下文
return gerror.New("用户创建失败：用户名已存在")
```

## 测试错误处理

### 1. 单元测试

```go
func TestUserCreate_Error(t *testing.T) {
    ctx := context.Background()
    service := NewUserService()

    // 测试重复用户名
    existingUser := &CreateInput{
        Username: "existing_user",
    }

    service.dao = &MockDao{
        ExistsByUsername: func(ctx context.Context, username string) (bool, error) {
            return username == "existing_user", nil
        },
    }

    _, err := service.Create(ctx, existingUser)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "用户名已存在")
}
```

### 2. 集成测试

```go
func TestCreateUser_Integration(t *testing.T) {
    testdata.Cleanup(t)

    ctx := context.Background()

    // 发送请求
    response := httptest.NewRequest(
        "POST",
        "/api/v1/users",
        bytes.NewBufferString(`{"username":"test","email":"test@example.com","password":"password123"}`),
    )

    w := httptest.NewRecorder()
    s.ServeHTTP(w, response)

    assert.Equal(t, http.StatusOK, w.Code)

    // 验证日志
    assert.Contains(t, w.Body.String(), "用户创建成功")
}
```

## 检查清单

在代码审查时检查：

- [ ] 所有错误都被 `gerror.Wrap` 包装
- [ ] 错误都记录到日志
- [ ] 错误信息包含足够的上下文
- [ ] 没有使用 `fmt.Println`
- [ ] 数据库操作都有错误检查
- [ ] API 响应时间被监控
- [ ] 定时任务有错误处理
- [ ] 使用结构化日志格式