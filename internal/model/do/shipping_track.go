// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ShippingTrack is the golang structure of table shipping_track for DAO operations like Where/Data.
type ShippingTrack struct {
	g.Meta              `orm:"table:shipping_track, do:true"`
	Id                  any // 物流轨迹ID
	ShippingId          any // 物流记录ID
	TrackingAt          any // 轨迹时间
	TrackingStatus      any // 轨迹状态
	TrackingDescription any // 轨迹描述
	TrackingLocation    any // 轨迹位置
	OperatorName        any // 操作员
	OperatorContact     any // 联系方式
	CreatedAt           any // 创建时间
	DeletedAt           any // 删除时间
}
