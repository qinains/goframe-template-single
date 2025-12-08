// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Shipping is the golang structure for table shipping.
type Shipping struct {
	Id                uint64    `json:"id"                orm:"id"                  description:"物流记录ID"`                                                 // 物流记录ID
	ShippingNo        string    `json:"shippingNo"        orm:"shipping_no"         description:"物流单号"`                                                   // 物流单号
	OrderId           uint64    `json:"orderId"           orm:"order_id"            description:"订单ID"`                                                   // 订单ID
	ShippingCompanyId uint64    `json:"shippingCompanyId" orm:"shipping_company_id" description:"物流公司ID"`                                                 // 物流公司ID
	SenderInfo        string    `json:"senderInfo"        orm:"sender_info"         description:"发件人信息(JSON格式)"`                                          // 发件人信息(JSON格式)
	ReceiverInfo      string    `json:"receiverInfo"      orm:"receiver_info"       description:"收件人信息(JSON格式)"`                                          // 收件人信息(JSON格式)
	PackageInfo       string    `json:"packageInfo"       orm:"package_info"        description:"包裹信息(JSON格式)"`                                           // 包裹信息(JSON格式)
	Weight            float64   `json:"weight"            orm:"weight"              description:"重量(kg)"`                                                 // 重量(kg)
	Dimensions        string    `json:"dimensions"        orm:"dimensions"          description:"尺寸(JSON格式)"`                                             // 尺寸(JSON格式)
	ShippingFee       float64   `json:"shippingFee"       orm:"shipping_fee"        description:"运费"`                                                     // 运费
	Currency          string    `json:"currency"          orm:"currency"            description:"货币单位"`                                                   // 货币单位
	Status            int       `json:"status"            orm:"status"              description:"物流状态:10=待发货,20=已发货,30=运输中,40=派送中,50=已送达,60=配送失败,70=已退回"` // 物流状态:10=待发货,20=已发货,30=运输中,40=派送中,50=已送达,60=配送失败,70=已退回
	ShippedAt         time.Time `json:"shippedAt"         orm:"shipped_at"          description:"发货时间"`                                                   // 发货时间
	DeliveredAt       time.Time `json:"deliveredAt"       orm:"delivered_at"        description:"送达时间"`                                                   // 送达时间
	ReturnedAt        time.Time `json:"returnedAt"        orm:"returned_at"         description:"退回时间"`                                                   // 退回时间
	Remark            string    `json:"remark"            orm:"remark"              description:"备注"`                                                     // 备注
	CreatedAt         time.Time `json:"createdAt"         orm:"created_at"          description:"创建时间"`                                                   // 创建时间
	UpdatedAt         time.Time `json:"updatedAt"         orm:"updated_at"          description:"更新时间"`                                                   // 更新时间
	DeletedAt         time.Time `json:"deletedAt"         orm:"deleted_at"          description:"删除时间"`                                                   // 删除时间
}
