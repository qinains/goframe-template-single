// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductCategory is the golang structure for table product_category.
type ProductCategory struct {
	Id          uint64    `json:"id"          orm:"id"          description:"分类ID"`                 // 分类ID
	ParentId    uint64    `json:"parentId"    orm:"parent_id"   description:"父分类ID，0表示顶级分类"`        // 父分类ID，0表示顶级分类
	Name        string    `json:"name"        orm:"name"        description:"分类名称"`                 // 分类名称
	Code        string    `json:"code"        orm:"code"        description:"分类编码"`                 // 分类编码
	Description string    `json:"description" orm:"description" description:"分类描述"`                 // 分类描述
	Icon        string    `json:"icon"        orm:"icon"        description:"分类图标"`                 // 分类图标
	SortOrder   int       `json:"sortOrder"   orm:"sort_order"  description:"排序"`                   // 排序
	Status      int       `json:"status"      orm:"status"      description:"状态:80=启用,20=禁用,99=删除"` // 状态:80=启用,20=禁用,99=删除
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`                 // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`                 // 更新时间
	DeletedAt   time.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`                 // 删除时间
}
