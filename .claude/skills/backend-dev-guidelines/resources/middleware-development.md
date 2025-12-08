# GoFrame 中间件开发指南

## 中间件架构概述

GoFrame V2 提供了强大的中间件系统，本项目采用服务化的中间件架构模式，所有中间件都通过 `IMiddleware` 接口统一管理。

### 项目中间件架构

```
internal/logic/middleware/     # 中间件实现
├── middleware.go              # 服务注册和基础实现
├── i18n.go                   # 国际化中间件
├── response.go               # 响应处理中间件
├── token.go                  # JWT认证中间件
└── casbin.go                 # 权限控制中间件

internal/service/middleware.go # 中间件接口定义（GoFrame CLI自动生成）
```

### 中间件服务注册

```go
// internal/logic/middleware/middleware.go
package middleware

import (
    "goframe-template-single/internal/service"
)

// sMiddleware 是实现所有中间件接口的结构体
type sMiddleware struct{}

func init() {
    // 注册中间件服务
    service.RegisterMiddleware(New())
}

func New() *sMiddleware {
    return &sMiddleware{}
}
```

### 中间件接口定义

```go
// internal/service/middleware.go - 由GoFrame CLI自动生成
// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ================================================================================

package service

import (
    "context"
    "github.com/gogf/gf/v2/net/ghttp"
)

type (
    IMiddleware interface {
        // Casbin 权限中间件实现
        Casbin(r *ghttp.Request)
        // Common 通用请求处理，添加requestAt、处理头部信息等
        Common(r *ghttp.Request)
        // CORS 跨域中间件
        CORS(r *ghttp.Request)
        // I18n 国际化中间件实现
        I18n(r *ghttp.Request)
        // NeverDoneCtx 设置请求的Context为NeverDoneCtx，忽略客户端的取消请求并继续往下执行
        NeverDoneCtx(r *ghttp.Request)
        // Response is the default middleware handling handler response object and its error.
        Response(r *ghttp.Request)
        // Signature API签名验证中间件
        Signature(r *ghttp.Request)
        // Token JWT Token验证中间件
        Token(r *ghttp.Request)
        // GetUserId 获取用户信息
        GetUserId(ctx context.Context) uint64
        // GetClientId 获取客户端信息
        GetClientId(ctx context.Context) string
    }
)

var (
    localMiddleware IMiddleware
)

func Middleware() IMiddleware {
    if localMiddleware == nil {
        panic("implement not found for interface IMiddleware, forgot register?")
    }
    return localMiddleware
}

func RegisterMiddleware(i IMiddleware) {
    localMiddleware = i
}
```

## 核心中间件实现

### 1. 国际化中间件（I18n）

负责根据请求设置语言环境，支持多语言切换。

```go
// internal/logic/middleware/i18n.go
package middleware

import (
    "goframe-template-single/internal/service"
    "github.com/gogf/gf/v2/net/ghttp"
)

// I18n 国际化中间件实现
func (s *sMiddleware) I18n(r *ghttp.Request) {
    ctx := r.Context()

    // 从请求获取语言（优先级：URL参数 > 自定义头部 > Accept-Language > Cookie > 默认配置）
    language := service.I18N().GetLanguageFromRequest(r)
    // 将语言设置到上下文
    ctx = service.I18N().SetLanguage(ctx, language)

    // 更新请求上下文
    r.SetCtx(ctx)

    // 继续处理请求
    r.Middleware.Next()
}
```

**语言检测优先级**：
1. URL参数: `?lang=zh-CN`
2. 自定义头部: `X-Language: zh-CN`
3. Accept-Language头部（支持权重解析）
4. Cookie: `lang=zh-CN`
5. 配置默认值

### 2. JWT认证中间件（Token）

基于OAuth2的JWT令牌验证，支持动态密钥获取。

```go
// internal/logic/middleware/token.go
package middleware

import (
    "context"
    "net/http"
    "strings"
    "time"
    "github.com/gogf/gf/v2/database/gdb"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/golang-jwt/jwt/v5"
    v1 "goframe-template-single/api/auth/v1"
    "goframe-template-single/internal/dao"
    "goframe-template-single/internal/model/entity"
)

// Token JWT Token验证中间件
func (s *sMiddleware) Token(r *ghttp.Request) {
    // 1. 获取Authorization头部
    authHeader := r.Header.Get("Authorization")
    if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
        r.Response.Status = http.StatusUnauthorized
        r.Response.WriteJson(g.Map{
            "code": 401,
            "msg":  "Missing or invalid Authorization header",
        })
        return
    }

    // 2. 提取token
    tokenString := strings.TrimPrefix(authHeader, "Bearer ")

    // 3. 解析和验证token（使用动态密钥）
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
        // 从token中获取客户端ID
        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            return nil, jwt.ErrInvalidKey
        }

        clientId, ok := claims["sub"].(string)
        if !ok || clientId == "" {
            return nil, jwt.ErrInvalidKey
        }

        // 从数据库获取客户端信息（带缓存）
        var client *entity.Oauth2Client
        err := dao.Oauth2Client.Ctx(r.Context()).Cache(gdb.CacheOption{
            Duration: time.Hour,
            Name:     "oauth2_client:" + clientId,
            Force:    false,
        }).Where(dao.Oauth2Client.Columns().ClientId, clientId).Scan(&client)
        if err != nil || client == nil {
            return nil, jwt.ErrInvalidKey
        }

        // 返回客户端密钥用于验证签名
        return []byte(client.ClientSecret), nil
    })

    // 4. 验证token有效性
    if err != nil || !token.Valid {
        r.Response.Status = http.StatusUnauthorized
        r.Response.WriteJson(g.Map{
            "code": 401,
            "msg":  "Invalid token: " + err.Error(),
        })
        return
    }

    // 5. 检查token过期
    claims, ok := token.Claims.(jwt.MapClaims)
    if ok {
        if exp, ok := claims["exp"].(float64); ok {
            if time.Now().Unix() > int64(exp) {
                r.Response.Status = http.StatusUnauthorized
                r.Response.WriteJson(g.Map{
                    "code": 401,
                    "msg":  "Token expired",
                })
                return
            }
        }

        // 6. 将token信息放入上下文
        tokenClaim := &v1.TokenClaim{
            JTI: claims["jti"].(string),
            ISS: claims["iss"].(string),
            SUB: claims["sub"].(string),
            AUD: claims["aud"].(string),
            IAT: int64(claims["iat"].(float64)),
            EXP: int64(claims["exp"].(float64)),
        }

        ctx := context.WithValue(r.Context(), "tokenClaim", tokenClaim)

        // 将用户信息放入上下文（如果存在）
        if user, exists := claims["user"]; exists {
            ctx = context.WithValue(ctx, "user", uint64(user.(float64)))
        }

        // 将客户端信息放入上下文
        ctx = context.WithValue(ctx, "clientId", claims["sub"].(string))

        r.SetCtx(ctx)
    }

    // 7. 继续处理请求
    r.Middleware.Next()
}

// GetUserId 获取用户信息
func (s *sMiddleware) GetUserId(ctx context.Context) uint64 {
    return ctx.Value("user").(uint64)
}

// GetClientId 获取客户端信息
func (s *sMiddleware) GetClientId(ctx context.Context) string {
    return ctx.Value("clientId").(string)
}
```

**特点**：
- 支持OAuth2标准的JWT令牌
- 动态从数据库获取客户端密钥
- 自动缓存客户端信息（1小时）
- 将用户和客户端信息注入上下文
- 使用DAO层缓存机制

### 3. 权限控制中间件（Casbin）

基于Casbin的细粒度权限控制，支持多种权限检查模式。

```go
// internal/logic/middleware/casbin.go
package middleware

import (
    "context"
    "goframe-template-single/internal/model"
    "goframe-template-single/internal/service"
    "goframe-template-single/internal/utility/response"
    "slices"
    "strings"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
)

// Casbin 权限中间件实现
func (s *sMiddleware) Casbin(r *ghttp.Request) {
    ctx := r.Context()

    // 获取当前用户ID
    userId := service.Middleware().GetUserId(ctx)

    // 获取请求路径和方法
    path := r.URL.Path
    method := r.Method

    // 将用户ID转换为Casbin主体
    subject := service.Auth().GetUserSubject(ctx, userId)

    // 检查权限
    if !checkPermission(ctx, subject, path, method) {
        response.Forbidden(r, "Permission denied")
        return
    }

    // 继续执行下一个中间件
    r.Middleware.Next()
}

// checkPermission 检查权限
func checkPermission(ctx context.Context, subject, object, action string) bool {
    // 获取Casbin服务
    casbinService := service.Casbin()
    if casbinService == nil {
        g.Log().Error(ctx, "Casbin service not available")
        return false
    }

    // 检查权限
    result, err := casbinService.CheckPermission(ctx, &model.CheckPermissionInput{
        Subject: subject,
        Object:  object,
        Action:  action,
    })

    if err != nil {
        g.Log().Errorf(ctx, "Failed to check permission: %v", err)
        return false
    }

    g.Log().Debugf(ctx, "Permission check result: subject=%s, object=%s, action=%s, allowed=%v",
        subject, object, action, result.Allowed)

    return result.Allowed
}
```

**高级权限中间件**：

```go
// 1. 带指定主体的权限中间件
func CasbinWithSubject(subject string) func(r *ghttp.Request) {
    return func(r *ghttp.Request) {
        ctx := r.Context()
        path := r.URL.Path
        method := r.Method

        if !checkPermission(ctx, subject, path, method) {
            response.Forbidden(r, "Permission denied")
            return
        }

        r.Middleware.Next()
    }
}

// 2. 带角色验证的权限中间件
func CasbinWithRoles(roles ...string) func(r *ghttp.Request) {
    return func(r *ghttp.Request) {
        ctx := r.Context()
        userId := service.Middleware().GetUserId(ctx)
        if userId == 0 {
            response.Unauthorized(r, "Unauthorized")
            return
        }

        // 获取用户的角色
        userRoles := service.Auth().GetUserRoles(ctx, userId)
        hasRole := false
        for _, role := range roles {
            if slices.Contains(userRoles, role) {
                hasRole = true
                break
            }
        }

        if !hasRole {
            response.Forbidden(r, "Forbidden: insufficient role")
            return
        }

        // 继续执行权限检查
        service.Middleware().Casbin(r)
    }
}

// 3. 带选项的权限中间件
type CasbinOption struct {
    SkipPaths    []string // 跳过权限检查的路径
    SkipMethods  []string // 跳过权限检查的方法
    RequiredRole string   // 必须的角色
}

func CasbinWithOptions(option CasbinOption) func(r *ghttp.Request) {
    return func(r *ghttp.Request) {
        ctx := r.Context()
        path := r.URL.Path
        method := r.Method

        // 检查是否需要跳过权限检查
        for _, skipPath := range option.SkipPaths {
            if strings.HasPrefix(path, skipPath) {
                r.Middleware.Next()
                return
            }
        }

        if slices.Contains(option.SkipMethods, method) {
            r.Middleware.Next()
            return
        }

        // 检查必需角色
        if option.RequiredRole != "" {
            userId := service.Middleware().GetUserId(ctx)
            if userId == 0 {
                response.Unauthorized(r, "Unauthorized")
                return
            }

            userRoles := service.Auth().GetUserRoles(ctx, userId)
            if !slices.Contains(userRoles, option.RequiredRole) {
                response.Forbidden(r, "Forbidden: insufficient role")
                return
            }
        }

        // 执行权限检查
        service.Middleware().Casbin(r)
    }
}
```

### 4. 响应处理中间件（Response）

统一处理响应格式，支持流式响应检测和错误处理。

```go
// internal/logic/middleware/response.go
package middleware

import (
    "mime"
    "net/http"
    "slices"
    "strings"
    "goframe-template-single/internal/utility/response"
    "github.com/gogf/gf/v2/errors/gcode"
    "github.com/gogf/gf/v2/errors/gerror"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
)

const (
    contentTypeEventStream  = "text/event-stream"
    contentTypeOctetStream  = "application/octet-stream"
    contentTypeMixedReplace = "multipart/x-mixed-replace"
)

var (
    // streamContentType is the content types for stream response.
    streamContentType = []string{contentTypeEventStream, contentTypeOctetStream, contentTypeMixedReplace}
)

// Response is the default middleware handling handler response object and its error.
func (s *sMiddleware) Response(r *ghttp.Request) {
    r.Middleware.Next()

    // 检查是否有自定义缓冲内容
    if r.Response.BufferLength() > 0 || r.Response.Writer.BytesWritten() > 0 {
        // 检查是否是流式响应
        contentType := r.Response.Header().Get("Content-Type")
        mediaType, _, _ := mime.ParseMediaType(contentType)
        if slices.Contains(streamContentType, mediaType) {
            // 流式响应，不需要额外处理
            return
        }

        // 非流式响应的错误处理
        if !strings.Contains(contentType, "application/json") {
            buffer := r.Response.Buffer()
            bufferStr := string(buffer)

            // 检查是否是panic错误或者普通错误
            if strings.Contains(bufferStr, "exception recovered:") || r.Response.Status >= 500 {
                // 清空响应缓冲区并返回标准JSON错误响应
                r.Response.ClearBuffer()
                r.Response.Header().Set("Content-Type", "application/json")

                msg := bufferStr
                if strings.Contains(bufferStr, "exception recovered:") {
                    msg = bufferStr
                } else {
                    msg = "Internal Server Error: " + bufferStr
                }

                response.JsonExit(r, 500, msg, nil)
            }
        }
        return
    }

    // 流式响应检测
    mediaType, _, _ := mime.ParseMediaType(r.Response.Header().Get("Content-Type"))
    if slices.Contains(streamContentType, mediaType) {
        return
    }

    // 标准响应处理
    var (
        msg  string
        err  = r.GetError()
        res  = r.GetHandlerResponse()
        code = gerror.Code(err)
    )

    if err != nil {
        // 记录错误到专门的日志文件
        g.Log("exception").Error(r.Context(), err)

        if code == gcode.CodeNil {
            code = gcode.CodeInternalError
        }
        msg = err.Error()

        // 返回标准的 JSON 错误响应
        response.JsonExit(r, 500, msg, res)
    } else {
        // 处理成功响应
        if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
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

        // 使用自定义的成功消息
        if code == gcode.CodeOK {
            msg = ""
        } else {
            msg = code.Message()
        }
    }

    response.Json(r, code.Code(), msg, res)
}
```

**支持的流式内容类型**：
- `text/event-stream` (Server-Sent Events)
- `application/octet-stream` (文件下载)
- `multipart/x-mixed-replace` (动态内容)

## 中间件最佳实践

### 1. 错误处理统一化

```go
// 使用统一的错误处理
response.HandleError(r, err)
response.Error(r, "error.message.key")
response.BadRequest(r, "common.invalidParams")
response.Unauthorized(r, "user.notLoggedIn")
response.Forbidden(r, "permission.denied")
response.NotFound(r, "common.notFound")
response.InternalError(r, "common.internalError")
```

### 2. 上下文数据获取

```go
// 获取当前用户ID
userId := service.Middleware().GetUserId(ctx)

// 获取客户端ID
clientId := service.Middleware().GetClientId(ctx)

// 获取Token声明
tokenClaim := ctx.Value("tokenClaim").(*v1.TokenClaim)

// 获取当前语言
language := service.I18N().GetLanguage(ctx)
```

### 3. 中间件组合使用

```go
// 路由注册示例
func RegisterRoutes() {
    s := g.Server()

    // 全局中间件
    s.BindMiddleware("/", service.Middleware().I18n)
    s.BindMiddleware("/", service.Middleware().Response)

    // API路由组
    apiGroup := s.Group("/api/v1")
    apiGroup.BindMiddleware(service.Middleware().Token)
    apiGroup.BindMiddleware(service.Middleware().Casbin)

    // 特定路由中间件
    s.BindHandler("POST:/admin/users",
        CasbinWithRoles("admin"), // 需要管理员角色
        controller.User.Create,
    )

    // 带选项的权限中间件
    s.BindHandler("GET:/api/public/*",
        CasbinWithOptions(CasbinOption{
            SkipPaths: []string{"/api/public/health"},
        }),
    )
}
```

### 4. 缓存使用

```go
// 在中间件中使用DAO层缓存
var client *entity.Oauth2Client
err := dao.Oauth2Client.Ctx(r.Context()).Cache(gdb.CacheOption{
    Duration: time.Hour,
    Name:     "oauth2_client:" + clientId,
    Force:    false,
}).Where(dao.Oauth2Client.Columns().ClientId, clientId).Scan(&client)
```

### 5. 国际化集成

```go
// 中间件自动设置语言环境
func (s *sMiddleware) I18n(r *ghttp.Request) {
    language := service.I18N().GetLanguageFromRequest(r)
    ctx := service.I18N().SetLanguage(r.Context(), language)
    r.SetCtx(ctx)
    r.Middleware.Next()
}
```

## 注意事项

1. **服务注册**: 所有中间件必须在 `init()` 函数中注册到服务容器
2. **执行顺序**: 中间件按照注册顺序执行，后注册的先执行
3. **上下文传递**: 使用 `context.Value` 传递请求相关数据
4. **缓存管理**: JWT中间件中的客户端信息会自动缓存1小时
5. **错误国际化**: 所有错误消息都应通过i18n服务进行翻译
6. **性能考虑**: 避免在中间件中执行耗时操作，使用缓存优化数据库查询
7. **流式响应**: 响应中间件自动检测并正确处理流式内容
8. **接口契约**: 中间件接口由GoFrame CLI自动生成，不要手动编辑
9. **DAO层使用**: 在中间件中访问数据库时，优先使用DAO层的缓存机制