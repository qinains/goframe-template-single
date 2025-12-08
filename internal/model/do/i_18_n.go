// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// I18N is the golang structure of table i18n for DAO operations like Where/Data.
type I18N struct {
	g.Meta      `orm:"table:i18n, do:true"`
	Id          any // 主键ID
	Language    any // 语言代码
	Module      any // 模块
	Key         any // 翻译键
	Value       any // 翻译值
	Description any // 描述
	Status      any // 状态:80=启用,99=禁用
	CreatedAt   any // 创建时间
	UpdatedAt   any // 更新时间
	DeletedAt   any // 删除时间
}
