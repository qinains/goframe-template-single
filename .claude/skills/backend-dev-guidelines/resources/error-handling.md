# GoFrame 错误处理开发指南

## 核心原则

- **统一错误码**：使用errcode包定义和管理所有错误
- **国际化支持**：所有错误信息支持多语言翻译
- **自动处理**：Response中间件自动统一处理错误响应
- **分层传播**：错误在各层间正确传播，不丢失信息
- **日志记录**：错误自动记录到exception日志文件

## 1. 错误码体系

### 错误码定义结构

```go
// internal/logic/errcode/errcode.go
package errcode

import (
    "context"
    "goframe-template-single/internal/service"
    "github.com/gogf/gf/v2/errors/gcode"
    "github.com/gogf/gf/v2/errors/gerror"
)

// New 创建支持国际化的错误对象
func New(ctx context.Context, code gcode.Code, params ...any) error {
    // 如果是成功状态，不需要翻译
    if code == gcode.CodeOK {
        return nil
    }

    msg := code.Message()
    // 优先使用错误码的Message作为翻译key
    if msg != "" {
        var translated string
        if len(params) > 0 {
            // 带参数的翻译
            translated = service.I18N().Tf(ctx, msg, params...)
        } else {
            // 不带参数的翻译
            translated = service.I18N().T(ctx, msg)
        }
        // 如果翻译成功，使用翻译后的消息
        if translated != msg {
            return gerror.NewCode(code, translated)
        }
    }
    // 如果没有翻译或翻译失败，使用原始消息
    return gerror.NewCode(code, msg)
}
```

### 错误码分组定义

```go
// 通用错误码定义 (1001-1999)
var (
    // CommonRequestParamFailed 请求参数错误
    CommonRequestParamFailed = gcode.New(1001, "common.invalidParams", nil)
    // CommonInternalServerError 内部服务器错误
    CommonInternalServerError = gcode.New(1002, "common.internalError", nil)
    // CommonDatabaseError 数据库错误
    CommonDatabaseError = gcode.New(1003, "common.internalError", nil)
    // CommonNotFound 资源未找到
    CommonNotFound = gcode.New(1004, "common.notFound", nil)
    // CommonPermissionDenied 权限被拒绝
    CommonPermissionDenied = gcode.New(1005, "common.permissionDenied", nil)
)

// 邮件错误码定义 (2101-2199)
var (
    // EmailSendFailed 邮件发送失败
    EmailSendFailed = gcode.New(2101, "email.sendFailed", nil)
    // EmailSendTooFrequently 邮件发送过于频繁
    EmailSendTooFrequently = gcode.New(2102, "email.sendTooFrequently", nil)
    // EmailVerificationCodeExpired 邮件验证码已过期
    EmailVerificationCodeExpired = gcode.New(2109, "email.verificationCodeExpired", nil)
)

// 短信错误码定义 (2201-2299)
var (
    // SmsSendFailed 短信发送失败
    SmsSendFailed = gcode.New(2201, "sms.sendFailed", nil)
    // SmsVerificationCodeExpired 短信验证码已过期
    SmsVerificationCodeExpired = gcode.New(2208, "sms.verificationCodeExpired", nil)
)

// 配置相关错误码定义 (2501-2599)
var (
    // ConfigKeyEmpty 配置键名不能为空
    ConfigKeyEmpty = gcode.New(2501, "config.keyEmpty", nil)
    // ConfigGroupEmpty 配置组名不能为空
    ConfigGroupEmpty = gcode.New(2502, "config.groupEmpty", nil)
)

// 用户错误码定义 (2601-2699)
var (
    // UserUsernameExists 用户名已存在
    UserUsernameExists = gcode.New(2601, "user.usernameExists", nil)
    // UserNotFound 用户不存在
    UserNotFound = gcode.New(2605, "user.notFound", nil)
)

// 产品错误码定义 (3001-3099)
var (
    // ProductInsufficientStock 商品库存不足
    ProductInsufficientStock = gcode.New(3001, "product.insufficientStock", nil)
    // ProductNotFound 商品未找到
    ProductNotFound = gcode.New(3002, "product.notFound", nil)
)
```

## 2. 错误创建模式

### 基本错误创建

```go
// ✅ 正确：使用 errcode.New
err := errcode.New(ctx, errcode.UserNotFound)

// ✅ 正确：直接返回错误码
return nil, errcode.New(ctx, errcode.UserDisabled)

// ❌ 错误：不要使用其他方式
err := errors.New("用户不存在")
err := gerror.New("用户不存在")
err := fmt.Errorf("用户不存在")
```

### 带参数的错误创建

```go
// ✅ 正确：使用参数占位符
err := errcode.New(ctx, errcode.ProductInsufficientStock, productName, stock)

// 对应的翻译文件内容：
// manifest/i18n/zh-CN/
// "product.insufficientStock" = "商品 {1} 库存不足，当前库存：{2}"
// manifest/i18n/en-US/
// "product.insufficientStock" = "Product {1} has insufficient stock, current stock: {2}"
```

### 业务逻辑错误示例

```go
// 检查用户状态
if user.Status != consts.UserStatusActive {
    return nil, errcode.New(ctx, errcode.UserDisabled)
}

// 检查库存
if product.Stock < order.Quantity {
    return nil, errcode.New(
        ctx,
        errcode.ProductInsufficientStock,
        product.Name,
        product.Stock,
    )
}

// 参数验证
if in.Key == "" {
    return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
}
```

## 3. Logic层错误处理

### 错误传播模式

```go
func (s *sConfig) GetConfig(ctx context.Context, in *model.GetConfigInput) (*model.GetConfigOutput, error) {
    // 参数验证
    if in.Key == "" {
        return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
    }

    // 查询配置
    var configEntity *entity.Config
    err := dao.Config.Ctx(ctx).
        Cache(gdb.CacheOption{
            Name:     cacheKey,
            Duration: time.Hour,
            Force:    false,
        }).
        Where(do.Config{
            Key:    in.Key,
            Status: consts.ConfigStatusEnabled,
        }).
        Scan(&configEntity)

    // 数据库错误处理
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
    }

    // 返回结果
    value := in.Default
    if configEntity != nil {
        value = configEntity.Value
    }

    return &model.GetConfigOutput{
        Key:   in.Key,
        Value: value,
    }, nil
}
```

### 事务错误处理

```go
// SetConfig 设置配置值
func (s *sConfig) SetConfig(ctx context.Context, in *model.SetConfigInput) (*model.SetConfigOutput, error) {
    if in.Key == "" {
        return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
    }

    // 使用事务更新配置
    err = dao.Config.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        if existingConfig != nil {
            // 更新现有配置
            _, err = dao.Config.Ctx(ctx).
                Where(do.Config{Id: existingConfig.Id}).
                Data(do.Config{
                    Value:     in.Value,
                    Status:    consts.ConfigStatusEnabled,
                    UpdatedAt: nil,
                }).
                Update()
            if err != nil {
                return errcode.New(ctx, errcode.CommonDatabaseError, err)
            }
        } else {
            // 插入新配置
            _, err = dao.Config.Ctx(ctx).
                Data(do.Config{
                    Key:         in.Key,
                    Value:       in.Value,
                    Status:      consts.ConfigStatusEnabled,
                    Description: "",
                    Group:       "default",
                }).
                Insert()
            if err != nil {
                return errcode.New(ctx, errcode.CommonDatabaseError, err)
            }
        }
        return nil
    })

    if err != nil {
        return nil, err // 事务错误已经包装
    }

    // 清除相关缓存
    s.clearRelatedCache(ctx, in.Key, "")

    return &model.SetConfigOutput{
        Success: true,
        Key:     in.Key,
        Value:   in.Value,
    }, nil
}
```

## 4. Controller层错误处理

### 错误自动处理

```go
func (c *ControllerV1) GetConfig(ctx context.Context, req *v1.GetConfigReq) (res *v1.GetConfigRes, err error) {
    // 构造Logic层输入参数
    input := &model.GetConfigInput{
        Key:     req.Key,
        Default: req.Default,
    }

    // 调用Logic层处理业务逻辑
    output, err := service.Config().GetConfig(ctx, input)
    if err != nil {
        return nil, err // 直接返回错误，Response中间件会自动处理
    }

    // 构造API响应
    res = &v1.GetConfigRes{
        Key:   output.Key,
        Value: output.Value,
    }

    return res, nil
}
```

### 流式响应错误处理

```go
func (c *ControllerV1) ExportData(ctx context.Context, req *v1.ExportDataReq) (res *v1.ExportDataRes, err error) {
    // 流式响应不使用JsonExit
    if req.Stream {
        c.Response.Header().Set("Content-Type", "application/octet-stream")
        c.Response.Header().Set("Content-Disposition", "attachment; filename=data.csv")

        err = service.Data().ExportToStream(ctx, c.Response.Writer)
        if err != nil {
            // 流式响应需要手动处理错误
            g.Log().Errorf(ctx, "导出数据失败: %v", err)
            return nil, err
        }
        return
    }

    // 非流式响应正常返回
    result, err := service.Data().Export(ctx, req)
    return &v1.ExportDataRes{
        DownloadUrl: result.DownloadUrl,
    }, err
}
```

## 5. Response中间件错误处理

### 统一错误处理流程

```go
// Response 中间件自动处理所有错误
func (s *sMiddleware) Response(r *ghttp.Request) {
    r.Middleware.Next()

    // 检查是否已有响应内容
    if r.Response.BufferLength() > 0 || r.Response.Writer.BytesWritten() > 0 {
        // 处理非JSON响应的错误
        if !strings.Contains(contentType, "application/json") {
            // 检查panic或服务器错误
            if strings.Contains(bufferStr, "exception recovered:") || r.Response.Status >= 500 {
                // 清空缓冲区并返回标准JSON错误响应
                r.Response.ClearBuffer()
                r.Response.Header().Set("Content-Type", "application/json")
                response.JsonExit(r, 500, msg, nil)
            }
        }
        return
    }

    // 获取错误和响应
    var (
        msg  string
        err  = r.GetError()
        res  = r.GetHandlerResponse()
        code = gerror.Code(err)
    )

    if err != nil {
        // 自动记录错误到exception日志
        g.Log("exception").Error(r.Context(), err)

        if code == gcode.CodeNil {
            code = gcode.CodeInternalError
        }
        msg = err.Error()

        // 返回标准JSON错误响应
        response.JsonExit(r, 500, msg, res)
    } else {
        // 处理成功响应
        if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
            // 映射HTTP状态码到gcode
            switch r.Response.Status {
            case http.StatusNotFound:
                code = gcode.CodeNotFound
            case http.StatusForbidden:
                code = gcode.CodeNotAuthorized
            case http.StatusInternalServerError:
                code = gcode.CodeInternalError
            default:
                code = gcode.CodeUnknown
            }
            err = gerror.NewCode(code, msg)
            r.SetError(err)
        } else {
            code = gcode.CodeOK
        }
    }

    response.Json(r, code.Code(), msg, res)
}
```

### 响应工具使用

```go
// internal/utility/response/response.go

// JsonExitI18n 带i18n支持的JSON响应
func JsonExitI18n(r *ghttp.Request, code gcode.Code, message string, data any) {
    ctx := r.Context()

    // 如果是错误消息，尝试翻译
    if code != gcode.CodeOK {
        message = service.I18N().T(ctx, message)
    }

    JsonExit(r, code.Code(), message, data)
}

// HandleError 处理错误并返回国际化响应
func HandleError(r *ghttp.Request, err error) {
    ctx := r.Context()

    if err == nil {
        Success(r, "", nil)
        return
    }

    // 获取错误码和消息
    code := gerror.Code(err)
    if code == nil {
        code = gcode.CodeInternalError
    }

    message := err.Error()

    // 尝试翻译错误消息
    if message != "" {
        message = service.I18N().T(ctx, message)
    }

    JsonExitI18n(r, code, message, nil)
}
```

## 6. 国际化错误消息

### 错误码与翻译的集成机制

项目的错误处理通过errcode.New函数自动集成i18n翻译：

```go
// errcode.New 函数工作流程
func New(ctx context.Context, code gcode.Code, params ...any) error {
    // 1. 提取错误码的Message作为翻译key
    msg := code.Message()  // 例如: "common.invalidParams"

    // 2. 调用i18n服务进行翻译
    if len(params) > 0 {
        // 带参数的翻译：errcode.New(ctx, errcode.ProductInsufficientStock, "商品A", 5)
        translated = service.I18N().Tf(ctx, msg, params...)
    } else {
        // 普通翻译：errcode.New(ctx, errcode.UserNotFound)
        translated = service.I18N().T(ctx, msg)
    }

    // 3. 如果翻译成功，使用翻译后的消息创建错误
    return gerror.NewCode(code, translated)
}
```

### 错误码定义与翻译键的映射

```go
// 错误码定义（Message就是翻译键）
var (
    // 通用错误码
    CommonRequestParamFailed = gcode.New(1001, "common.invalidParams", nil)
    CommonNotFound          = gcode.New(1004, "common.notFound", nil)

    // 用户错误码
    UserNotFound             = gcode.New(2605, "user.notFound", nil)
    UserUsernameExists       = gcode.New(2601, "user.usernameExists", nil)

    // 产品错误码
    ProductInsufficientStock = gcode.New(3001, "product.insufficientStock", nil)
    ProductNotFound          = gcode.New(3002, "product.notFound", nil)

    // 配置错误码
    ConfigKeyEmpty          = gcode.New(2501, "config.keyEmpty", nil)
    ConfigGroupEmpty        = gcode.New(2502, "config.groupEmpty", nil)
)
```

### 翻译文件结构

```
manifest/i18n/
├── zh-CN/
│   ├── errors.toml      # 错误消息翻译
│   └── validation.toml  # 验证消息翻译
├── en-US/
│   ├── errors.toml
│   └── validation.toml
└── ja-JP/
    ├── errors.toml
    └── validation.toml
```

### 翻译文件示例

```toml
# zh-CN/errors.toml

# 通用错误
"common.invalidParams" = "请求参数错误"
"common.notFound" = "资源未找到"
"common.permissionDenied" = "权限被拒绝"
"common.internalError" = "系统内部错误"

# 认证相关
"auth.invalidCredentials" = "用户名/邮箱/手机号或密码错误"
"auth.userNotFound" = "用户不存在"
"auth.userDisabled" = "用户已被禁用"
"auth.tokenExpired" = "登录已过期，请重新登录"

# 用户相关
"user.usernameExists" = "用户名已存在"
"user.notFound" = "用户不存在"

# 配置相关
"config.keyEmpty" = "配置键名不能为空"
"config.groupEmpty" = "配置组名不能为空"

# 产品相关
"product.insufficientStock" = "商品 {1} 库存不足，当前库存：{2}"
"product.notFound" = "商品未找到"

# 定时任务相关
"cron.taskNotFound" = "定时任务不存在"
"cron.taskStartFailed" = "定时任务启动失败"

# 支付相关
"payment.notFound" = "支付记录未找到"
"payment.processFailed" = "支付处理失败"

# en-US/errors.toml

# 通用错误
"common.invalidParams" = "Invalid request parameters"
"common.notFound" = "Resource not found"
"common.permissionDenied" = "Permission denied"
"common.internalError" = "Internal server error"

# 认证相关
"auth.invalidCredentials" = "Invalid username/email/phone or password"
"auth.userNotFound" = "User not found"
"auth.userDisabled" = "User has been disabled"
"auth.tokenExpired" = "Login expired, please log in again"

# 用户相关
"user.usernameExists" = "Username already exists"
"user.notFound" = "User not found"

# 配置相关
"config.keyEmpty" = "Configuration key cannot be empty"
"config.groupEmpty" = "Configuration group cannot be empty"

# 产品相关
"product.insufficientStock" = "Product {1} has insufficient stock, current stock: {2}"
"product.notFound" = "Product not found"

# 定时任务相关
"cron.taskNotFound" = "Scheduled task not found"
"cron.taskStartFailed" = "Failed to start scheduled task"

# 支付相关
"payment.notFound" = "Payment record not found"
"payment.processFailed" = "Payment processing failed"
```

### 带参数的错误翻译

```go
// 1. 错误码定义
ProductInsufficientStock = gcode.New(3001, "product.insufficientStock", nil)

// 2. 业务中使用
err := errcode.New(ctx, errcode.ProductInsufficientStock, "iPhone 15", 5)

// 3. 翻译文件中的定义
// zh-CN: "product.insufficientStock" = "商品 {1} 库存不足，当前库存：{2}"
// en-US: "product.insufficientStock" = "Product {1} has insufficient stock, current stock: {2}"

// 4. 最终用户看到的错误消息
// 中文: "商品 iPhone 15 库存不足，当前库存：5"
// 英文: "Product iPhone 15 has insufficient stock, current stock: 5"
```

### 占位符处理规则

i18n服务支持两种占位符格式：

1. **从1开始的索引**（推荐）: {1}, {2}, {3}
2. **从0开始的索引**（兼容）: {0}, {1}, {2}
3. **Go格式化**（特殊情况）: %s, %d, %v

```go
// 翻译示例
"user.welcome" = "欢迎 {1}，您已成功登录系统"              // 使用{1}
"validation.failed" = "{1} 字段验证失败：{2}"             // 使用{1}{2}
"order.created" = "订单 {1} 创建成功，预计 {2} 天内送达"   // 使用{1}{2}

// 带Go格式化的特殊情况（不推荐用于用户消息）
"debug.info" = "处理时间: %.2fms, 内存使用: %dMB"
```

## 7. 日志记录

### 自动错误日志

```go
// Response中间件自动记录所有错误到exception日志
if err != nil {
    // 记录到 exception 日志文件
    g.Log("exception").Error(r.Context(), err)
}
```

### 业务日志记录

```go
// 关键操作日志
g.Log().Infof(ctx, "开始处理订单: %d", orderId)
g.Log().Infof(ctx, "订单处理成功: %d, 订单号: %s", orderId, orderNumber)

// 错误日志（会记录到exception日志）
if err != nil {
    g.Log().Errorf(ctx, "处理订单失败: %v", err)
}
```

## 8. 最佳实践

### 8.1 错误创建原则

1. **使用errcode.New**：统一使用errcode.New创建错误，支持国际化
2. **带参数错误**：使用占位符{1}, {2}等，支持多语言参数替换
3. **错误码语义化**：使用有意义的key，如"product.insufficientStock"

### 8.2 错误处理原则

1. **错误传播**：Logic层错误直接传播到Controller层
2. **统一处理**：Controller层不处理错误，由Response中间件统一处理
3. **日志记录**：错误自动记录到exception日志，无需手动记录

### 8.3 响应格式

```go
// 标准错误响应
{
    "code": 1001,
    "msg": "用户不存在",
    "data": null
}

// 成功响应（无消息）
{
    "code": 0,
    "data": {...}
}
```

### 8.4 注意事项

1. **不要吞掉错误**：错误必须向上传播
2. **不要重复记录日志**：Response中间件会自动记录
3. **不要包装已创建的错误**：errcode.New创建的错误已经包含所有信息
4. **敏感信息脱敏**：日志中自动过滤敏感信息

违反这些规则的代码将不会被接受！