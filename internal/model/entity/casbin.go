// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Casbin is the golang structure for table casbin.
type Casbin struct {
	Id    uint64 `json:"id"    orm:"id"    description:"策略ID"`  // 策略ID
	Ptype string `json:"ptype" orm:"ptype" description:"策略类型"`  // 策略类型
	V0    string `json:"v0"    orm:"v0"    description:"主体"`    // 主体
	V1    string `json:"v1"    orm:"v1"    description:"对象"`    // 对象
	V2    string `json:"v2"    orm:"v2"    description:"动作"`    // 动作
	V3    string `json:"v3"    orm:"v3"    description:"扩展字段3"` // 扩展字段3
	V4    string `json:"v4"    orm:"v4"    description:"扩展字段4"` // 扩展字段4
	V5    string `json:"v5"    orm:"v5"    description:"扩展字段5"` // 扩展字段5
}
