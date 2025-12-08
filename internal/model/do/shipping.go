// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Shipping is the golang structure of table shipping for DAO operations like Where/Data.
type Shipping struct {
	g.Meta            `orm:"table:shipping, do:true"`
	Id                any // 物流记录ID
	ShippingNo        any // 物流单号
	OrderId           any // 订单ID
	ShippingCompanyId any // 物流公司ID
	SenderInfo        any // 发件人信息(JSON格式)
	ReceiverInfo      any // 收件人信息(JSON格式)
	PackageInfo       any // 包裹信息(JSON格式)
	Weight            any // 重量(kg)
	Dimensions        any // 尺寸(JSON格式)
	ShippingFee       any // 运费
	Currency          any // 货币单位
	Status            any // 物流状态:10=待发货,20=已发货,30=运输中,40=派送中,50=已送达,60=配送失败,70=已退回
	ShippedAt         any // 发货时间
	DeliveredAt       any // 送达时间
	ReturnedAt        any // 退回时间
	Remark            any // 备注
	CreatedAt         any // 创建时间
	UpdatedAt         any // 更新时间
	DeletedAt         any // 删除时间
}
