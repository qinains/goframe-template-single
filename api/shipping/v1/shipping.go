package v1

import (
	"goframe-template-single/internal/consts"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// CreateShippingReq 创建物流请求
	CreateShippingReq struct {
		g.Meta          `method:"post" path:"/shipping" summary:"创建物流" tags:"物流"`
		OrderNo         string  `json:"orderNo" dc:"订单号" v:"required"`
		ShippingCompany string  `json:"shippingCompany" dc:"物流公司" v:"required"`
		ShippingAddress string  `json:"shippingAddress" dc:"发货地址" v:"required"`
		ReceiverName    string  `json:"receiverName" dc:"收件人姓名" v:"required"`
		ReceiverPhone   string  `json:"receiverPhone" dc:"收件人电话" v:"required"`
		ReceiverAddress string  `json:"receiverAddress" dc:"收件人地址" v:"required"`
		EstimatedDays   int     `json:"estimatedDays" dc:"预计送达天数"`
		ShippingFee     float64 `json:"shippingFee" dc:"运费"`
	}

	// CreateShippingRes 创建物流响应
	CreateShippingRes struct {
		ShippingNo string                `json:"shippingNo" dc:"物流单号"`
		Status     consts.ShippingStatus `json:"status" dc:"物流状态"`
		Message    string                `json:"message" dc:"响应消息"`
	}

	// QueryShippingReq 查询物流请求
	QueryShippingReq struct {
		g.Meta     `method:"post" path:"/shipping/query" summary:"查询物流" tags:"物流"`
		ShippingNo string `json:"shippingNo" dc:"物流单号" v:"required"`
	}

	// QueryShippingRes 查询物流响应
	QueryShippingRes struct {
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
	ShippingTrackItem struct {
		Time        *time.Time `json:"time" dc:"时间"`
		Status      string     `json:"status" dc:"状态"`
		Description string     `json:"description" dc:"描述"`
		Location    string     `json:"location" dc:"位置"`
	}

	// UpdateShippingStatusReq 更新物流状态请求
	UpdateShippingStatusReq struct {
		g.Meta     `method:"put" path:"/shipping/status" summary:"更新物流状态" tags:"物流"`
		ShippingNo string                `json:"shippingNo" dc:"物流单号" v:"required"`
		Status     consts.ShippingStatus `json:"status" dc:"物流状态" v:"required"`
		Location   string                `json:"location" dc:"位置"`
		Remark     string                `json:"remark" dc:"备注"`
	}

	// UpdateShippingStatusRes 更新物流状态响应
	UpdateShippingStatusRes struct {
		Message string `json:"message" dc:"响应消息"`
	}

	// AddShippingTrackReq 添加物流轨迹请求
	AddShippingTrackReq struct {
		g.Meta      `method:"post" path:"/shipping/track" summary:"添加物流轨迹" tags:"物流"`
		ShippingNo  string `json:"shippingNo" dc:"物流单号" v:"required"`
		Status      string `json:"status" dc:"状态" v:"required"`
		Description string `json:"description" dc:"轨迹描述" v:"required"`
		Location    string `json:"location" dc:"位置"`
	}

	// AddShippingTrackRes 添加物流轨迹响应
	AddShippingTrackRes struct {
		Message string `json:"message" dc:"响应消息"`
	}

	// GetShippingCompaniesReq 获取物流公司列表请求
	GetShippingCompaniesReq struct {
		g.Meta `method:"get" path:"/shipping/companies" summary:"获取物流公司列表" tags:"物流"`
	}

	// ShippingCompany 物流公司
	ShippingCompany struct {
		Code        string `json:"code" dc:"公司代码"`
		Name        string `json:"name" dc:"公司名称"`
		Website     string `json:"website" dc:"官网地址"`
		Phone       string `json:"phone" dc:"联系电话"`
		Description string `json:"description" dc:"公司描述"`
	}

	// GetShippingCompaniesRes 获取物流公司列表响应
	GetShippingCompaniesRes struct {
		Companies []ShippingCompany `json:"companies" dc:"物流公司列表"`
	}

	// CalculateShippingFeeReq 计算运费请求
	CalculateShippingFeeReq struct {
		g.Meta      `method:"post" path:"/shipping/fee/calculate" summary:"计算运费" tags:"物流"`
		FromAddress string  `json:"fromAddress" dc:"发货地址" v:"required"`
		ToAddress   string  `json:"toAddress" dc:"收货地址" v:"required"`
		Weight      float64 `json:"weight" dc:"重量(kg)"`
		Volume      float64 `json:"volume" dc:"体积(cm³)"`
		IsSpecial   bool    `json:"isSpecial" dc:"是否特殊地区"`
	}

	// CalculateShippingFeeRes 计算运费响应
	CalculateShippingFeeRes struct {
		BaseFee       float64 `json:"baseFee" dc:"基础运费"`
		DistanceFee   float64 `json:"distanceFee" dc:"距离费用"`
		WeightFee     float64 `json:"weightFee" dc:"重量费用"`
		SpecialFee    float64 `json:"specialFee" dc:"特殊费用"`
		TotalFee      float64 `json:"totalFee" dc:"总费用"`
		EstimatedDays int     `json:"estimatedDays" dc:"预计送达天数"`
	}

	// ListShippingReq 物流列表查询请求
	ListShippingReq struct {
		g.Meta          `method:"get" path:"/shipping/list" summary:"物流列表" tags:"物流"`
		Page            int                   `json:"page" dc:"页码" v:"min:1"`
		Size            int                   `json:"size" dc:"每页数量" v:"min:1|max:100"`
		OrderNo         string                `json:"orderNo" dc:"订单号"`
		Status          consts.ShippingStatus `json:"status" dc:"物流状态"`
		ShippingCompany string                `json:"shippingCompany" dc:"物流公司"`
	}

	// ShippingListItem 物流列表项
	ShippingListItem struct {
		ShippingNo      string                `json:"shippingNo" dc:"物流单号"`
		OrderNo         string                `json:"orderNo" dc:"订单号"`
		ShippingCompany string                `json:"shippingCompany" dc:"物流公司"`
		ReceiverName    string                `json:"receiverName" dc:"收件人姓名"`
		Status          consts.ShippingStatus `json:"status" dc:"物流状态"`
		ShippingFee     float64               `json:"shippingFee" dc:"运费"`
		CreatedAt       time.Time             `json:"createdAt" dc:"创建时间"`
	}

	// ListShippingRes 物流列表响应
	ListShippingRes struct {
		List  []ShippingListItem `json:"list" dc:"物流列表"`
		Total int                `json:"total" dc:"总数"`
		Page  int                `json:"page" dc:"当前页码"`
		Size  int                `json:"size" dc:"每页数量"`
	}
)
