// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpec is the golang structure of table product_spec for DAO operations like Where/Data.
type ProductSpec struct {
	g.Meta    `orm:"table:product_spec, do:true"`
	Id        any // 规格ID
	ProductId any // 产品ID
	Name      any // 规格名称，如颜色、尺寸
	Type      any // 规格类型:option=选项,text=文本,number=数字,image=图片
	Required  any // 是否必选
	SortOrder any // 排序
	Status    any // 状态:80=启用,20=禁用
	CreatedAt any // 创建时间
	UpdatedAt any // 更新时间
	DeletedAt any // 删除时间
}
