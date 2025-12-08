// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ShippingTrack is the golang structure for table shipping_track.
type ShippingTrack struct {
	Id                  uint64    `json:"id"                  orm:"id"                   description:"物流轨迹ID"` // 物流轨迹ID
	ShippingId          uint64    `json:"shippingId"          orm:"shipping_id"          description:"物流记录ID"` // 物流记录ID
	TrackingAt          time.Time `json:"trackingAt"          orm:"tracking_at"          description:"轨迹时间"`   // 轨迹时间
	TrackingStatus      string    `json:"trackingStatus"      orm:"tracking_status"      description:"轨迹状态"`   // 轨迹状态
	TrackingDescription string    `json:"trackingDescription" orm:"tracking_description" description:"轨迹描述"`   // 轨迹描述
	TrackingLocation    string    `json:"trackingLocation"    orm:"tracking_location"    description:"轨迹位置"`   // 轨迹位置
	OperatorName        string    `json:"operatorName"        orm:"operator_name"        description:"操作员"`    // 操作员
	OperatorContact     string    `json:"operatorContact"     orm:"operator_contact"     description:"联系方式"`   // 联系方式
	CreatedAt           time.Time `json:"createdAt"           orm:"created_at"           description:"创建时间"`   // 创建时间
	DeletedAt           time.Time `json:"deletedAt"           orm:"deleted_at"           description:"删除时间"`   // 删除时间
}
