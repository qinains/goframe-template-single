---
name: backend-dev-guidelines
description: GoFrame后端开发指南，涵盖分层架构（Controller-Logic-Service-DAO）、API设计、数据库操作、错误处理、配置管理等。适用于创建路由、控制器、Logic层、Service层、DAO层，或处理GoFrame API、gdb数据库访问、gerror错误处理、配置管理、依赖注入等。提供完整的RESTful API开发模式、统一响应格式、性能优化、测试策略。
---

# GoFrame 后端开发指南

## 目标

为 GoFrame 项目建立一致性和最佳实践，使用现代化的 Go 开发模式。

## 何时使用此技能

自动激活在以下场景：
- 创建或修改路由、API 接口
- 构建 Controller、Logic、Service、DAO 层
- 实现中间件（认证、验证、错误处理）
- GoFrame gdb 数据库操作
- gerror 错误处理
- 配置管理和服务配置
- 后端测试和重构

---

## 快速开始

### 新后端功能清单

- [ ] **路由**: 清晰定义，委托给 Controller
- [ ] **Controller**: 继承 BaseController
- [ ] **Logic**: 业务逻辑，使用 gctx
- [ ] **Service**: 服务接口定义和实现
- [ ] **DAO**: 数据访问层（如复杂）
- [ ] **验证**: gvalidator 验证
- [ ] **错误**: gerror 错误处理
- [ ] **测试**: 单元 + 集成测试
- [ ] **配置**: 使用 gcfg

### 新微服务清单

- [ ] 目录结构（参考 [architecture-overview.md](architecture-overview.md)）
- [ ] goframe 配置文件
- [ ] gcfg 配置管理
- [ ] BaseController 模式
- [ ] 中间件栈
- [ ] 错误边界
- [ ] 测试框架

---

## 架构概览

### 分层架构

```
HTTP Request
    ↓
Router (路由注册)
    ↓
Controller (请求处理层)
    ↓
Logic (业务逻辑层)
    ↓
Service (服务接口层)
    ↓
DAO (数据访问层)
    ↓
Database (gdb)
```

**关键原则:** 每一层只有一个职责。

---

## GoFrame 架构概览

### 分层架构

```
HTTP Request
    ↓
Router (路由注册)
    ↓
Controller (控制器层)
    ↓
Logic (业务逻辑层)
    ↓
Service (服务接口层)
    ↓
DAO (数据访问层)
    ↓
Database (数据库)
```

**核心原则：** 每一层只负责一个职责。

### 目录结构

```
goframe-template/
├── api/                 # API 接口定义
├── internal/            # 内部实现
│   ├── cmd/            # 命令行入口
│   ├── controller/     # 控制器
│   ├── logic/          # 业务逻辑
│   ├── service/        # 服务
│   │   └── internal/   # 服务实现
│   ├── dao/            # 数据访问
│   ├── model/          # 数据模型
│   ├── consts/         # 常量
│   ├── middleware/     # 中间件
│   └── utility/        # 工具
├── manifest/           # 配置文件
│   ├── config/         # 应用配置
│   └── sql/           # 数据库脚本
├── resource/           # 资源文件
├── utility/            # 公共工具
└── docs/              # 文档
```

**命名规范：**
- Controllers: `小写` - `user.go`
- Logic: `小写` - `user.go`
- Services: `小写` + 接口 `I` - `iuser.go`
- DAOs: `小写` - `user.go`
- Routes: `小写` - `user.go`

---

## GoFrame 核心原则 (7个关键规则)

### 1. 路由只路由，控制器控制

```go
// ❌ 绝不在路由中写业务逻辑
router.POST("/submit", func(r *ghttp.Request) {
    // 200 行逻辑
})

// ✅ 始终委托给控制器
router.POST("/submit", controller.Submit)
```

### 2. 所有控制器继承 BaseController

```go
type cController struct {
    controller.Base
}

func (c *cController) GetUserInfo(ctx context.Context, req *GetUserInfoReq) (res *GetUserInfoRes, err error) {
    return c.userService.GetUserInfo(ctx, req)
}
```

### 3. 所有错误用 gerror

```go
try {
    await operation()
} catch (error) {
    gerror.Wrap(err, "操作失败")
}
```

### 4. 使用 gcfg，绝不直接用 process.env

```go
// ❌ 绝不
timeout := g.Cfg().MustGet(context.TODO(), "timeout").Duration()

// ✅ 始终
timeout := g.Cfg().Duration("server.timeout")
```

### 5. 使用 gvalidator 验证所有输入

```go
type CreateUserReq struct {
    Name  string `json:"name" v:"required|length:3,20"`
    Email string `json:"email" v:"required|email"`
}
if err := g.Validator().Data(req).Run(ctx); err != nil {
    return nil, err
}
```

### 6. 使用 DAO 模式进行数据访问

```go
// Service → DAO → Database
users, err := dao.User().List(ctx, &dao.ListInput{
    Status: "active",
})
```

### 7. 必须有全面的测试

```go
func TestUserService_Create(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        res, err := service.Create(ctx, input)
        t.AssertNil(err)
    })
}
```

---

## 常用导入

```go
// GoFrame 核心
import (
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/gogf/gf/v2/database/gdb"
    "github.com/gogf/gf/v2/errors/gerror"
    "github.com/gogf/gf/v2/os/gtime"
    "github.com/gogf/gf/v2/os/gctx"
    "github.com/gogf/gf/v2/util/gconv"
    "github.com/gogf/gf/v2/util/grand"
)

// 标准库
import (
    "context"
    "time"
    "regexp"
)

// 测试
import (
    "testing"
    "github.com/gogf/gf/v2/test/gtest"
    "github.com/gogf/gf/v2/util/guid"
)

// 密码加密
import "golang.org/x/crypto/bcrypt"

// JWT
import "github.com/golang-jwt/jwt/v5"
```

---

## 快速参考

### HTTP 状态码

| 状态码 | 使用场景 |
|--------|----------|
| 200 | 成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器错误 |

### 错误码规范

| 错误码 | 含义 |
|--------|------|
| 0 | 成功 |
| 1 | 参数错误 |
| 1001 | 业务错误 |
| 1002 | 用户不存在 |
| 1003 | 密码错误 |

### 项目模板

**电商系统** (✅ 成熟) - 包含用户、商品、订单、支付等完整模块

---

## 避免的反模式

❌ 在 Controller 中写业务逻辑
❌ 直接使用环境变量
❌ 缺少错误处理
❌ 没有输入验证
❌ 到处写 SQL 语句
❌ 使用 fmt.Println 记录日志

---

## 相关文档

| 需要了解... | 参考文档 |
|------------|-----------|
| 架构概览 | [architecture-overview.md](resources/architecture-overview.md) |
| 路由和控制器 | [routing-and-controllers.md](resources/routing-and-controllers.md) |
| Logic层和DAO层 | [logic-and-dao.md](resources/logic-and-dao.md) |
| 错误处理 | [error-handling.md](resources/error-handling.md) |
| 中间件开发 | [middleware-development.md](resources/middleware-development.md) |
| 缓存策略 | [caching-strategies.md](resources/caching-strategies.md) |

---

## 资源文件

### [architecture-overview.md](resources/architecture-overview.md)
GoFrame项目整体架构设计、分层原则、目录结构规范

### [routing-and-controllers.md](resources/routing-and-controllers.md)
路由注册模式、RESTful API设计、控制器实现、请求响应处理

### [logic-and-dao.md](resources/logic-and-dao.md)
Service接口定义、Logic层业务实现、DAO层使用、事务管理

### [error-handling.md](resources/error-handling.md)
统一错误码设计、errcode包使用、错误处理最佳实践、国际化支持

### [middleware-development.md](resources/middleware-development.md)
内置中间件使用、自定义中间件开发、认证授权、限流等高级中间件

### [caching-strategies.md](resources/caching-strategies.md)
Cache-Aside/Write-Through/Write-Behind模式、分布式锁、缓存击穿防护

---

## 相关技能

- **goframe-crud** - CRUD 模块快速生成
- **goframe-database** - 数据库操作专家
- **goframe-testing** - 测试专家

---

**技能状态**: 已完成 ✅
**行数**: < 500 ✅
**资源文件**: 6 个 ✅
