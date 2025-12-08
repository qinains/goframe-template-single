// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// User is the golang structure for table user.
type User struct {
	Id                            uint64    `json:"id"                            orm:"id"                                description:"用户ID"`              // 用户ID
	Username                      string    `json:"username"                      orm:"username"                          description:"用户名"`               // 用户名
	Password                      string    `json:"password"                      orm:"password"                          description:"密码"`                // 密码
	Email                         string    `json:"email"                         orm:"email"                             description:"邮箱"`                // 邮箱
	Phone                         string    `json:"phone"                         orm:"phone"                             description:"手机号"`               // 手机号
	PartnerId                     uint64    `json:"partnerId"                     orm:"partner_id"                        description:"合作商ID"`             // 合作商ID
	PartnerUser                   string    `json:"partnerUser"                   orm:"partner_user"                      description:"合作商用户ID"`           // 合作商用户ID
	Name                          string    `json:"name"                          orm:"name"                              description:"用户昵称"`              // 用户昵称
	Avatar                        string    `json:"avatar"                        orm:"avatar"                            description:"头像"`                // 头像
	Age                           uint      `json:"age"                           orm:"age"                               description:"用户年龄"`              // 用户年龄
	Profile                       string    `json:"profile"                       orm:"profile"                           description:"用户画像"`              // 用户画像
	Language                      string    `json:"language"                      orm:"language"                          description:"用户语言偏好(zh/en)"`     // 用户语言偏好(zh/en)
	RegisterIp                    string    `json:"registerIp"                    orm:"register_ip"                       description:"注册时IP地址"`           // 注册时IP地址
	RegisterClientTimestamp       time.Time `json:"registerClientTimestamp"       orm:"register_client_timestamp"         description:"注册时客户端UTC时间戳(毫秒)"`  // 注册时客户端UTC时间戳(毫秒)
	RegisterClientTimezoneOffset  int       `json:"registerClientTimezoneOffset"  orm:"register_client_timezone_offset"   description:"注册时客户端时区偏移(分钟)"`    // 注册时客户端时区偏移(分钟)
	LastLoginIp                   string    `json:"lastLoginIp"                   orm:"last_login_ip"                     description:"最后登录IP地址"`          // 最后登录IP地址
	LastLoginClientTimestamp      time.Time `json:"lastLoginClientTimestamp"      orm:"last_login_client_timestamp"       description:"最后登录客户端UTC时间戳(毫秒)"` // 最后登录客户端UTC时间戳(毫秒)
	LastLoginClientTimezoneOffset int       `json:"lastLoginClientTimezoneOffset" orm:"last_login_client_timezone_offset" description:"最后登录客户端时区偏移(分钟)"`   // 最后登录客户端时区偏移(分钟)
	PreferredTimezone             string    `json:"preferredTimezone"             orm:"preferred_timezone"                description:"用户设置的偏好时区"`         // 用户设置的偏好时区
	Status                        int       `json:"status"                        orm:"status"                            description:"用户状态:80=启用,99=禁用"`  // 用户状态:80=启用,99=禁用
	CreatedAt                     time.Time `json:"createdAt"                     orm:"created_at"                        description:"创建时间"`              // 创建时间
	UpdatedAt                     time.Time `json:"updatedAt"                     orm:"updated_at"                        description:"更新时间"`              // 更新时间
	DeletedAt                     time.Time `json:"deletedAt"                     orm:"deleted_at"                        description:"删除时间"`              // 删除时间
}
