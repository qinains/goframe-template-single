// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Casbin is the golang structure of table casbin for DAO operations like Where/Data.
type Casbin struct {
	g.Meta `orm:"table:casbin, do:true"`
	Id     any // 策略ID
	Ptype  any // 策略类型
	V0     any // 主体
	V1     any // 对象
	V2     any // 动作
	V3     any // 扩展字段3
	V4     any // 扩展字段4
	V5     any // 扩展字段5
}
