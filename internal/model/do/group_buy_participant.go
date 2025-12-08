// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// GroupBuyParticipant is the golang structure of table group_buy_participant for DAO operations like Where/Data.
type GroupBuyParticipant struct {
	g.Meta         `orm:"table:group_buy_participant, do:true"`
	Id             any // 参与记录ID
	GroupBuyId     any // 拼团活动ID
	UserId         any // 用户ID
	OrderId        any // 订单ID
	GroupPrice     any // 拼团价格
	OriginalPrice  any // 原价
	DiscountAmount any // 优惠金额
	JoinedAt       any // 参与时间
	PaymentAt      any // 支付时间
	CompleteAt     any // 完成时间
	Status         any // 状态:10=待支付,20=已支付,30=拼团成功,40=拼团失败,50=已取消
	Remark         any // 备注
	CreatedAt      any // 创建时间
	UpdatedAt      any // 更新时间
	DeletedAt      any // 删除时间
}
