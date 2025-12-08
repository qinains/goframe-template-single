// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Oauth2Client is the golang structure for table oauth2_client.
type Oauth2Client struct {
	Id           uint64    `json:"id"           orm:"id"            description:"主键ID"`                 // 主键ID
	PartnerId    uint64    `json:"partnerId"    orm:"partner_id"    description:"合作商ID"`                // 合作商ID
	ClientId     string    `json:"clientId"     orm:"client_id"     description:"客户端ID"`                // 客户端ID
	ClientSecret string    `json:"clientSecret" orm:"client_secret" description:"客户端密钥"`                // 客户端密钥
	Name         string    `json:"name"         orm:"name"          description:"客户端名称"`                // 客户端名称
	Description  string    `json:"description"  orm:"description"   description:"客户端描述"`                // 客户端描述
	Status       int       `json:"status"       orm:"status"        description:"状态 80=启用 20=暂停 99=禁用"` // 状态 80=启用 20=暂停 99=禁用
	ExpiresIn    int       `json:"expiresIn"    orm:"expires_in"    description:"令牌过期时间（秒）"`            // 令牌过期时间（秒）
	CreatedAt    time.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`                 // 创建时间
	UpdatedAt    time.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`                 // 更新时间
	DeletedAt    time.Time `json:"deletedAt"    orm:"deleted_at"    description:"删除时间"`                 // 删除时间
}
