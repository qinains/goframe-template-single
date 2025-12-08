// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductDao is the data access object for the table product.
type ProductDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductColumns defines and stores column names for the table product.
type ProductColumns struct {
	Id                   string // 产品ID
	CategoryId           string // 分类ID
	Name                 string // 产品名称
	Code                 string // 产品编码
	Description          string // 产品描述
	ShortDescription     string // 产品简述
	Images               string // 产品图片列表(JSON数组)
	VideoUrl             string // 产品视频URL
	BusinessType         string // 业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具
	ProductType          string // 产品类型:standard=标准产品,custom=定制产品,bundle=套餐产品
	PriceType            string // 价格类型:fixed=固定价格,range=价格区间,custom=自定义价格
	Price                string // 标准价格
	OriginalPrice        string // 原价
	MinPrice             string // 最低价格(当price_type为range时)
	MaxPrice             string // 最高价格(当price_type为range时)
	Currency             string // 货币单位
	StockType            string // 库存类型:limited=有限库存,unlimited=无限库存
	StockQuantity        string // 库存数量
	StockAlertThreshold  string // 库存预警阈值
	SoldCount            string // 已售数量
	SubscriptionPeriod   string // 订阅周期:day,week,month,quarter,year
	SubscriptionDuration string // 订阅周期数量
	TrialPeriodDays      string // 试用天数
	AutoRenew            string // 是否自动续订
	VirtualType          string // 虚拟商品类型:software=软件,course=课程,ebook=电子书,music=音乐,video=视频
	DownloadUrl          string // 下载链接
	AccessUrl            string // 访问链接
	GameItemType         string // 游戏道具类型:weapon=武器,skin=皮肤,currency=游戏币,prop=道具
	GameItemRarity       string // 稀有度:common=普通,rare=稀有,epic=史诗,legendary=传说
	GameEffect           string // 游戏效果(JSON格式)
	Weight               string // 重量(kg)
	Dimensions           string // 尺寸:{"length":10,"width":10,"height":10}
	Tags                 string // 标签(JSON数组)
	Attributes           string // 自定义属性(JSON)
	IsFeatured           string // 是否推荐
	IsDigital            string // 是否数字商品
	RequiresShipping     string // 是否需要物流
	TaxInclusive         string // 价格是否含税
	Status               string // 状态:10=上架,20=下架,30=草稿,99=删除
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
	DeletedAt            string // 删除时间
}

// productColumns holds the columns for the table product.
var productColumns = ProductColumns{
	Id:                   "id",
	CategoryId:           "category_id",
	Name:                 "name",
	Code:                 "code",
	Description:          "description",
	ShortDescription:     "short_description",
	Images:               "images",
	VideoUrl:             "video_url",
	BusinessType:         "business_type",
	ProductType:          "product_type",
	PriceType:            "price_type",
	Price:                "price",
	OriginalPrice:        "original_price",
	MinPrice:             "min_price",
	MaxPrice:             "max_price",
	Currency:             "currency",
	StockType:            "stock_type",
	StockQuantity:        "stock_quantity",
	StockAlertThreshold:  "stock_alert_threshold",
	SoldCount:            "sold_count",
	SubscriptionPeriod:   "subscription_period",
	SubscriptionDuration: "subscription_duration",
	TrialPeriodDays:      "trial_period_days",
	AutoRenew:            "auto_renew",
	VirtualType:          "virtual_type",
	DownloadUrl:          "download_url",
	AccessUrl:            "access_url",
	GameItemType:         "game_item_type",
	GameItemRarity:       "game_item_rarity",
	GameEffect:           "game_effect",
	Weight:               "weight",
	Dimensions:           "dimensions",
	Tags:                 "tags",
	Attributes:           "attributes",
	IsFeatured:           "is_featured",
	IsDigital:            "is_digital",
	RequiresShipping:     "requires_shipping",
	TaxInclusive:         "tax_inclusive",
	Status:               "status",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	DeletedAt:            "deleted_at",
}

// NewProductDao creates and returns a new DAO object for table data access.
func NewProductDao(handlers ...gdb.ModelHandler) *ProductDao {
	return &ProductDao{
		group:    "default",
		table:    "product",
		columns:  productColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductDao) Columns() ProductColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *ProductDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
