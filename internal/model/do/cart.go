// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Cart is the golang structure of table cart for DAO operations like Where/Data.
type Cart struct {
	g.Meta        `orm:"table:cart, do:true"`
	Id            any // 购物车ID
	UserId        any // 用户ID
	SessionId     any // 游客会话ID
	TotalAmount   any // 购物车总金额
	TotalQuantity any // 购物车商品总数
	Currency      any // 货币单位
	ExpiresAt     any // 过期时间
	CreatedAt     any // 创建时间
	UpdatedAt     any // 更新时间
	DeletedAt     any // 删除时间
}
