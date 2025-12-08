// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductSpec is the golang structure for table product_spec.
type ProductSpec struct {
	Id        uint64    `json:"id"        orm:"id"         description:"规格ID"`                                      // 规格ID
	ProductId uint64    `json:"productId" orm:"product_id" description:"产品ID"`                                      // 产品ID
	Name      string    `json:"name"      orm:"name"       description:"规格名称，如颜色、尺寸"`                               // 规格名称，如颜色、尺寸
	Type      string    `json:"type"      orm:"type"       description:"规格类型:option=选项,text=文本,number=数字,image=图片"` // 规格类型:option=选项,text=文本,number=数字,image=图片
	Required  int       `json:"required"  orm:"required"   description:"是否必选"`                                      // 是否必选
	SortOrder int       `json:"sortOrder" orm:"sort_order" description:"排序"`                                        // 排序
	Status    int       `json:"status"    orm:"status"     description:"状态:80=启用,20=禁用"`                            // 状态:80=启用,20=禁用
	CreatedAt time.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                      // 创建时间
	UpdatedAt time.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                      // 更新时间
	DeletedAt time.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`                                      // 删除时间
}
