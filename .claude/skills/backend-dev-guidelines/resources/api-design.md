# GoFrame API设计规范

## 核心原则

- **RESTful设计**：遵循REST API设计原则
- **统一响应格式**：使用标准化的JSON响应
- **参数验证**：使用GoFrame的验证标签
- **版本管理**：通过路径或版本头管理API版本
- **国际化支持**：所有用户可见消息支持多语言

## 1. API结构定义

### 请求/响应结构
```go
// api/user/v1/user.go
package v1

import (
    "github.com/gogf/gf/v2/frame/g"
)

type (
    // 请求结构
    CreateUserReq struct {
        g.Meta `method:"post" path:"/user" summary:"创建用户" tags:"用户管理"`

        Username string `json:"username" v:"required|length:3,20" dc:"用户名，3-20个字符"`
        Email    string `json:"email" v:"required|email" dc:"邮箱地址"`
        Password string `json:"password" v:"required|length:6,20" dc:"密码，6-20个字符"`
        Nickname string `json:"nickname" v:"length:2,50" dc:"昵称，2-50个字符"`
        Avatar   string `json:"avatar" dc:"头像URL"`
    }

    CreateUserRes struct {
        UserId uint64 `json:"userId" dc:"用户ID"`
    }

    // 查询请求
    GetUserReq struct {
        g.Meta `method:"get" path:"/user/{id}" summary:"获取用户信息" tags:"用户管理"`

        Id uint64 `json:"id" v:"required" dc:"用户ID" in:"path"`
    }

    GetUserRes struct {
        UserId    uint64            `json:"userId" dc:"用户ID"`
        Username  string            `json:"username" dc:"用户名"`
        Email     string            `json:"email" dc:"邮箱"`
        Nickname  string            `json:"nickname" dc:"昵称"`
        Avatar   string            `json:"avatar" dc:"头像"`
        Status    consts.UserStatus `json:"status" dc:"状态:10=正常,20=禁用"`
        CreatedAt *gtime.Time       `json:"createdAt" dc:"创建时间"`
        UpdatedAt *gtime.Time       `json:"updatedAt" dc:"更新时间"`
    }

    // 列表请求
    ListUserReq struct {
        g.Meta `method:"get" path:"/users" summary:"获取用户列表" tags:"用户管理"`

        Page     int                `json:"page" v:"min:1" dc:"页码，从1开始"`
        Size     int                `json:"size" v:"min:1|max:100" dc:"每页数量，最大100"`
        Status   consts.UserStatus  `json:"status" dc:"状态过滤"`
        Keyword  string             `json:"keyword" dc:"关键词搜索"`
    }

    ListUserRes struct {
        Users []*UserInfo `json:"users" dc:"用户列表"`
        Total int         `json:"total" dc:"总数"`
    }

    // 更新请求
    UpdateUserReq struct {
        g.Meta `method:"put" path:"/user/{id}" summary:"更新用户信息" tags:"用户管理"`

        Id       uint64 `json:"id" v:"required" dc:"用户ID" in:"path"`
        Nickname string `json:"nickname" v:"length:2,50" dc:"昵称"`
        Avatar  string `json:"avatar" dc:"头像URL"`
    }

    UpdateUserRes struct {
        Success bool `json:"success" dc:"是否成功"`
    }

    // 用户信息（用于列表）
    UserInfo struct {
        UserId   uint64             `json:"userId" dc:"用户ID"`
        Username string             `json:"username" dc:"用户名"`
        Nickname string             `json:"nickname" dc:"昵称"`
        Status   consts.UserStatus  `json:"status" dc:"状态"`
        CreatedAt *gtime.Time       `json:"createdAt" dc:"创建时间"`
    }
)
```

### 嵌入结构体使用指针
```go
type CheckSubscriptionStatusRes struct {
    g.Meta `method:"get" path:"/subscription/status" summary:"检查订阅状态" tags:"订阅管理"`

    // 使用指针类型以区分零值和未设置
    TrialGift        *TrialGift        `json:"trialGift,omitempty" dc:"试用礼包信息"`
    UserSubscription *UserSubscription `json:"userSubscription,omitempty" dc:"用户订阅信息"`

    // 可选字段使用指针
    ExpireTime *gtime.Time `json:"expireTime,omitempty" dc:"过期时间"`
}

type TrialGift struct {
    GiftId     uint64 `json:"giftId" dc:"礼包ID"`
    GiftName   string `json:"giftName" dc:"礼包名称"`
    Status     int    `json:"status" dc:"状态"`
}

type UserSubscription struct {
    SubscriptionId    uint64     `json:"subscriptionId" dc:"订阅ID"`
    SubscriptionPlan  *PlanItem `json:"subscriptionPlan" dc:"订阅计划"`
    Status           int       `json:"status" dc:"状态"`
    ExpireTime       *gtime.Time `json:"expireTime" dc:"过期时间"`
}

type PlanItem struct {
    PlanId   uint64 `json:"planId" dc:"计划ID"`
    PlanName string `json:"planName" dc:"计划名称"`
    Price    float64 `json:"price" dc:"价格"`
}
```

### Header参数提取
```go
type WeChatV3CallbackReq struct {
    g.Meta `method:"post" path:"/payment/callback/wechat" summary:"微信支付回调" tags:"支付"`

    // 请求体字段
    Id        string `json:"id" dc:"通知ID，微信支付回调的唯一标识"`
    EventType string `json:"eventType" dc:"通知类型"`

    // 使用 in:"header" 标签从请求头提取参数
    WechatpaySerial    string `in:"header" dc:"HTTP请求头: 微信支付平台证书序列号"`
    WechatpaySignature string `in:"header" dc:"HTTP请求头: 签名值"`
    WechatpayTimestamp string `in:"header" dc:"HTTP请求头: 时间戳"`
    WechatpayNonce     string `in:"header" dc:"HTTP请求头: 随机字符串"`
}

type FileUploadReq struct {
    g.Meta `method:"post" path:"/file/upload" summary:"文件上传" tags:"文件管理"`

    // 从header获取文件类型
    FileType string `in:"header" dc:"文件类型"`

    // 从header获取上传者ID
    UploaderId uint64 `in:"header" dc:"上传者ID"`

    // 从header获取业务类型
    BusinessType string `in:"header" dc:"业务类型"`
}
```

## 2. 参数验证标签

### 常用验证规则
```go
type CreateUserReq struct {
    // 基础验证
    Username string `v:"required" dc:"必填"`
    Email    string `v:"required|email" dc:"必填且必须是有效邮箱"`

    // 长度验证
    Password string `v:"required|length:6,20" dc:"必填，长度6-20个字符"`
    Nickname string `v:"length:2,50" dc:"可选，长度2-50个字符"`

    // 数值验证
    Age      int    `v:"min:18|max:100" dc:"年龄，18-100岁"`
    Score    float64 `v:"between:0,100" dc:"分数，0-100之间"`

    // 枚举验证
    Gender   string `v:"in:male,female,other" dc:"性别：male,female,other"`
    Status   int    `v:"in:1,2,3" dc:"状态：1=启用,2=禁用,3=删除"`

    // 正则验证
    Phone    string `v:"regex:^1[3-9]\\d{9}$" dc:"手机号"`
    IdCard   string `v:"regex:^\\d{17}[\\dX]$" dc:"身份证号"`

    // 自定义验证
    Password string `v:"required|custom:checkPasswordStrength" dc:"密码强度检查"`
}

// 自定义验证函数
func CheckPasswordStrength(value interface{}) bool {
    if password, ok := value.(string); ok {
        // 至少包含数字和字母
        return len(password) >= 8 &&
               regexp.MustCompile(`\d`).MatchString(password) &&
               regexp.MustCompile(`[a-zA-Z]`).MatchString(password)
    }
    return false
}
```

### 复杂验证
```go
type CreateOrderReq struct {
    // 商品列表验证
    Items []OrderItem `v:"required|array" dc:"商品列表"`
}

type OrderItem struct {
    ProductId uint64  `v:"required" dc:"商品ID"`
    Quantity  int     `v:"required|min:1" dc:"数量，至少1个"`
    Price     float64 `v:"required|min:0.01" dc:"价格，必须大于0"`

    // 条件验证
    CustomData string `v:"required-if:Type,custom" dc:"当Type为custom时必填"`

    // 数组验证
    Tags []string `v:"array|max:5" dc:"标签，最多5个"`
}

// 条件验证函数
func ValidateConditional(value interface{}, rule string, data interface{}) bool {
    if rule == "required-if:Type,custom" {
        req, ok := data.(*CreateOrderReq)
        if ok && req.Type == "custom" {
            if str, ok := value.(string); ok {
                return str != ""
            }
        }
    }
    return true
}
```

## 3. 响应格式

### 标准响应结构
```go
// Response中间件自动处理
type JsonResponse struct {
    Code int         `json:"code"`  // 0=成功, 其他=错误码
    Msg  *string     `json:"msg,omitempty"`  // 国际化的错误消息
    Data interface{} `json:"data,omitempty"` // 响应数据
}

// 成功响应
{
    "code": 0,
    "data": {
        "userId": 12345,
        "username": "john_doe"
    }
}

// 错误响应
{
    "code": 1001,
    "msg": "用户不存在"
}
```

### 分页响应
```go
type PaginationResponse struct {
    List  interface{} `json:"list" dc:"数据列表"`
    Total int         `json:"total" dc:"总数"`
    Page  int         `json:"page" dc:"当前页"`
    Size  int         `json:"size" dc:"每页数量"`
}

// Controller返回
return &v1.ListUserRes{
    Users: users,
    Total: total,
}, nil
```

### 流式响应
```go
func (c *ControllerV1) ExportData(ctx context.Context, req *v1.ExportDataReq) (res *v1.ExportDataRes, err error) {
    // 设置响应头
    c.Response.Header().Set("Content-Type", "application/octet-stream")
    c.Response.Header().Set("Content-Disposition", "attachment; filename=data.csv")

    // 流式写入
    writer := csv.NewWriter(c.Response.Writer)
    defer writer.Flush()

    // 写入数据...

    return
}
```

## 4. 版本管理

### 路径版本
```go
// api/v1/user/user.go
package v1

type CreateUserReq struct {
    g.Meta `path:"/api/v1/user" tags:"v1-用户"`
}

// api/v2/user/user.go
package v2

type CreateUserReq struct {
    g.Meta `path:"/api/v2/user" tags:"v2-用户"`

    // v2新增字段
    Profile *UserProfile `json:"profile,omitempty" dc:"用户档案"`
}
```

### Header版本
```go
type CreateUserReq struct {
    g.Meta `path:"/api/user" tags:"用户"`

    APIVersion string `in:"header" dc:"API版本，如：v1, v2"`
}
```

## 5. 国际化支持

### 错误消息国际化
```go
type UpdateUserReq struct {
    Username string `v:"required|length:3,20" dc:"用户名，3-20个字符"`
}

// 验证失败会自动根据Accept-Language返回对应语言的错误消息
// zh-CN: "用户名不能为空"
// en-US: "Username is required"
```

### 业务消息国际化
```go
// Controller中
if user.Status != consts.UserStatusActive {
    return nil, errcode.New(ctx, errcode.UserDisabled)
}

// errcode自动国际化
// zh-CN: "用户已禁用"
// en-US: "User is disabled"
```

## 6. 文档生成

### Swagger注解
```go
type CreateUserReq struct {
    g.Meta `method:"post" path:"/user" summary:"创建用户"
           tags:"用户管理" description:"创建新用户账户"`

    Username string `json:"username" v:"required|length:3,20"
             dc:"用户名，3-20个字符，只能包含字母、数字和下线"
             example:"john_doe"`

    Email    string `json:"email" v:"required|email"
             dc:"邮箱地址，必须有效"
             example:"john@example.com"`

    Password string `json:"password" v:"required|length:6,20"
             dc:"密码，6-20个字符，必须包含字母和数字"
             example:"secret123"`
}
```

### API文档生成
```bash
# 生成API文档
gf gen swagger

# 访问文档
# http://localhost:8000/swagger/
```

## 7. 最佳实践

1. **命名规范**：
   - 请求结构：XxxReq
   - 响应结构：XxxRes
   - 通用结构：XxxInfo、XxxInput、XxxOutput

2. **参数位置**：
   - 路径参数：`in:"path"`
   - 查询参数：`in:"query"`
   - 请求体：默认（不标注）
   - Header参数：`in:"header"`

3. **验证规则**：
   - 必填字段：`v:"required"`
   - 类型检查：`v:"email"`, `v:"url"`
   - 长度限制：`v:"length:min,max"`
   - 枚举值：`v:"in:value1,value2"`

4. **响应格式**：
   - 成功：直接返回数据
   - 错误：返回errcode，中间件处理响应格式
   - 分页：包含total、page、size信息

5. **国际化**：
   - 所有用户可见的消息必须支持多语言
   - 使用errcode创建业务错误
   - 验证错误自动国际化

违反这些规则的代码将不会被接受！