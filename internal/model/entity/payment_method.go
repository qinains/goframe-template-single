// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// PaymentMethod is the golang structure for table payment_method.
type PaymentMethod struct {
	Id          uint64    `json:"id"          orm:"id"          description:"支付方式ID"`                                   // 支付方式ID
	Code        string    `json:"code"        orm:"code"        description:"支付方式编码"`                                   // 支付方式编码
	Name        string    `json:"name"        orm:"name"        description:"支付方式名称"`                                   // 支付方式名称
	Provider    string    `json:"provider"    orm:"provider"    description:"支付提供商:wechat=微信,alipay=支付宝,stripe=Stripe"` // 支付提供商:wechat=微信,alipay=支付宝,stripe=Stripe
	Type        string    `json:"type"        orm:"type"        description:"支付类型:online=在线支付,offline=线下支付"`            // 支付类型:online=在线支付,offline=线下支付
	Description string    `json:"description" orm:"description" description:"支付方式描述"`                                   // 支付方式描述
	Icon        string    `json:"icon"        orm:"icon"        description:"支付方式图标"`                                   // 支付方式图标
	Config      string    `json:"config"      orm:"config"      description:"支付配置(JSON格式)"`                             // 支付配置(JSON格式)
	Enabled     int       `json:"enabled"     orm:"enabled"     description:"是否启用"`                                     // 是否启用
	SortOrder   int       `json:"sortOrder"   orm:"sort_order"  description:"排序"`                                       // 排序
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`                                     // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`                                     // 更新时间
	DeletedAt   time.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`                                     // 删除时间
}
