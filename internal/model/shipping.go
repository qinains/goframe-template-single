package model

import (
	"goframe-template-single/internal/consts"
	"time"
)

// ShippingCreateInput 创建物流请求
type ShippingCreateInput struct {
	OrderNo         string  `json:"orderNo" dc:"订单号" v:"required"`
	ShippingCompany string  `json:"shippingCompany" dc:"物流公司" v:"required"`
	ShippingAddress string  `json:"shippingAddress" dc:"发货地址" v:"required"`
	ReceiverName    string  `json:"receiverName" dc:"收件人姓名" v:"required"`
	ReceiverPhone   string  `json:"receiverPhone" dc:"收件人电话" v:"required"`
	ReceiverAddress string  `json:"receiverAddress" dc:"收件人地址" v:"required"`
	EstimatedDays   int     `json:"estimatedDays" dc:"预计送达天数"`
	ShippingFee     float64 `json:"shippingFee" dc:"运费"`
}

// ShippingCreateOutput 创建物流响应
type ShippingCreateOutput struct {
	ShippingNo string                `json:"shippingNo" dc:"物流单号"`
	Status     consts.ShippingStatus `json:"status" dc:"物流状态"`
	Message    string                `json:"message" dc:"响应消息"`
}

// ShippingQueryInput 查询物流请求
type ShippingQueryInput struct {
	ShippingNo string `json:"shippingNo" dc:"物流单号" v:"required"`
}

// ShippingQueryOutput 查询物流响应
type ShippingQueryOutput struct {
	ShippingNo      string                `json:"shippingNo" dc:"物流单号"`
	OrderNo         string                `json:"orderNo" dc:"订单号"`
	ShippingCompany string                `json:"shippingCompany" dc:"物流公司"`
	ReceiverName    string                `json:"receiverName" dc:"收件人姓名"`
	ReceiverPhone   string                `json:"receiverPhone" dc:"收件人电话"`
	ReceiverAddress string                `json:"receiverAddress" dc:"收件人地址"`
	Status          consts.ShippingStatus `json:"status" dc:"物流状态"`
	EstimatedDays   int                   `json:"estimatedDays" dc:"预计送达天数"`
	ShippingFee     float64               `json:"shippingFee" dc:"运费"`
	ShippedAt       *time.Time            `json:"shippedAt" dc:"发货时间"`
	DeliveredAt     *time.Time            `json:"deliveredAt" dc:"送达时间"`
	Tracks          []ShippingTrackItem   `json:"tracks" dc:"物流轨迹"`
}

// ShippingTrackItem 物流轨迹项
type ShippingTrackItem struct {
	Time        *time.Time `json:"time" dc:"时间"`
	Status      string     `json:"status" dc:"状态"`
	Description string     `json:"description" dc:"描述"`
	Location    string     `json:"location" dc:"位置"`
}

// ShippingStatusUpdateInput 更新物流状态请求
type ShippingStatusUpdateInput struct {
	ShippingNo string                `json:"shippingNo" dc:"物流单号" v:"required"`
	Status     consts.ShippingStatus `json:"status" dc:"物流状态" v:"required"`
	Location   string                `json:"location" dc:"位置"`
	Remark     string                `json:"remark" dc:"备注"`
}

// ShippingTrackAddInput 添加物流轨迹请求
type ShippingTrackAddInput struct {
	ShippingNo  string `json:"shippingNo" dc:"物流单号" v:"required"`
	Status      string `json:"status" dc:"状态" v:"required"`
	Description string `json:"description" dc:"轨迹描述" v:"required"`
	Location    string `json:"location" dc:"位置"`
}

// ShippingCompany 物流公司
type ShippingCompany struct {
	Code        string `json:"code" dc:"公司代码"`
	Name        string `json:"name" dc:"公司名称"`
	Website     string `json:"website" dc:"官网地址"`
	Phone       string `json:"phone" dc:"联系电话"`
	Description string `json:"description" dc:"公司描述"`
}

// ShippingCompaniesOutput 获取物流公司列表响应
type ShippingCompaniesOutput struct {
	Companies []ShippingCompany `json:"companies" dc:"物流公司列表"`
}

// ShippingFeeCalculateInput 计算运费请求
type ShippingFeeCalculateInput struct {
	FromAddress string  `json:"fromAddress" dc:"发货地址" v:"required"`
	ToAddress   string  `json:"toAddress" dc:"收货地址" v:"required"`
	Weight      float64 `json:"weight" dc:"重量(kg)"`
	Volume      float64 `json:"volume" dc:"体积(cm³)"`
	IsSpecial   bool    `json:"isSpecial" dc:"是否特殊地区"`
}

// ShippingFeeCalculateOutput 计算运费响应
type ShippingFeeCalculateOutput struct {
	BaseFee       float64 `json:"baseFee" dc:"基础运费"`
	DistanceFee   float64 `json:"distanceFee" dc:"距离费用"`
	WeightFee     float64 `json:"weightFee" dc:"重量费用"`
	SpecialFee    float64 `json:"specialFee" dc:"特殊费用"`
	TotalFee      float64 `json:"totalFee" dc:"总费用"`
	EstimatedDays int     `json:"estimatedDays" dc:"预计送达天数"`
}

// ShippingListInput 物流列表查询请求
type ShippingListInput struct {
	Page            int                   `json:"page" dc:"页码" v:"min:1"`
	Size            int                   `json:"size" dc:"每页数量" v:"min:1|max:100"`
	OrderNo         string                `json:"orderNo" dc:"订单号"`
	Status          consts.ShippingStatus `json:"status" dc:"物流状态"`
	ShippingCompany string                `json:"shippingCompany" dc:"物流公司"`
}

// ShippingListItem 物流列表项
type ShippingListItem struct {
	ShippingNo      string                `json:"shippingNo" dc:"物流单号"`
	OrderNo         string                `json:"orderNo" dc:"订单号"`
	ShippingCompany string                `json:"shippingCompany" dc:"物流公司"`
	ReceiverName    string                `json:"receiverName" dc:"收件人姓名"`
	Status          consts.ShippingStatus `json:"status" dc:"物流状态"`
	ShippingFee     float64               `json:"shippingFee" dc:"运费"`
	CreatedAt       time.Time             `json:"createdAt" dc:"创建时间"`
}

// ShippingListOutput 物流列表响应
type ShippingListOutput struct {
	List  []ShippingListItem `json:"list" dc:"物流列表"`
	Total int                `json:"total" dc:"总数"`
	Page  int                `json:"page" dc:"当前页码"`
	Size  int                `json:"size" dc:"每页数量"`
}

// ShippingRoute 物流路由信息
type ShippingRoute struct {
	RouteID       string              `json:"routeId" dc:"路由ID"`
	TotalDistance float64             `json:"totalDistance" dc:"总距离(km)"`
	EstimatedTime int                 `json:"estimatedTime" dc:"预计时间(小时)"`
	RouteSteps    []ShippingRouteStep `json:"routeSteps" dc:"路由步骤"`
	CostBreakdown map[string]float64  `json:"costBreakdown" dc:"费用明细"`
}

// ShippingRouteStep 物流路由步骤
type ShippingRouteStep struct {
	StepOrder     int     `json:"stepOrder" dc:"步骤顺序"`
	FromLocation  string  `json:"fromLocation" dc:"起始位置"`
	ToLocation    string  `json:"toLocation" dc:"目标位置"`
	Distance      float64 `json:"distance" dc:"距离(km)"`
	TransportType string  `json:"transportType" dc:"运输方式"`
	EstimatedTime int     `json:"estimatedTime" dc:"预计时间(小时)"`
}

// ShippingException 物流异常信息
type ShippingException struct {
	Type        string                 `json:"type" dc:"异常类型"`
	Description string                 `json:"description" dc:"异常描述"`
	Location    string                 `json:"location" dc:"异常位置"`
	Time        *time.Time             `json:"time" dc:"异常时间"`
	Severity    string                 `json:"severity" dc:"严重程度"`
	Details     map[string]interface{} `json:"details" dc:"异常详情"`
}

// PackageDetail 包裹详细信息
type PackageDetail struct {
	Weight    float64 `json:"weight" dc:"重量(kg)"`
	Length    float64 `json:"length" dc:"长度(cm)"`
	Width     float64 `json:"width" dc:"宽度(cm)"`
	Height    float64 `json:"height" dc:"高度(cm)"`
	Volume    float64 `json:"volume" dc:"体积(cm³)"`
	Value     float64 `json:"value" dc:"申报价值"`
	IsFragile bool    `json:"isFragile" dc:"是否易碎"`
	IsLiquid  bool    `json:"isLiquid" dc:"是否液体"`
	Category  string  `json:"category" dc:"商品类别"`
}

// DeliveryTimeEstimate 配送时间估算
type DeliveryTimeEstimate struct {
	ShippingNo        string     `json:"shippingNo" dc:"物流单号"`
	EstimatedDelivery *time.Time `json:"estimatedDelivery" dc:"预计送达时间"`
	EstimatedHours    int        `json:"estimatedHours" dc:"预计送达小时数"`
	Confidence        float64    `json:"confidence" dc:"时间置信度(0-1)"`
	Factors           []string   `json:"factors" dc:"影响因素"`
}
