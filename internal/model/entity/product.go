// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Product is the golang structure for table product.
type Product struct {
	Id                   uint64    `json:"id"                   orm:"id"                    description:"产品ID"`                                                          // 产品ID
	CategoryId           uint64    `json:"categoryId"           orm:"category_id"           description:"分类ID"`                                                          // 分类ID
	Name                 string    `json:"name"                 orm:"name"                  description:"产品名称"`                                                          // 产品名称
	Code                 string    `json:"code"                 orm:"code"                  description:"产品编码"`                                                          // 产品编码
	Description          string    `json:"description"          orm:"description"           description:"产品描述"`                                                          // 产品描述
	ShortDescription     string    `json:"shortDescription"     orm:"short_description"     description:"产品简述"`                                                          // 产品简述
	Images               string    `json:"images"               orm:"images"                description:"产品图片列表(JSON数组)"`                                                // 产品图片列表(JSON数组)
	VideoUrl             string    `json:"videoUrl"             orm:"video_url"             description:"产品视频URL"`                                                       // 产品视频URL
	BusinessType         string    `json:"businessType"         orm:"business_type"         description:"业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具"` // 业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具
	ProductType          string    `json:"productType"          orm:"product_type"          description:"产品类型:standard=标准产品,custom=定制产品,bundle=套餐产品"`                    // 产品类型:standard=标准产品,custom=定制产品,bundle=套餐产品
	PriceType            string    `json:"priceType"            orm:"price_type"            description:"价格类型:fixed=固定价格,range=价格区间,custom=自定义价格"`                       // 价格类型:fixed=固定价格,range=价格区间,custom=自定义价格
	Price                float64   `json:"price"                orm:"price"                 description:"标准价格"`                                                          // 标准价格
	OriginalPrice        float64   `json:"originalPrice"        orm:"original_price"        description:"原价"`                                                            // 原价
	MinPrice             float64   `json:"minPrice"             orm:"min_price"             description:"最低价格(当price_type为range时)"`                                      // 最低价格(当price_type为range时)
	MaxPrice             float64   `json:"maxPrice"             orm:"max_price"             description:"最高价格(当price_type为range时)"`                                      // 最高价格(当price_type为range时)
	Currency             string    `json:"currency"             orm:"currency"              description:"货币单位"`                                                          // 货币单位
	StockType            string    `json:"stockType"            orm:"stock_type"            description:"库存类型:limited=有限库存,unlimited=无限库存"`                              // 库存类型:limited=有限库存,unlimited=无限库存
	StockQuantity        int       `json:"stockQuantity"        orm:"stock_quantity"        description:"库存数量"`                                                          // 库存数量
	StockAlertThreshold  int       `json:"stockAlertThreshold"  orm:"stock_alert_threshold" description:"库存预警阈值"`                                                        // 库存预警阈值
	SoldCount            int       `json:"soldCount"            orm:"sold_count"            description:"已售数量"`                                                          // 已售数量
	SubscriptionPeriod   string    `json:"subscriptionPeriod"   orm:"subscription_period"   description:"订阅周期:day,week,month,quarter,year"`                              // 订阅周期:day,week,month,quarter,year
	SubscriptionDuration int       `json:"subscriptionDuration" orm:"subscription_duration" description:"订阅周期数量"`                                                        // 订阅周期数量
	TrialPeriodDays      int       `json:"trialPeriodDays"      orm:"trial_period_days"     description:"试用天数"`                                                          // 试用天数
	AutoRenew            int       `json:"autoRenew"            orm:"auto_renew"            description:"是否自动续订"`                                                        // 是否自动续订
	VirtualType          string    `json:"virtualType"          orm:"virtual_type"          description:"虚拟商品类型:software=软件,course=课程,ebook=电子书,music=音乐,video=视频"`      // 虚拟商品类型:software=软件,course=课程,ebook=电子书,music=音乐,video=视频
	DownloadUrl          string    `json:"downloadUrl"          orm:"download_url"          description:"下载链接"`                                                          // 下载链接
	AccessUrl            string    `json:"accessUrl"            orm:"access_url"            description:"访问链接"`                                                          // 访问链接
	GameItemType         string    `json:"gameItemType"         orm:"game_item_type"        description:"游戏道具类型:weapon=武器,skin=皮肤,currency=游戏币,prop=道具"`                 // 游戏道具类型:weapon=武器,skin=皮肤,currency=游戏币,prop=道具
	GameItemRarity       string    `json:"gameItemRarity"       orm:"game_item_rarity"      description:"稀有度:common=普通,rare=稀有,epic=史诗,legendary=传说"`                    // 稀有度:common=普通,rare=稀有,epic=史诗,legendary=传说
	GameEffect           string    `json:"gameEffect"           orm:"game_effect"           description:"游戏效果(JSON格式)"`                                                  // 游戏效果(JSON格式)
	Weight               float64   `json:"weight"               orm:"weight"                description:"重量(kg)"`                                                        // 重量(kg)
	Dimensions           string    `json:"dimensions"           orm:"dimensions"            description:"尺寸:{\"length\":10,\"width\":10,\"height\":10}"`                 // 尺寸:{"length":10,"width":10,"height":10}
	Tags                 string    `json:"tags"                 orm:"tags"                  description:"标签(JSON数组)"`                                                    // 标签(JSON数组)
	Attributes           string    `json:"attributes"           orm:"attributes"            description:"自定义属性(JSON)"`                                                   // 自定义属性(JSON)
	IsFeatured           int       `json:"isFeatured"           orm:"is_featured"           description:"是否推荐"`                                                          // 是否推荐
	IsDigital            int       `json:"isDigital"            orm:"is_digital"            description:"是否数字商品"`                                                        // 是否数字商品
	RequiresShipping     int       `json:"requiresShipping"     orm:"requires_shipping"     description:"是否需要物流"`                                                        // 是否需要物流
	TaxInclusive         int       `json:"taxInclusive"         orm:"tax_inclusive"         description:"价格是否含税"`                                                        // 价格是否含税
	Status               int       `json:"status"               orm:"status"                description:"状态:10=上架,20=下架,30=草稿,99=删除"`                                    // 状态:10=上架,20=下架,30=草稿,99=删除
	CreatedAt            time.Time `json:"createdAt"            orm:"created_at"            description:"创建时间"`                                                          // 创建时间
	UpdatedAt            time.Time `json:"updatedAt"            orm:"updated_at"            description:"更新时间"`                                                          // 更新时间
	DeletedAt            time.Time `json:"deletedAt"            orm:"deleted_at"            description:"删除时间"`                                                          // 删除时间
}
