# GoFrame Logic层和DAO层开发指南

## 核心原则

- **分层清晰**：Controller → Logic → DAO，没有独立的Service实现层
- **接口驱动**：service包定义接口，logic包实现具体业务逻辑
- **依赖注入**：Logic层通过service包获取接口实例
- **事务管理**：在Logic层使用DAO的事务管理功能
- **错误统一**：使用errcode包统一错误处理

## 1. Service接口设计（interface定义）

### 接口定义规范

Service层只包含接口定义，由GoFrame CLI自动生成和维护：

```go
// internal/service/auth.go
// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ================================================================================

package service

import (
    "context"
    "goframe-template-single/internal/model"
    "goframe-template-single/internal/model/entity"
    "github.com/gogf/gf/v2/database/gdb"
)

type (
    IAuth interface {
        // Token OAuth2 Client Credentials授权获取访问令牌
        Token(ctx context.Context, in *model.TokenInput) (out *model.TokenOutput, err error)
        // Register 用户注册
        Register(ctx context.Context, in *model.RegisterInput) (out *model.RegisterOutput, err error)
        // Login 用户登录
        Login(ctx context.Context, in *model.LoginInput) (out *model.LoginOutput, err error)
        // GetProfile 获取用户资料
        GetProfile(ctx context.Context, in *model.GetProfileInput) (out *model.GetProfileOutput, err error)
        // GetUserSubject 获取用户主体标识
        GetUserSubject(ctx context.Context, userId uint64) string
        // Init 初始化Casbin管理器
        Init(ctx context.Context, db gdb.DB) error
        // GetUserRoles 获取用户角色列表
        GetUserRoles(ctx context.Context, userId uint64) []string
        // CheckPermission 检查用户权限
        CheckPermission(ctx context.Context, userId uint64, resource string, action string) (bool, error)
        // HasRole 检查用户是否有指定角色
        HasRole(ctx context.Context, userId uint64, roleCode string) (bool, error)
        // AddPolicy 添加权限策略
        AddPolicy(ctx context.Context, roleCode string, resource string, action string) error
        // RemovePolicy 删除权限策略
        RemovePolicy(ctx context.Context, roleCode string, resource string, action string) error
        // GetPolicies 获取所有权限策略
        GetPolicies(ctx context.Context) [][]string
        // AddRoleForUser 为用户添加角色
        AddRoleForUser(ctx context.Context, userId uint64, roleCode string) error
        // RemoveRoleForUser 移除用户的角色
        RemoveRoleForUser(ctx context.Context, userId uint64, roleCode string) error
        // GetUserList 获取用户列表
        GetUserList(ctx context.Context, page int, size int) ([]*entity.User, int, error)
        // GetRoleList 获取角色列表
        GetRoleList(ctx context.Context) ([]*entity.Role, error)
        // GetPermissionList 获取权限列表
        GetPermissionList(ctx context.Context) ([]*entity.Permission, error)
        // 管理功能
        CreateUser(ctx context.Context, username string, password string, email string, phone string, roleIds []uint64) (*entity.User, error)
        UpdateUser(ctx context.Context, userId uint64, username string, email string, phone string, roleIds []uint64) error
        DeleteUser(ctx context.Context, userId uint64) error
        CreateRole(ctx context.Context, name string, code string, description string) (*entity.Role, error)
        UpdateRole(ctx context.Context, roleId uint64, name string, code string, description string) error
        DeleteRole(ctx context.Context, roleId uint64) error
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

## 2. Logic层实现

### Logic层结构

Logic层是真正的业务逻辑实现层，包含所有业务规则和流程：

```go
// internal/logic/auth/auth.go
package auth

import (
    "context"
    "fmt"
    "time"

    "golang.org/x/crypto/bcrypt"
    "github.com/gogf/gf/v2/database/gdb"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/os/gcache"
    "github.com/gogf/gf/v2/util/gconv"
    "github.com/gogf/gf/v2/util/grand"
    "github.com/gogf/gf/v2/util/guid"
    "github.com/golang-jwt/jwt/v5"

    "goframe-template-single/internal/consts"
    "goframe-template-single/internal/dao"
    "goframe-template-single/internal/logic/errcode"
    "goframe-template-single/internal/model"
    "goframe-template-single/internal/model/do"
    "goframe-template-single/internal/model/entity"
    "goframe-template-single/internal/service"
    "goframe-template-single/internal/utility/casbin"
)

type sAuth struct {
    casbinMgr *casbin.EnforcerManager
}

func New() service.IAuth {
    return &sAuth{}
}

func init() {
    service.RegisterAuth(New())
}

// encryptPassword 密码加密 - 使用 bcrypt
func (s *sAuth) encryptPassword(ctx context.Context, password string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
    }
    return string(hash), nil
}

// verifyPassword 验证密码 - 使用 bcrypt
func (s *sAuth) verifyPassword(ctx context.Context, hashedPassword, password string) error {
    err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
    if err != nil {
        return errcode.New(ctx, errcode.UserInvalidCredentials)
    }
    return nil
}

// Token OAuth2 Client Credentials授权获取访问令牌
func (s *sAuth) Token(ctx context.Context, in *model.TokenInput) (out *model.TokenOutput, err error) {
    // 验证授权类型
    if in.GrantType != "clientCredentials" {
        return nil, errcode.New(ctx, errcode.Oauth2UnsupportedGrantType)
    }

    // 验证客户端凭据
    if in.ClientId == "" || in.ClientSecret == "" {
        return nil, errcode.New(ctx, errcode.Oauth2InvalidRequest)
    }

    // 从数据库验证客户端凭据并获取客户端信息（带缓存）
    var client *entity.Oauth2Client
    err = dao.Oauth2Client.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour,
        Name:     "oauth2_client:" + in.ClientId + "_" + in.ClientSecret,
        Force:    false,
    }).Where(dao.Oauth2Client.Columns().ClientId, in.ClientId).
        Where(dao.Oauth2Client.Columns().ClientSecret, in.ClientSecret).
        Scan(&client)
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError)
    }

    if client == nil {
        return nil, errcode.New(ctx, errcode.Oauth2InvalidClient)
    }

    // 从数据库获取令牌过期时间
    expiresIn := int64(client.ExpiresIn)

    // 生成JWT Id (jti)
    jti := guid.S()

    // 令牌发行者 (iss)
    iss := "https://auth.goframe-template-single.com"

    // 令牌受众 (aud)
    aud := "https://api.goframe-template-single.com/v1"

    // 生成时间 (iat)
    iat := time.Now().Unix()

    // 过期时间 (exp)
    exp := iat + expiresIn

    // 创建JWT令牌
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "jti": jti,
        "iss": iss,
        "sub": client.ClientId,
        "aud": aud,
        "iat": iat,
        "exp": exp,
        "client_id": client.ClientId,
        "scope": client.Scope,
    })

    // 使用客户端密钥作为签名密钥
    accessToken, err := token.SignedString([]byte(in.ClientSecret))
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
    }

    // 构造响应
    out = &model.TokenOutput{
        AccessToken: accessToken,
        TokenType:   "bearer",
        ExpiresIn:   expiresIn,
        Scope:       client.Scope,
    }

    return out, nil
}

// Register 用户注册
func (s *sAuth) Register(ctx context.Context, in *model.RegisterInput) (out *model.RegisterOutput, err error) {
    // 检查用户名是否已存在
    var existingUser *entity.User
    err = dao.User.Ctx(ctx).
        Where(dao.User.Columns().Username, in.Username).
        Scan(&existingUser)
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError)
    }
    if existingUser != nil {
        return nil, errcode.New(ctx, errcode.UserUsernameExists)
    }

    // 检查邮箱是否已存在
    err = dao.User.Ctx(ctx).
        Where(dao.User.Columns().Email, in.Email).
        Scan(&existingUser)
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError)
    }
    if existingUser != nil {
        return nil, errcode.New(ctx, errcode.UserEmailExists)
    }

    // 加密密码
    hashedPassword, err := s.encryptPassword(ctx, in.Password)
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
    }

    // 获取客户端信息
    r := g.RequestFromCtx(ctx)
    clientIP := r.GetClientIp()
    clientTime := time.Now()

    // 创建用户
    lastInsertId, err := dao.User.Ctx(ctx).Data(do.User{
        Username:                in.Username,
        Email:                   in.Email,
        Phone:                   in.Phone,
        Password:                hashedPassword,
        PartnerId:               consts.DefaultPartnerId,
        Status:                  consts.UserStatusEnabled,
        RegisterIp:              clientIP,
        RegisterClientTimestamp: clientTime,
        Language:                service.I18N().GetLanguage(ctx),
    }).InsertAndGetId()
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError)
    }

    // 记录日志
    g.Log().Infof(ctx, "user registered successfully: username=%s, email=%s, userId=%d",
        in.Username, in.Email, lastInsertId)

    // 构造响应
    out = &model.RegisterOutput{
        UserId:    uint64(lastInsertId),
        Username:  in.Username,
        Email:     in.Email,
        CreatedAt: clientTime,
    }

    return out, nil
}

// Login 用户登录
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
    case "email":
        err = dao.User.Ctx(ctx).
            Where(do.User{
                Email:  in.Email,
                Status: consts.UserStatusEnabled,
            }).
            Scan(&user)
    case "phone":
        err = dao.User.Ctx(ctx).
            Where(do.User{
                Phone:  in.Phone,
                Status: consts.UserStatusEnabled,
            }).
            Scan(&user)
    default:
        return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
    }

    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError)
    }

    if user == nil {
        return nil, errcode.New(ctx, errcode.UserInvalidCredentials)
    }

    // 验证密码
    err = s.verifyPassword(ctx, user.Password, in.Password)
    if err != nil {
        return nil, errcode.New(ctx, errcode.UserInvalidCredentials)
    }

    // 生成JWT令牌
    expiresIn := int64(24 * 60 * 60) // 24小时
    jti := fmt.Sprintf("%d_%d", user.Id, time.Now().Unix())

    claims := jwt.MapClaims{
        "jti":      jti,
        "iss":      "https://auth.goframe-template-single.com",
        "sub":      fmt.Sprintf("%d", user.Id),
        "aud":      "https://api.goframe-template-single.com/v1",
        "iat":      time.Now().Unix(),
        "exp":      time.Now().Add(time.Duration(expiresIn) * time.Second).Unix(),
        "userId":   user.Id,
        "username": user.Name,
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    accessToken, err := token.SignedString([]byte("your-secret-key")) // 实际应用中应使用配置的密钥
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError)
    }

    // 更新最后登录信息
    r := g.RequestFromCtx(ctx)
    clientIP := r.GetClientIp()
    clientTime := time.Now()

    _, err = dao.User.Ctx(ctx).
        Where(dao.User.Columns().Id, user.Id).
        Data(do.User{
            LastLoginIp:                   clientIP,
            LastLoginClientTimestamp:      clientTime,
            LastLoginClientTimezoneOffset: 480, // UTC+8
        }).
        Update()
    if err != nil {
        g.Log().Warningf(ctx, "failed to update last login info for user %d: %v", user.Id, err)
    }

    // 记录登录日志
    g.Log().Infof(ctx, "user login successfully: userId=%d, username=%s, ip=%s",
        user.Id, user.Name, clientIP)

    // 构造响应
    out = &model.LoginOutput{
        AccessToken: accessToken,
        TokenType:   "bearer",
        ExpiresIn:   expiresIn,
        User: &model.UserInfo{
            UserId:   user.Id,
            Username: user.Name,
            Email:    user.Email,
            Phone:    user.Phone,
            Status:   consts.UserStatus(user.Status),
        },
    }

    return out, nil
}

// CreateUser 创建用户（管理员功能）
func (s *sAuth) CreateUser(ctx context.Context, username, password, email, phone string, roleIds []uint64) (*entity.User, error) {
    // 检查用户名是否已存在
    var existUser *entity.User
    err := dao.User.Ctx(ctx).
        Where(do.User{Username: username}).
        Scan(&existUser)
    if err != nil {
        return nil, err
    }
    if existUser != nil {
        return nil, errcode.New(ctx, errcode.UserAlreadyExists)
    }

    // 加密密码
    hashedPassword, err := s.encryptPassword(ctx, password)
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
    }

    // 在事务中创建用户和角色关联
    var user *entity.User
    err = dao.User.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        // 创建用户
        result, err := dao.User.Ctx(ctx).
            Data(do.User{
                Username: username,
                Password: hashedPassword,
                Email:    email,
                Phone:    phone,
                Status:   consts.UserStatusEnabled,
            }).
            Insert()
        if err != nil {
            return err
        }

        userId, err := result.LastInsertId()
        if err != nil {
            return err
        }

        // 查询创建的用户信息
        err = dao.User.Ctx(ctx).
            Where(do.User{Id: uint64(userId)}).
            Scan(&user)
        if err != nil {
            return err
        }

        // 添加用户角色关联
        for _, roleId := range roleIds {
            // 查询角色信息
            var role *entity.Role
            err = dao.Role.Ctx(ctx).
                Where(do.Role{Id: roleId}).
                Scan(&role)
            if err != nil {
                return err
            }
            if role != nil {
                err = s.AddRoleForUser(ctx, user.Id, role.Code)
                if err != nil {
                    return err
                }
            }
        }

        return nil
    })

    return user, err
}
```

## 3. DAO层使用

### DAO层规范

DAO层分为两部分：
1. 对外接口（`dao/*.go`）- 可以自定义方法
2. 内部实现（`dao/internal/*.go`）- GoFrame CLI自动生成

```go
// 查询单个用户
var user *entity.User
err := dao.User.Ctx(ctx).
    Where(dao.User.Columns().Id, userId).
    Scan(&user)

// 条件查询
err = dao.User.Ctx(ctx).
    Where(do.User{
        Username: in.Username,
        Status:   consts.UserStatusEnabled,
    }).
    Scan(&user)

// 复杂查询
err = dao.User.Ctx(ctx).
    As("u").
    InnerJoin(dao.UserRole.Table()+" ur", "ur."+dao.UserRole.Columns().UserId+" = u."+dao.User.Columns().Id).
    Where("u."+dao.User.Columns().Status, consts.UserStatusEnabled).
    Scan(&users)

// 分页查询
err = dao.User.Ctx(ctx).
    Page(page, size).
    OrderDesc(dao.User.Columns().CreatedAt).
    Scan(&users)

// 统计查询
count, err := dao.User.Ctx(ctx).
    Where(dao.User.Columns().Status, consts.UserStatusEnabled).
    Count()

// 插入并获取ID
lastInsertId, err := dao.User.Ctx(ctx).
    Data(do.User{
        Username: username,
        Email:    email,
    }).
    InsertAndGetId()

// 更新特定字段
_, err = dao.User.Ctx(ctx).
    Where(dao.User.Columns().Id, userId).
    Data(do.User{
        LastLoginIp: clientIP,
        UpdatedAt:   time.Now(),
    }).
    Update()
```

### DO（Data Object）使用

```go
// internal/model/do/user.go
package do

import (
    "github.com/gogf/gf/v2/frame/g"
    "goframe-template-single/internal/consts"
)

// User is the gorm data structure of table user.
type User struct {
    g.Meta   `orm:"table:user"`
    Id       uint64      `json:"id"`
    Username string      `json:"username"`
    Email    string      `json:"email"`
    Phone    string      `json:"phone"`
    Password string      `json:"password"`
    Status   string      `json:"status" default:"${UserStatusEnabled}"`
    // 其他字段...
}

// 使用 DO 进行数据操作
input := &do.LoginInput{
    Username: "admin",
    Password: "password",
}

err := dao.User.Ctx(ctx).Data(input).Insert()
```

## 4. 事务管理

### 使用DAO层事务

```go
// CreateOrder 创建订单
func (s *sOrder) CreateOrder(ctx context.Context, in *model.CreateOrderInput) (*model.CreateOrderOutput, error) {
    var orderId uint64

    // 使用事务确保数据一致性
    err := dao.Order.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        // 1. 创建订单
        orderData := do.Order{
            OrderNo:     s.generateOrderNo(),
            UserId:      in.UserId,
            TotalAmount: in.TotalAmount,
            Status:      consts.OrderStatusPending,
            CreatedAt:   time.Now(),
        }

        result, err := dao.Order.Ctx(ctx).Data(orderData).Insert()
        if err != nil {
            return errcode.New(ctx, errcode.CommonDatabaseError, err)
        }

        orderIdInt, err := result.LastInsertId()
        if err != nil {
            return errcode.New(ctx, errcode.CommonDatabaseError, err)
        }
        orderId = uint64(orderIdInt)

        // 2. 创建订单项
        for _, item := range in.Items {
            _, err = dao.OrderItem.Ctx(ctx).
                Data(do.OrderItem{
                    OrderId:   orderId,
                    ProductId: item.ProductId,
                    Quantity:  item.Quantity,
                    Price:     item.Price,
                    CreatedAt: time.Now(),
                }).
                Insert()
            if err != nil {
                return errcode.New(ctx, errcode.CommonDatabaseError, err)
            }
        }

        return nil
    })

    if err != nil {
        return nil, err
    }

    return &model.CreateOrderOutput{
        OrderId:   orderId,
        OrderNo:   s.generateOrderNo(),
        CreatedAt: time.Now(),
    }, nil
}
```

## 5. 缓存使用

### DAO层缓存和gcache结合使用

```go
// GetProductWithCache 获取产品信息（双重缓存）
func (s *sProduct) GetProductWithCache(ctx context.Context, productId uint64) (*entity.Product, error) {
    var product *entity.Product

    // 1. 先尝试从gcache获取
    cacheKey := fmt.Sprintf("product:id:%d", productId)
    if value, err := gcache.Get(ctx, cacheKey); err == nil && value != nil {
        if p, ok := value.(*entity.Product); ok {
            return p, nil
        }
    }

    // 2. 使用DAO层缓存
    err := dao.Product.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour * 2,  // 产品缓存2小时
        Name:     cacheKey,
    }).Where(dao.Product.Columns().Id, productId).
        Scan(&product)

    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
    }

    // 3. 将结果存入gcache
    if product != nil {
        gcache.Set(ctx, cacheKey, product, time.Hour)
    }

    return product, nil
}
```

## 6. 模型（Model）层

### Input/Output 模型定义

```go
// internal/model/auth.go
package model

import (
    "goframe-template-single/internal/model/entity"
)

// LoginInput 登录输入
type LoginInput struct {
    Username  string `json:"username"`
    Email     string `json:"email"`
    Phone     string `json:"phone"`
    Password  string `json:"password"`
    LoginType string `json:"loginType"`
    EmailCode string `json:"emailCode"`
    SmsCode   string `json:"smsCode"`
}

// LoginOutput 登录输出
type LoginOutput struct {
    AccessToken string    `json:"accessToken"`
    TokenType   string    `json:"tokenType"`
    ExpiresIn   int64     `json:"expiresIn"`
    User        *UserInfo `json:"user"`
}

// UserInfo 用户信息
type UserInfo struct {
    UserId   uint64 `json:"userId"`
    Username string `json:"username"`
    Email    string `json:"email"`
    Phone    string `json:"phone"`
    Status   string `json:"status"`
}
```

## 7. 最佳实践总结

### 1. 分层职责明确

- **Controller**: 处理HTTP请求，参数验证，调用Logic层，格式化响应
- **Logic**: 实现业务逻辑，事务管理，调用DAO层，错误处理
- **DAO**: 数据访问操作，由GoFrame CLI生成并维护
- **Service**: 仅定义接口，不包含实现

### 2. 依赖注入模式

```go
// Logic层实现时注册到service
func init() {
    service.RegisterAuth(New())
}

// 其他Logic层通过service获取接口
authService := service.Auth()
```

### 3. 错误处理规范

- 使用 errcode 包统一定义错误码
- 业务逻辑错误使用 errcode.New 创建
- 数据库错误等系统错误需要 wrap
- 记录详细的错误日志

### 4. 事务管理

- 在Logic层使用DAO的Transaction方法
- 事务内所有操作使用同一个ctx
- 返回错误时自动回滚

### 5. 缓存策略

- 使用GoFrame的Cache选项进行查询缓存
- 缓存key要有明确的命名规范
- 更新数据时及时清理相关缓存

违反这些规则的代码将不会被接受！