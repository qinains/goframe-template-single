// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Config is the golang structure of table config for DAO operations like Where/Data.
type Config struct {
	g.Meta      `orm:"table:config, do:true"`
	Id          any // 配置ID
	Group       any // 配置组
	Key         any // 配置键
	Description any // 配置描述
	Value       any // 配置值
	Status      any // 状态:80=启用,99=禁用
	CreatedAt   any // 创建时间
	UpdatedAt   any // 更新时间
}
