// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// BargainRecord is the golang structure of table bargain_record for DAO operations like Where/Data.
type BargainRecord struct {
	g.Meta        `orm:"table:bargain_record, do:true"`
	Id            any // 砍价记录ID
	BargainId     any // 砍价活动ID
	UserId        any // 用户ID
	OriginalPrice any // 原价
	BargainPrice  any // 砍价后价格
	BargainAmount any // 砍价金额
	IpAddress     any // IP地址
	UserAgent     any // 用户代理
	CreatedAt     any // 创建时间
	DeletedAt     any // 删除时间
}
