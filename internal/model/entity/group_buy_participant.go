// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// GroupBuyParticipant is the golang structure for table group_buy_participant.
type GroupBuyParticipant struct {
	Id             uint64    `json:"id"             orm:"id"              description:"参与记录ID"`                                  // 参与记录ID
	GroupBuyId     uint64    `json:"groupBuyId"     orm:"group_buy_id"    description:"拼团活动ID"`                                  // 拼团活动ID
	UserId         uint64    `json:"userId"         orm:"user_id"         description:"用户ID"`                                    // 用户ID
	OrderId        uint64    `json:"orderId"        orm:"order_id"        description:"订单ID"`                                    // 订单ID
	GroupPrice     float64   `json:"groupPrice"     orm:"group_price"     description:"拼团价格"`                                    // 拼团价格
	OriginalPrice  float64   `json:"originalPrice"  orm:"original_price"  description:"原价"`                                      // 原价
	DiscountAmount float64   `json:"discountAmount" orm:"discount_amount" description:"优惠金额"`                                    // 优惠金额
	JoinedAt       time.Time `json:"joinedAt"       orm:"joined_at"       description:"参与时间"`                                    // 参与时间
	PaymentAt      time.Time `json:"paymentAt"      orm:"payment_at"      description:"支付时间"`                                    // 支付时间
	CompleteAt     time.Time `json:"completeAt"     orm:"complete_at"     description:"完成时间"`                                    // 完成时间
	Status         int       `json:"status"         orm:"status"          description:"状态:10=待支付,20=已支付,30=拼团成功,40=拼团失败,50=已取消"` // 状态:10=待支付,20=已支付,30=拼团成功,40=拼团失败,50=已取消
	Remark         string    `json:"remark"         orm:"remark"          description:"备注"`                                      // 备注
	CreatedAt      time.Time `json:"createdAt"      orm:"created_at"      description:"创建时间"`                                    // 创建时间
	UpdatedAt      time.Time `json:"updatedAt"      orm:"updated_at"      description:"更新时间"`                                    // 更新时间
	DeletedAt      time.Time `json:"deletedAt"      orm:"deleted_at"      description:"删除时间"`                                    // 删除时间
}
