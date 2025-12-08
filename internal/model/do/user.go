// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// User is the golang structure of table user for DAO operations like Where/Data.
type User struct {
	g.Meta                        `orm:"table:user, do:true"`
	Id                            any // 用户ID
	Username                      any // 用户名
	Password                      any // 密码
	Email                         any // 邮箱
	Phone                         any // 手机号
	PartnerId                     any // 合作商ID
	PartnerUser                   any // 合作商用户ID
	Name                          any // 用户昵称
	Avatar                        any // 头像
	Age                           any // 用户年龄
	Profile                       any // 用户画像
	Language                      any // 用户语言偏好(zh/en)
	RegisterIp                    any // 注册时IP地址
	RegisterClientTimestamp       any // 注册时客户端UTC时间戳(毫秒)
	RegisterClientTimezoneOffset  any // 注册时客户端时区偏移(分钟)
	LastLoginIp                   any // 最后登录IP地址
	LastLoginClientTimestamp      any // 最后登录客户端UTC时间戳(毫秒)
	LastLoginClientTimezoneOffset any // 最后登录客户端时区偏移(分钟)
	PreferredTimezone             any // 用户设置的偏好时区
	Status                        any // 用户状态:80=启用,99=禁用
	CreatedAt                     any // 创建时间
	UpdatedAt                     any // 更新时间
	DeletedAt                     any // 删除时间
}
