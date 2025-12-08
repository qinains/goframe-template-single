// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CouponDao is the data access object for the table coupon.
type CouponDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  CouponColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// CouponColumns defines and stores column names for the table coupon.
type CouponColumns struct {
	Id                   string // 优惠券ID
	Code                 string // 优惠券代码
	Name                 string // 优惠券名称
	Description          string // 优惠券描述
	Type                 string // 优惠券类型:discount=折扣券,cash=现金券,shipping=运费券
	DiscountType         string // 折扣类型:percentage=百分比,fixed=固定金额
	DiscountValue        string // 折扣值
	MinAmount            string // 最低消费金额
	MaxDiscount          string // 最大折扣金额
	UsageLimit           string // 使用次数限制
	UserLimit            string // 每用户使用次数限制
	ApplicableProducts   string // 适用商品ID列表(JSON数组)
	ApplicableCategories string // 适用分类ID列表(JSON数组)
	ExcludeProducts      string // 排除商品ID列表(JSON数组)
	ValidFrom            string // 有效期开始时间
	ValidTo              string // 有效期结束时间
	Status               string // 状态:10=激活,20=已过期,30=禁用
	UsedCount            string // 已使用次数
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
	DeletedAt            string // 删除时间
}

// couponColumns holds the columns for the table coupon.
var couponColumns = CouponColumns{
	Id:                   "id",
	Code:                 "code",
	Name:                 "name",
	Description:          "description",
	Type:                 "type",
	DiscountType:         "discount_type",
	DiscountValue:        "discount_value",
	MinAmount:            "min_amount",
	MaxDiscount:          "max_discount",
	UsageLimit:           "usage_limit",
	UserLimit:            "user_limit",
	ApplicableProducts:   "applicable_products",
	ApplicableCategories: "applicable_categories",
	ExcludeProducts:      "exclude_products",
	ValidFrom:            "valid_from",
	ValidTo:              "valid_to",
	Status:               "status",
	UsedCount:            "used_count",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	DeletedAt:            "deleted_at",
}

// NewCouponDao creates and returns a new DAO object for table data access.
func NewCouponDao(handlers ...gdb.ModelHandler) *CouponDao {
	return &CouponDao{
		group:    "default",
		table:    "coupon",
		columns:  couponColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CouponDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CouponDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CouponDao) Columns() CouponColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CouponDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CouponDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CouponDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
