---
name: goframe-crud
description: GoFrame CRUD模块快速生成器，基于项目实际架构生成完整的增删改查功能。遵循项目的Controller-Logic-Service-DAO分层模式。
triggers:
  keywords:
    - "生成CRUD"
    - "新建模块"
    - "创建model"
    - "生成API"
    - "添加功能"
    - "实现增删改查"
    - "创建控制器"
    - "创建DAO"
  file_patterns:
    - "internal/controller/*"
    - "internal/logic/*"
    - "internal/dao/*"
    - "api/*/v1/*"
  intent_patterns:
    - "帮我生成.*模块"
    - "新建.*功能"
    - "实现.*API"
enforcement_level: warn
---

# GoFrame CRUD 快速生成技能

基于项目实际架构，为您生成符合规范的GoFrame CRUD模块。

## 项目架构说明

### 分层架构
- **API层**: 定义接口结构体，使用 `g.Meta` 标注路由信息
- **Controller层**: 处理HTTP请求，参数验证，调用Logic层
- **Logic层**: 实现业务逻辑，处理事务，调用DAO层
- **Service层**: 接口定义层（由GoFrame CLI自动生成）
- **DAO层**: 数据访问层，封装数据库操作，支持缓存

### 核心特性
- 统一错误处理（errcode包）
- 国际化支持（i18n）
- 统一响应格式（response.JsonResponse）
- DAO层缓存支持（.Cache方法）
- 参数验证（v标签）
- 权限控制（Casbin中间件）

## 使用方法

### 1. 基础CRUD生成
```
请帮我生成一个商品管理的CRUD模块
```

### 2. 指定字段
```
生成一个商品模块，包含：
- name: 商品名称，必填
- price: 价格，必填，数字
- categoryId: 分类ID，必填
- description: 商品描述，选填
- status: 状态（0-下架，1-上架）
```

## 生成模板

### 1. API接口定义

```go
// api/product/v1/product_create.go
package v1

import (
    "github.com/gogf/gf/v2/frame/g"
)

type (
    // ProductCreateReq 创建商品请求
    ProductCreateReq struct {
        g.Meta   `path:"/product" method:"POST" summary:"创建商品" tags:"商品管理"`
        Name     string  `json:"name" v:"required|length:3,100" dc:"商品名称"`
        Price    float64 `json:"price" v:"required|gt:0" dc:"商品价格"`
        Category uint64  `json:"categoryId" v:"required" dc:"分类ID"`
        Description string `json:"description" dc:"商品描述"`
        Status   int     `json:"status" v:"in:0,1" dc:"状态：0-下架，1-上架"`
    }

    // ProductCreateRes 创建商品响应
    ProductCreateRes struct {
        Id uint64 `json:"id" dc:"商品ID"`
    }
)

// api/product/v1/product_update.go
type (
    // ProductUpdateReq 更新商品请求
    ProductUpdateReq struct {
        g.Meta   `path:"/product/{id}" method:"PUT" summary:"更新商品" tags:"商品管理"`
        Id       uint64  `json:"id" v:"required" dc:"商品ID"`
        Name     string  `json:"name" v:"required|length:3,100" dc:"商品名称"`
        Price    float64 `json:"price" v:"required|gt:0" dc:"商品价格"`
        Category uint64  `json:"categoryId" v:"required" dc:"分类ID"`
        Description string `json:"description" dc:"商品描述"`
        Status   int     `json:"status" v:"in:0,1" dc:"状态：0-下架，1-上架"`
    }

    // ProductUpdateRes 更新商品响应
    ProductUpdateRes struct {
        Id uint64 `json:"id" dc:"商品ID"`
    }
)

// api/product/v1/product_get.go
type (
    // ProductGetReq 获取商品详情请求
    ProductGetReq struct {
        g.Meta `path:"/product/{id}" method:"GET" summary:"获取商品详情" tags:"商品管理"`
        Id     uint64 `json:"id" v:"required" dc:"商品ID"`
    }

    // ProductGetRes 获取商品详情响应
    ProductGetRes struct {
        Id          uint64  `json:"id" dc:"商品ID"`
        Name        string  `json:"name" dc:"商品名称"`
        Price       float64 `json:"price" dc:"商品价格"`
        CategoryId  uint64  `json:"categoryId" dc:"分类ID"`
        Description string  `json:"description" dc:"商品描述"`
        Status      int     `json:"status" dc:"状态"`
        CreatedAt   string  `json:"createdAt" dc:"创建时间"`
        UpdatedAt   string  `json:"updatedAt" dc:"更新时间"`
    }
)

// api/product/v1/product_list.go
type (
    // ProductListReq 获取商品列表请求
    ProductListReq struct {
        g.Meta   `path:"/products" method:"GET" summary:"获取商品列表" tags:"商品管理"`
        Page     int     `json:"page" v:"min:1" dc:"页码"`
        Size     int     `json:"size" v:"min:1|max:100" dc:"每页数量"`
        Name     string  `json:"name" dc:"商品名称（模糊搜索）"`
        Category uint64  `json:"category" dc:"分类筛选"`
        Status   int     `json:"status" v:"in:0,1" dc:"状态筛选"`
    }

    // ProductListRes 获取商品列表响应
    ProductListRes struct {
        List  []ProductGetRes `json:"list" dc:"商品列表"`
        Page  int             `json:"page" dc:"当前页"`
        Size  int             `json:"每页数量"`
        Total int             `json:"总数"`
    }
)

// api/product/v1/product_delete.go
type (
    // ProductDeleteReq 删除商品请求
    ProductDeleteReq struct {
        g.Meta `path:"/product/{id}" method:"DELETE" summary:"删除商品" tags:"商品管理"`
        Id     uint64 `json:"id" v:"required" dc:"商品ID"`
    }

    // ProductDeleteRes 删除商品响应
    ProductDeleteRes struct {
        Id uint64 `json:"id" dc:"删除的商品ID"`
    }
)
```

### 2. Controller层实现

```go
// internal/controller/product/product_v1.go
package product

import (
    "context"

    "goframe-template-single/api/product/v1"
    "goframe-template-single/internal/logic/product"
    "goframe-template-single/internal/service"
)

// ControllerV1 商品控制器
type ControllerV1 struct {
    productService service.IProduct
}

// NewControllerV1 创建商品控制器
func NewControllerV1() *ControllerV1 {
    return &ControllerV1{
        productService: service.Product(),
    }
}

// Create 创建商品
func (c *ControllerV1) Create(ctx context.Context, req *v1.ProductCreateReq) (res *v1.ProductCreateRes, err error) {
    // 参数验证已由框架自动处理

    // 调用业务逻辑
    id, err := c.productService.Create(ctx, &model.ProductCreateInput{
        Name:        req.Name,
        Price:       req.Price,
        CategoryId:  req.CategoryId,
        Description: req.Description,
        Status:      req.Status,
    })

    if err != nil {
        return nil, err
    }

    return &v1.ProductCreateRes{Id: id}, nil
}

// Update 更新商品
func (c *ControllerV1) Update(ctx context.Context, req *v1.ProductUpdateReq) (res *v1.ProductUpdateRes, err error) {
    err = c.productService.Update(ctx, &model.ProductUpdateInput{
        Id:          req.Id,
        Name:        req.Name,
        Price:       req.Price,
        CategoryId:  req.CategoryId,
        Description: req.Description,
        Status:      req.Status,
    })

    if err != nil {
        return nil, err
    }

    return &v1.ProductUpdateRes{Id: req.Id}, nil
}

// Get 获取商品详情
func (c *ControllerV1) Get(ctx context.Context, req *v1.ProductGetReq) (res *v1.ProductGetRes, err error) {
    product, err := c.productService.Get(ctx, req.Id)
    if err != nil {
        return nil, err
    }

    return &v1.ProductGetRes{
        Id:          product.Id,
        Name:        product.Name,
        Price:       product.Price,
        CategoryId:  product.CategoryId,
        Description: product.Description,
        Status:      product.Status,
        CreatedAt:   product.CreatedAt.Format("2006-01-02 15:04:05"),
        UpdatedAt:   product.UpdatedAt.Format("2006-01-02 15:04:05"),
    }, nil
}

// List 获取商品列表
func (c *ControllerV1) List(ctx context.Context, req *v1.ProductListReq) (res *v1.ProductListRes, err error) {
    // 设置默认值
    if req.Page == 0 {
        req.Page = 1
    }
    if req.Size == 0 {
        req.Size = 10
    }

    result, err := c.productService.List(ctx, &model.ProductListInput{
        Page:     req.Page,
        Size:     req.Size,
        Name:     req.Name,
        Category: req.Category,
        Status:   req.Status,
    })

    if err != nil {
        return nil, err
    }

    // 转换数据
    list := make([]v1.ProductGetRes, len(result.List))
    for i, item := range result.List {
        list[i] = v1.ProductGetRes{
            Id:          item.Id,
            Name:        item.Name,
            Price:       item.Price,
            CategoryId:  item.CategoryId,
            Description: item.Description,
            Status:      item.Status,
            CreatedAt:   item.CreatedAt.Format("2006-01-02 15:04:05"),
            UpdatedAt:   item.UpdatedAt.Format("2006-01-02 15:04:05"),
        }
    }

    return &v1.ProductListRes{
        List:  list,
        Page:  req.Page,
        Size:  req.Size,
        Total: result.Total,
    }, nil
}

// Delete 删除商品
func (c *ControllerV1) Delete(ctx context.Context, req *v1.ProductDeleteReq) (res *v1.ProductDeleteRes, err error) {
    err = c.productService.Delete(ctx, req.Id)
    if err != nil {
        return nil, err
    }

    return &v1.ProductDeleteRes{Id: req.Id}, nil
}
```

### 3. Logic层实现

```go
// internal/logic/product/product.go
package product

import (
    "context"

    "goframe-template-single/api/product/v1"
    "goframe-template-single/internal/consts"
    "goframe-template-single/internal/dao"
    "goframe-template-single/internal/logic/errcode"
    "goframe-template-single/internal/model"
    "goframe-template-single/internal/model/entity"
    "goframe-template-single/internal/service"

    "github.com/gogf/gf/v2/database/gdb"
    "github.com/gogf/gf/v2/errors/gcode"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/util/gconv"
)

// sProduct 业务逻辑实现
type sProduct struct {
    // 可以注入其他服务
    // categoryService service.ICategory
}

func init() {
    service.RegisterProduct(New())
}

// New 创建业务逻辑实例
func New() service.IProduct {
    return &sProduct{}
}

// Create 创建商品
func (s *sProduct) Create(ctx context.Context, in *model.ProductCreateInput) (uint64, error) {
    // 检查商品名称是否已存在
    exist, err := s.checkNameExists(ctx, 0, in.Name)
    if err != nil {
        return 0, err
    }
    if exist {
        return 0, errcode.New(ctx, errcode.ProductCodeExists)
    }

    // 创建商品记录
    result, err := dao.Product.Ctx(ctx).Data(g.Map{
        "name":        in.Name,
        "price":       in.Price,
        "category_id": in.CategoryId,
        "description": in.Description,
        "status":      in.Status,
    }).Insert()

    if err != nil {
        return 0, errcode.New(ctx, errcode.ProductCreateFailed, err)
    }

    id, _ := result.LastInsertId()
    return uint64(id), nil
}

// Update 更新商品
func (s *sProduct) Update(ctx context.Context, in *model.ProductUpdateInput) error {
    // 检查商品是否存在
    product, err := s.Get(ctx, in.Id)
    if err != nil {
        return err
    }

    // 检查商品名称是否已存在（排除自己）
    if in.Name != product.Name {
        exist, err := s.checkNameExists(ctx, in.Id, in.Name)
        if err != nil {
            return err
        }
        if exist {
            return errcode.New(ctx, errcode.ProductCodeExists)
        }
    }

    // 更新商品记录
    _, err = dao.Product.Ctx(ctx).Data(g.Map{
        "name":        in.Name,
        "price":       in.Price,
        "category_id": in.CategoryId,
        "description": in.Description,
        "status":      in.Status,
        "updated_at":  gtime.Now(),
    }).Where(dao.Product.Columns().Id, in.Id).Update()

    if err != nil {
        return errcode.New(ctx, errcode.ProductUpdateFailed, err)
    }

    return nil
}

// Get 获取商品详情
func (s *sProduct) Get(ctx context.Context, id uint64) (*model.ProductOutput, error) {
    var product *entity.Product

    err := dao.Product.Ctx(ctx).
        Cache(gdb.CacheOption{
            Name:     "product:" + gconv.String(id),
            Duration: time.Hour,
        }).
        Where(dao.Product.Columns().Id, id).
        Scan(&product)

    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
    }

    if product == nil {
        return nil, errcode.New(ctx, errcode.ProductNotFound)
    }

    return &model.ProductOutput{
        Id:          product.Id,
        Name:        product.Name,
        Price:       product.Price,
        CategoryId:  product.CategoryId,
        Description: product.Description,
        Status:      product.Status,
        CreatedAt:   product.CreatedAt,
        UpdatedAt:   product.UpdatedAt,
    }, nil
}

// List 获取商品列表
func (s *sProduct) List(ctx context.Context, in *model.ProductListInput) (*model.ProductListOutput, error) {
    m := dao.Product.Ctx(ctx)

    // 添加筛选条件
    if in.Name != "" {
        m = m.WhereLike(dao.Product.Columns().Name, "%"+in.Name+"%")
    }
    if in.Category > 0 {
        m = m.Where(dao.Product.Columns().CategoryId, in.Category)
    }
    if in.Status != -1 {
        m = m.Where(dao.Product.Columns().Status, in.Status)
    }

    // 只查询未删除的记录
    m = m.Where(dao.Product.Columns().DeletedAt, nil)

    // 获取总数
    total, err := m.Count()
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
    }

    // 分页查询
    var products []*entity.Product
    err = m.Page(in.Page, in.Size).
        OrderDesc(dao.Product.Columns().Id).
        Scan(&products)

    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
    }

    // 转换输出格式
    list := make([]*model.ProductOutput, len(products))
    for i, product := range products {
        list[i] = &model.ProductOutput{
            Id:          product.Id,
            Name:        product.Name,
            Price:       product.Price,
            CategoryId:  product.CategoryId,
            Description: product.Description,
            Status:      product.Status,
            CreatedAt:   product.CreatedAt,
            UpdatedAt:   product.UpdatedAt,
        }
    }

    return &model.ProductListOutput{
        List:  list,
        Page:  in.Page,
        Size:  in.Size,
        Total: int(total),
    }, nil
}

// Delete 删除商品（软删除）
func (s *sProduct) Delete(ctx context.Context, id uint64) error {
    // 检查商品是否存在
    _, err := s.Get(ctx, id)
    if err != nil {
        return err
    }

    // 软删除
    _, err = dao.Product.Ctx(ctx).Data(g.Map{
        "deleted_at": gtime.Now(),
    }).Where(dao.Product.Columns().Id, id).Update()

    if err != nil {
        return errcode.New(ctx, errcode.ProductDeleteFailed, err)
    }

    return nil
}

// checkNameExists 检查商品名称是否存在
func (s *sProduct) checkNameExists(ctx context.Context, excludeId uint64, name string) (bool, error) {
    count, err := dao.Product.Ctx(ctx).
        Where(dao.Product.Columns().Name, name).
        Where(dao.Product.Columns().DeletedAt, nil).
        WhereIf(excludeId > 0, dao.Product.Columns().Id+"!=", excludeId).
        Count()

    if err != nil {
        return false, err
    }

    return count > 0, nil
}
```

### 4. Service接口定义

```go
// internal/service/product.go
// 注意：这个文件由GoFrame CLI自动生成，不需要手动编辑

// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ================================================================================

package service

import (
    "context"
    "goframe-template-single/internal/model"
)

type (
    // IProduct 商品服务接口
    IProduct interface {
        // Create 创建商品
        Create(ctx context.Context, in *model.ProductCreateInput) (uint64, error)
        // Update 更新商品
        Update(ctx context.Context, in *model.ProductUpdateInput) error
        // Get 获取商品详情
        Get(ctx context.Context, id uint64) (*model.ProductOutput, error)
        // List 获取商品列表
        List(ctx context.Context, in *model.ProductListInput) (*model.ProductListOutput, error)
        // Delete 删除商品
        Delete(ctx context.Context, id uint64) error
    }
)

var (
    localProduct IProduct
)

func Product() IProduct {
    if localProduct == nil {
        panic("implement not found for interface IProduct, forgot register?")
    }
    return localProduct
}

func RegisterProduct(i IProduct) {
    localProduct = i
}
```

### 5. Model层定义

```go
// internal/model/product/product.go
package model

import (
    "time"
)

// ProductCreateInput 创建商品输入
type ProductCreateInput struct {
    Name        string  `json:"name" validate:"required,min=3,max=100"`
    Price       float64 `json:"price" validate:"required,gt=0"`
    CategoryId  uint64  `json:"categoryId" validate:"required"`
    Description string  `json:"description"`
    Status      int     `json:"status" validate:"oneof=0 1"`
}

// ProductUpdateInput 更新商品输入
type ProductUpdateInput struct {
    Id          uint64  `json:"id" validate:"required"`
    Name        string  `json:"name" validate:"required,min=3,max=100"`
    Price       float64 `json:"price" validate:"required,gt=0"`
    CategoryId  uint64  `json:"categoryId" validate:"required"`
    Description string  `json:"description"`
    Status      int     `json:"status" validate:"oneof=0 1"`
}

// ProductOutput 商品输出
type ProductOutput struct {
    Id          uint64    `json:"id"`
    Name        string    `json:"name"`
    Price       float64   `json:"price"`
    CategoryId  uint64    `json:"categoryId"`
    Description string    `json:"description"`
    Status      int       `json:"status"`
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
}

// ProductListInput 商品列表输入
type ProductListInput struct {
    Page     int    `json:"page" validate:"min=1"`
    Size     int    `json:"size" validate:"min=1,max=100"`
    Name     string `json:"name"`
    Category uint64 `json:"category"`
    Status   int    `json:"status" validate:"oneof=0 1 -1"` // -1表示不筛选
}

// ProductListOutput 商品列表输出
type ProductListOutput struct {
    List  []*ProductOutput `json:"list"`
    Page  int              `json:"page"`
    Size  int              `json:"size"`
    Total int              `json:"total"`
}
```

### 6. Entity模型

```go
// internal/model/entity/product.go
package entity

import (
    "time"
)

// Product 商品实体
type Product struct {
    // 主键
    Id uint64 `json:"id" orm:"id,primary"`

    // 基本信息
    Name        string  `json:"name" orm:"name,size:100"`
    Price       float64 `json:"price" orm:"price,precision(10,2)"`
    CategoryId  uint64  `json:"categoryId" orm:"category_id"`
    Description string  `json:"description" orm:"description,size:500"`
    Status      int     `json:"status" orm:"status,default(1)"`

    // 审计字段
    CreatedAt time.Time `json:"createdAt" orm:"created_at"`
    UpdatedAt time.Time `json:"updatedAt" orm:"updated_at"`
    DeletedAt *time.Time `json:"deletedAt" orm:"deleted_at"`

    // 关联字段
    Category *Category `json:"category,omitempty" orm:"relation:id"`
}

// TableName 设置表名
func (Product) TableName() string {
    return "product"
}
```

### 7. DO模型（用于查询）

```go
// internal/model/do/product.go
package do

import (
    "github.com/gogf/gf/v2/os/gtime"
)

// Product 商品DO模型
type Product struct {
    // 主键
    Id interface{} `json:"id"`

    // 基本信息
    Name        interface{} `json:"name"`
    Price       interface{} `json:"price"`
    CategoryId  interface{} `json:"categoryId"`
    Description interface{} `json:"description"`
    Status      interface{} `json:"status"`

    // 审计字段
    CreatedAt interface{} `json:"createdAt"`
    UpdatedAt interface{} `json:"updatedAt"`
    DeletedAt interface{} `json:"deletedAt"`
}
```

### 8. DAO层（由GoFrame CLI生成）

```bash
# 使用GoFrame CLI生成DAO
gf gen dao
```

### 9. 路由注册

```go
// cmd/cmd.go
func main() {
    s := g.Server()

    // 商品路由组
    apiV1 := s.Group("/api/v1")
    apiV1.Bind(
        // 应用中间件
        middleware.I18n,
        middleware.Response,
        middleware.Token,
        middleware.Casbin,

        // 绑定控制器
        product.NewControllerV1(),
    )
}
```

## 最佳实践

### 1. 错误处理

```go
// 使用统一的错误码
if err != nil {
    return nil, errcode.New(ctx, errcode.ProductNotFound)
}

// 带参数的错误
return nil, errcode.New(ctx, errcode.ProductInsufficientStock, productName, stock)
```

### 2. 缓存使用

```go
// DAO层缓存
err := dao.Product.Ctx(ctx).
    Cache(gdb.CacheOption{
        Name:     "product:" + gconv.String(id),
        Duration: time.Hour,
    }).
    Where(dao.Product.Columns().Id, id).
    Scan(&product)

// 清除缓存
g.DB().GetCore().ClearCache(ctx, dao.Product.Table())
```

### 3. 事务处理

```go
// 事务示例
return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
    // 扣减库存
    _, err := dao.Product.Ctx(tx).
        Where(dao.Product.Columns().Id, productId).
        Data(dao.Product.Columns().Stock, gdb.Raw("stock - ?", quantity)).
        Update()
    if err != nil {
        return err
    }

    // 创建订单
    _, err = dao.Order.Ctx(tx).Data(orderData).Insert()
    if err != nil {
        return err
    }

    return nil
})
```

### 4. 参数验证

```go
// 使用g.Meta的v标签
type CreateProductReq struct {
    g.Meta `path:"/product" method:"POST"`
    Name   string `json:"name" v:"required|length:3,100"`
    Price  int    `json:"price" v:"required|gt:0"`
}
```

## 生成命令

```bash
# 1. 生成所有文件
# 按照上述模板创建相应的文件

# 2. 生成DAO层
gf gen dao

# 3. 检查生成的代码
go build
```

## 注意事项

1. **Service接口**: 由GoFrame CLI自动生成，不要手动编辑
2. **DAO层**: 使用CLI生成，包含缓存和事务支持
3. **错误处理**: 使用errcode包创建国际化错误
4. **参数验证**: 使用v标签定义验证规则
5. **缓存策略**: 在DAO层使用Cache方法
6. **软删除**: 使用deleted_at字段实现软删除
7. **审计字段**: 包含created_at、updated_at、deleted_at