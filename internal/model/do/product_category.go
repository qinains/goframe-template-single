// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductCategory is the golang structure of table product_category for DAO operations like Where/Data.
type ProductCategory struct {
	g.Meta      `orm:"table:product_category, do:true"`
	Id          any // 分类ID
	ParentId    any // 父分类ID，0表示顶级分类
	Name        any // 分类名称
	Code        any // 分类编码
	Description any // 分类描述
	Icon        any // 分类图标
	SortOrder   any // 排序
	Status      any // 状态:80=启用,20=禁用,99=删除
	CreatedAt   any // 创建时间
	UpdatedAt   any // 更新时间
	DeletedAt   any // 删除时间
}
