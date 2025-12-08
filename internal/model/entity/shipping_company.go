// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ShippingCompany is the golang structure for table shipping_company.
type ShippingCompany struct {
	Id                  uint64    `json:"id"                  orm:"id"                    description:"物流公司ID"`    // 物流公司ID
	Code                string    `json:"code"                orm:"code"                  description:"物流公司编码"`    // 物流公司编码
	Name                string    `json:"name"                orm:"name"                  description:"物流公司名称"`    // 物流公司名称
	Website             string    `json:"website"             orm:"website"               description:"官方网站"`      // 官方网站
	Phone               string    `json:"phone"               orm:"phone"                 description:"客服电话"`      // 客服电话
	Description         string    `json:"description"         orm:"description"           description:"描述"`        // 描述
	TrackingUrlTemplate string    `json:"trackingUrlTemplate" orm:"tracking_url_template" description:"物流查询URL模板"` // 物流查询URL模板
	Enabled             int       `json:"enabled"             orm:"enabled"               description:"是否启用"`      // 是否启用
	SortOrder           int       `json:"sortOrder"           orm:"sort_order"            description:"排序"`        // 排序
	CreatedAt           time.Time `json:"createdAt"           orm:"created_at"            description:"创建时间"`      // 创建时间
	UpdatedAt           time.Time `json:"updatedAt"           orm:"updated_at"            description:"更新时间"`      // 更新时间
}
