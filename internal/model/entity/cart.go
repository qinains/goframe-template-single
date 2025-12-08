// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Cart is the golang structure for table cart.
type Cart struct {
	Id            uint64    `json:"id"            orm:"id"             description:"购物车ID"`   // 购物车ID
	UserId        uint64    `json:"userId"        orm:"user_id"        description:"用户ID"`    // 用户ID
	SessionId     string    `json:"sessionId"     orm:"session_id"     description:"游客会话ID"`  // 游客会话ID
	TotalAmount   float64   `json:"totalAmount"   orm:"total_amount"   description:"购物车总金额"`  // 购物车总金额
	TotalQuantity int       `json:"totalQuantity" orm:"total_quantity" description:"购物车商品总数"` // 购物车商品总数
	Currency      string    `json:"currency"      orm:"currency"       description:"货币单位"`    // 货币单位
	ExpiresAt     time.Time `json:"expiresAt"     orm:"expires_at"     description:"过期时间"`    // 过期时间
	CreatedAt     time.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`    // 创建时间
	UpdatedAt     time.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`    // 更新时间
	DeletedAt     time.Time `json:"deletedAt"     orm:"deleted_at"     description:"删除时间"`    // 删除时间
}
