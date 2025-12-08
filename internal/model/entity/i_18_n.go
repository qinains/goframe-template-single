// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// I18N is the golang structure for table i18n.
type I18N struct {
	Id          uint64    `json:"id"          orm:"id"          description:"主键ID"`           // 主键ID
	Language    string    `json:"language"    orm:"language"    description:"语言代码"`           // 语言代码
	Module      string    `json:"module"      orm:"module"      description:"模块"`             // 模块
	Key         string    `json:"key"         orm:"key"         description:"翻译键"`            // 翻译键
	Value       string    `json:"value"       orm:"value"       description:"翻译值"`            // 翻译值
	Description string    `json:"description" orm:"description" description:"描述"`             // 描述
	Status      int       `json:"status"      orm:"status"      description:"状态:80=启用,99=禁用"` // 状态:80=启用,99=禁用
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`           // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`           // 更新时间
	DeletedAt   time.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`           // 删除时间
}
