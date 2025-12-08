// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Oauth2Client is the golang structure of table oauth2_client for DAO operations like Where/Data.
type Oauth2Client struct {
	g.Meta       `orm:"table:oauth2_client, do:true"`
	Id           any // 主键ID
	PartnerId    any // 合作商ID
	ClientId     any // 客户端ID
	ClientSecret any // 客户端密钥
	Name         any // 客户端名称
	Description  any // 客户端描述
	Status       any // 状态 80=启用 20=暂停 99=禁用
	ExpiresIn    any // 令牌过期时间（秒）
	CreatedAt    any // 创建时间
	UpdatedAt    any // 更新时间
	DeletedAt    any // 删除时间
}
