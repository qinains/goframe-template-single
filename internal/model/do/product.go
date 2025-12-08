// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Product is the golang structure of table product for DAO operations like Where/Data.
type Product struct {
	g.Meta               `orm:"table:product, do:true"`
	Id                   any // 产品ID
	CategoryId           any // 分类ID
	Name                 any // 产品名称
	Code                 any // 产品编码
	Description          any // 产品描述
	ShortDescription     any // 产品简述
	Images               any // 产品图片列表(JSON数组)
	VideoUrl             any // 产品视频URL
	BusinessType         any // 业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具
	ProductType          any // 产品类型:standard=标准产品,custom=定制产品,bundle=套餐产品
	PriceType            any // 价格类型:fixed=固定价格,range=价格区间,custom=自定义价格
	Price                any // 标准价格
	OriginalPrice        any // 原价
	MinPrice             any // 最低价格(当price_type为range时)
	MaxPrice             any // 最高价格(当price_type为range时)
	Currency             any // 货币单位
	StockType            any // 库存类型:limited=有限库存,unlimited=无限库存
	StockQuantity        any // 库存数量
	StockAlertThreshold  any // 库存预警阈值
	SoldCount            any // 已售数量
	SubscriptionPeriod   any // 订阅周期:day,week,month,quarter,year
	SubscriptionDuration any // 订阅周期数量
	TrialPeriodDays      any // 试用天数
	AutoRenew            any // 是否自动续订
	VirtualType          any // 虚拟商品类型:software=软件,course=课程,ebook=电子书,music=音乐,video=视频
	DownloadUrl          any // 下载链接
	AccessUrl            any // 访问链接
	GameItemType         any // 游戏道具类型:weapon=武器,skin=皮肤,currency=游戏币,prop=道具
	GameItemRarity       any // 稀有度:common=普通,rare=稀有,epic=史诗,legendary=传说
	GameEffect           any // 游戏效果(JSON格式)
	Weight               any // 重量(kg)
	Dimensions           any // 尺寸:{"length":10,"width":10,"height":10}
	Tags                 any // 标签(JSON数组)
	Attributes           any // 自定义属性(JSON)
	IsFeatured           any // 是否推荐
	IsDigital            any // 是否数字商品
	RequiresShipping     any // 是否需要物流
	TaxInclusive         any // 价格是否含税
	Status               any // 状态:10=上架,20=下架,30=草稿,99=删除
	CreatedAt            any // 创建时间
	UpdatedAt            any // 更新时间
	DeletedAt            any // 删除时间
}
