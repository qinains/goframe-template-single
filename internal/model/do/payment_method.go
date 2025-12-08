// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// PaymentMethod is the golang structure of table payment_method for DAO operations like Where/Data.
type PaymentMethod struct {
	g.Meta      `orm:"table:payment_method, do:true"`
	Id          any // 支付方式ID
	Code        any // 支付方式编码
	Name        any // 支付方式名称
	Provider    any // 支付提供商:wechat=微信,alipay=支付宝,stripe=Stripe
	Type        any // 支付类型:online=在线支付,offline=线下支付
	Description any // 支付方式描述
	Icon        any // 支付方式图标
	Config      any // 支付配置(JSON格式)
	Enabled     any // 是否启用
	SortOrder   any // 排序
	CreatedAt   any // 创建时间
	UpdatedAt   any // 更新时间
	DeletedAt   any // 删除时间
}
