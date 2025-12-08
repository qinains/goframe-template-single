# GoFrame 项目架构概览

## 核心原则

- **分层架构**：API → Controller → Service(接口) → Logic(实现) → DAO → Database
- **接口驱动**：Service层定义接口，Logic层实现具体逻辑
- **自动生成**：Service接口和DAO代码由GoFrame CLI自动生成
- **关注分离**：每层职责明确，便于维护和测试

## 1. 项目目录结构

```
goframe-template-single/
├── api/                          # API接口定义层
│   ├── auth/                    # 认证模块API
│   │   ├── auth.go              # 主接口定义
│   │   └── v1/                  # v1版本API定义
│   │       └── auth.go          # 请求/响应结构体
│   ├── product/                 # 产品模块API
│   └── ...                      # 其他模块
├── internal/                     # 内部实现
│   ├── cmd/                     # 应用入口
│   │   └── cmd.go              # 主程序，包含路由注册
│   ├── consts/                  # 常量定义
│   ├── controller/              # 控制器层
│   │   ├── auth/               # 认证控制器
│   │   │   ├── auth.go         # 基础控制器结构
│   │   │   ├── auth_v1_login.go # 登录实现
│   │   │   └── auth_v1_*.go    # 其他API实现
│   │   └── ...                 # 其他控制器
│   ├── dao/                    # 数据访问层
│   │   ├── user.go            # 对外DAO接口
│   │   ├── product.go         # 产品DAO接口
│   │   └── internal/          # GoFrame自动生成的代码
│   │       ├── dao.go         # DAO内部实现
│   │       └── do_user.go     # 数据对象
│   ├── logic/                  # 业务逻辑层（核心实现）
│   │   ├── auth/              # 认证业务逻辑
│   │   │   └── auth.go        # 实现IAuth接口
│   │   ├── middleware/        # 中间件逻辑
│   │   │   ├── i18n.go        # 国际化中间件
│   │   │   ├── response.go     # 响应中间件
│   │   │   ├── token.go        # JWT认证中间件
│   │   │   └── casbin.go       # 权控中间件
│   │   └── errcode/           # 错误码定义
│   │       └── errcode.go     # 统一错误码管理
│   ├── model/                  # 模型定义
│   │   ├── entity/            # 数据库实体
│   │   │   ├── user.go        # 用户实体
│   │   │   └── ...            # 其他实体
│   │   └── do/                # 数据操作对象
│   │       ├── user.go        # 用户数据对象
│   │       └── ...            # 其他数据对象
│   ├── service/               # 服务接口层（纯接口）
│   │   ├── auth.go           # 认证接口定义
│   │   ├── middleware.go     # 中间件接口定义
│   │   └── ...               # 其他服务接口
│   └── utility/              # 工具类
│       ├── casbin/          # Casbin权限管理
│       ├── response.go      # 响应工具
│       └── ...
└── manifest/                 # 配置文件
    └── config/
        └── config.yaml      # 主配置文件
```

## 2. 各层职责说明

### API层 (api/)
**职责**：定义对外接口契约，包含请求和响应结构体
- 定义RESTful API的输入输出
- 版本管理（如v1、v2）
- 参数验证规则

**示例**：
```go
// api/auth/v1/auth.go
type LoginReq struct {
    Username  string `json:"username" v:"required|length:3,20"`
    Password  string `json:"password" v:"required|length:6,20"`
    LoginType string `json:"loginType" v:"required|in:username,email,phone"`
}

type LoginRes struct {
    AccessToken string    `json:"accessToken"`
    TokenType   string    `json:"tokenType"`
    ExpiresIn   int64     `json:"expiresIn"`
    User        *UserInfo `json:"user"`
}
```

### Controller层 (internal/controller/)
**职责**：薄薄的接口层，负责参数转换和调用Logic层
- 接收HTTP请求
- 参数验证和转换
- 调用Logic层处理业务
- 格式化响应结果

**关键特点**：
- Controller本身不包含业务逻辑
- 每个API一个文件，便于管理
- 使用service调用Logic层实现

**实际示例**：
```go
// internal/controller/auth/auth_v1_login.go
func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
    // 构造Logic层输入参数
    input := &model.LoginInput{
        Username:  req.Username,
        Email:     req.Email,
        Phone:     req.Phone,
        Password:  req.Password,
        LoginType: req.LoginType,
        EmailCode: req.EmailCode,
        SmsCode:   req.SmsCode,
    }

    // 调用Logic层处理业务逻辑
    output, err := service.Auth().Login(ctx, input)
    if err != nil {
        return nil, err
    }

    // 转换用户信息
    userInfo := &v1.UserInfo{
        UserId:   output.User.UserId,
        Username: output.User.Username,
        Email:    output.User.Email,
        Phone:    output.User.Phone,
        Status:   output.User.Status,
    }

    // 构造API响应
    res = &v1.LoginRes{
        AccessToken: output.AccessToken,
        TokenType:   output.TokenType,
        ExpiresIn:   output.ExpiresIn,
        User:        userInfo,
    }

    return res, nil
}
```

### Service层 (internal/service/)
**职责**：纯接口定义层，定义服务契约
- 定义业务逻辑接口
- 由GoFrame CLI自动生成和维护
- Logic层实现这些接口

**注意**：不要手动编辑Service接口文件！

**实际示例**：
```go
// internal/service/auth.go - 开头注释明确说明
// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ================================================================================

type (
    IAuth interface {
        // Token OAuth2 Client Credentials授权获取访问令牌
        Token(ctx context.Context, in *model.TokenInput) (out *model.TokenOutput, err error)
        // Register 用户注册
        Register(ctx context.Context, in *model.RegisterInput) (out *model.RegisterOutput, err error)
        // Login 用户登录
        Login(ctx context.Context, in *model.LoginInput) (out *model.LoginOutput, err error)
        // ... 更多接口定义
    }
)

var (
    localAuth IAuth
)

func Auth() IAuth {
    if localAuth == nil {
        panic("implement not found for interface IAuth, forgot register?")
    }
    return localAuth
}

func RegisterAuth(i IAuth) {
    localAuth = i
}
```

### Logic层 (internal/logic/)
**职责**：**真正的业务逻辑实现层**
- 实现Service定义的所有接口
- 包含所有业务规则和流程
- 事务管理
- 缓存操作
- 调用DAO层进行数据操作

**核心特点**：
- 这是项目的核心，包含所有业务逻辑
- 通过init()函数注册到Service层
- 可以调用其他Logic服务

**实际示例**：
```go
// internal/logic/auth/auth.go
type sAuth struct {
    casbinMgr *casbin.EnforcerManager
}

func New() service.IAuth {
    return &sAuth{}
}

func init() {
    service.RegisterAuth(New())
}

// Login 用户登录 - 实际业务逻辑
func (s *sAuth) Login(ctx context.Context, in *model.LoginInput) (out *model.LoginOutput, err error) {
    var user *entity.User

    // 根据登录类型查询用户
    switch in.LoginType {
    case "username":
        err = dao.User.Ctx(ctx).
            Where(do.User{
                Username: in.Username,
                Status:   consts.UserStatusEnabled,
            }).
            Scan(&user)
    // ... 其他登录类型处理
    }

    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError)
    }

    // 验证密码
    err = s.verifyPassword(ctx, user.Password, in.Password)
    if err != nil {
        return nil, errcode.New(ctx, errcode.UserInvalidCredentials)
    }

    // 生成JWT令牌
    // ... JWT生成逻辑

    return out, nil
}
```

### DAO层 (internal/dao/)
**职责**：数据访问层，封装数据库操作
- 提供面向对象的数据访问接口
- 支持缓存（.Cache()方法）
- 事务支持
- 分为外部接口和内部实现两部分

**使用示例**：
```go
// 带缓存的查询 - 实际项目中的用法
err = dao.Oauth2Client.Ctx(ctx).Cache(gdb.CacheOption{
    Duration: time.Hour,
    Name:     "oauth2_client:" + in.ClientId + "_" + in.ClientSecret,
    Force:    false,
}).Where(dao.Oauth2Client.Columns().ClientId, in.ClientId).
    Where(dao.Oauth2Client.Columns().ClientSecret, in.ClientSecret).
    Scan(&client)

// 事务操作
err = dao.Order.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
    // 创建订单
    _, err := dao.Order.Ctx(ctx).Data(orderData).Insert()
    if err != nil {
        return err
    }

    // 创建订单项
    for _, item := range in.Items {
        _, err = dao.OrderItem.Ctx(ctx).
            Data(do.OrderItem{
                OrderId:   orderId,
                ProductId: item.ProductId,
                Quantity:  item.Quantity,
                Price:     item.Price,
            }).Insert()
        if err != nil {
            return err
        }
    }

    return nil
})
```

## 3. 路由注册方式

项目采用分组路由方式，在 `cmd/cmd.go` 中集中管理：

```go
// 公开路由组 - 不需要权限验证
s.Group("/api/v1", func(group *ghttp.RouterGroup) {
    group.Middleware(service.Middleware().I18n)
    group.Middleware(service.Middleware().Response)

    // 不需要登录 - 认证相关
    group.Bind(
        auth.NewV1().Login,
        auth.NewV1().Register,
        auth.NewV1().Token,
    )

    // 产品公开接口
    group.Bind(
        product.NewV1().ListProduct,
        product.NewV1().GetProduct,
        // ...
    )
})

// 一般用户路由组 - 只需要JWT Token验证
s.Group("/api/v1", func(group *ghttp.RouterGroup) {
    group.Middleware(service.Middleware().I18n)
    group.Middleware(service.Middleware().Response)
    group.Middleware(service.Middleware().Token)

    group.Bind(
        auth.NewV1().GetProfile,
        cart.NewV1(),
        order.NewV1(),
        // ...
    )
})

// 后台管理路由组 - 需要JWT Token + Casbin权限验证
s.Group("/api/v1/admin", func(group *ghttp.RouterGroup) {
    group.Middleware(service.Middleware().I18n)
    group.Middleware(service.Middleware().Response)
    group.Middleware(service.Middleware().Token)
    group.Middleware(service.Middleware().Casbin)

    group.Bind(
        config.NewV1(),
        casbin.NewV1(),
        product.NewV1().CreateProduct,
        // ...
    )
})
```

## 4. 数据流向

```
HTTP请求
    ↓
API层（定义结构）
    ↓
Controller层（参数转换）
    ↓
Service接口（定义契约）
    ↓
Logic层（业务逻辑实现）
    ↓
DAO层（数据访问）
    ↓
数据库
```

## 5. 架构优势

### 5.1 清晰的分层
- 每层职责明确，便于理解和维护
- 依赖关系清晰，避免循环依赖
- 易于进行单元测试

### 5.2 高度自动化
- GoFrame CLI自动生成Service接口和DAO代码
- 减少重复代码编写
- 保证代码一致性

### 5.3 灵活的扩展
- Logic层可以轻松调用其他Logic服务
- 支持复杂的业务逻辑组合
- 便于添加新的业务模块

### 5.4 统一的规范
- 统一的错误处理（errcode）
- 统一的响应格式（Response中间件）
- 统一的认证授权（JWT + Casbin）

## 6. 项目特色功能

### 6.1 完善的权限系统
- JWT Token认证
- Casbin RBAC权限控制
- 细粒度的权限管理

### 6.2 国际化支持
- 多语言错误信息
- 动态语言切换
- 本地化配置

### 6.3 中间件系统
- 可插拔的中间件架构
- 支持中间件链
- 灵活的请求处理

## 7. 最佳实践

### 7.1 遵循分层原则
- Controller层保持简单，不要包含业务逻辑
- Logic层是核心，实现所有业务规则
- 不要跨层调用，严格按照层级顺序

### 7.2 利用自动生成
- Service接口由CLI生成，不要手动编辑
- DAO代码自动生成，避免手写SQL
- 使用do包进行数据操作

### 7.3 统一错误处理
- 使用errcode包定义所有错误
- 错误信息支持国际化
- 记录详细的错误日志

### 7.4 合理使用缓存
- 在DAO层使用.Cache()方法
- 合理设置缓存时间
- 及时清理失效缓存

违反这些规则的代码将不会被接受！