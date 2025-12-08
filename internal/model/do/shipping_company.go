// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ShippingCompany is the golang structure of table shipping_company for DAO operations like Where/Data.
type ShippingCompany struct {
	g.Meta              `orm:"table:shipping_company, do:true"`
	Id                  any // 物流公司ID
	Code                any // 物流公司编码
	Name                any // 物流公司名称
	Website             any // 官方网站
	Phone               any // 客服电话
	Description         any // 描述
	TrackingUrlTemplate any // 物流查询URL模板
	Enabled             any // 是否启用
	SortOrder           any // 排序
	CreatedAt           any // 创建时间
	UpdatedAt           any // 更新时间
}
