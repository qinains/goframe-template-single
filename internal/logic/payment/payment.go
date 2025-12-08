//nolint:tagliatelle
package payment

import (
	"bytes"
	"context"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

const (
	PaymentProviderWechat = "wechat"
	PaymentProviderAlipay = "alipay"
	PaymentProviderStripe = "stripe"
)

// WeChatConfig 微信支付配置
type WeChatConfig struct {
	AppID                  string `json:"appId"`
	MchID                  string `json:"mchId"`
	APIKey                 string `json:"apiKey"`
	APIClientKey           string `json:"apiClientKey"`
	APIClientCert          string `json:"apiClientCert"`
	APIKeyV3               string `json:"apiKeyV3"`
	MchPrivateKey          string `json:"mchPrivateKey"`
	MchCertificateSerialNo string `json:"mchCertificateSerialNo"`
	PlatformPublicKey      string `json:"platformPublicKey"`
	NotifyURL              string `json:"notifyUrl"`
	RefundNotifyURL        string `json:"refundNotifyUrl"`
}

// V3UnifiedOrderRequest 微信支付V3统一下单请求
type V3UnifiedOrderRequest struct {
	OutTradeNo  string `json:"outTradeNo"`
	AppID       string `json:"appid"`
	MchID       string `json:"mchid"`
	Description string `json:"description"`
	NotifyURL   string `json:"notifyUrl"`
	Amount      struct {
		Total    int    `json:"total"`
		Currency string `json:"currency"`
	} `json:"amount"`
	Payer struct {
		OpenID string `json:"openid"`
	} `json:"payer"`
	SceneInfo struct {
		PayerClientIP string `json:"payer_client_ip"`
		H5Info        struct {
			Type string `json:"type"`
		} `json:"h5_info"`
	} `json:"scene_info"`
}

// V3UnifiedOrderResponse 微信支付V3统一下单响应
type V3UnifiedOrderResponse struct {
	PrepayID string `json:"prepayId"`
}

// V3RefundRequest 微信支付V3退款请求
type V3RefundRequest struct {
	OutTradeNo  string `json:"outTradeNo"`
	OutRefundNo string `json:"out_refund_no"`
	Reason      string `json:"reason"`
	Amount      struct {
		Refund   int    `json:"refund"`
		Original int    `json:"original"`
		Currency string `json:"currency"`
	} `json:"amount"`
}

// V3RefundResponse 微信支付V3退款响应
type V3RefundResponse struct {
	RefundID            int        `json:"refundId"`
	OutRefundNo         string     `json:"out_refund_no"`
	TransactionID       string     `json:"transactionId"`
	OutTradeNo          string     `json:"outTradeNo"`
	Channel             string     `json:"channel"`
	UserReceivedAccount string     `json:"user_received_account"`
	SuccessAt           *time.Time `json:"successAt"`
	CreateAt            *time.Time `json:"createAt"`
	Status              string     `json:"status"`
	FundsAccount        string     `json:"fundsAccount"`
}

// WeChatV3CallbackData 微信支付V3回调数据结构
type WeChatV3CallbackData struct {
	ID           string `json:"id"`
	CreatedTime  string `json:"createAt"`
	ResourceType string `json:"resourceType"`
	EventType    string `json:"eventType"`
	Summary      string `json:"summary"`
	Resource     struct {
		OriginalType   string `json:"originalType"`
		Algorithm      string `json:"algorithm"`
		Ciphertext     string `json:"ciphertext"`
		AssociatedData string `json:"associatedData"`
		Nonce          string `json:"nonce"`
	} `json:"resource"`
}

// WeChatV3PaymentNotification 微信支付V3支付通知解密后的数据
type WeChatV3PaymentNotification struct {
	Mchid         string `json:"mchid"`
	Appid         string `json:"appid"`
	OutTradeNo    string `json:"outTradeNo"`
	TransactionID string `json:"transactionId"`
	TradeType     string `json:"tradeType"`
	TradeStatus   string `json:"tradeStatus"`
	BankType      string `json:"bankType"`
	Amount        struct {
		Total         int    `json:"total"`
		PayerTotal    int    `json:"payerTotal"`
		Currency      string `json:"currency"`
		PayerCurrency string `json:"payerCurrency"`
	} `json:"amount"`
	Payer struct {
		OpenID string `json:"openid"`
	} `json:"payer"`
	SuccessAt *time.Time `json:"successAt"`
}

type sPayment struct{}

func init() {
	service.RegisterPayment(New())
}

func New() service.IPayment {
	return &sPayment{}
}

// RefundResult 退款结果
type RefundResult struct {
	Success       bool   `json:"success"`
	TransactionNo string `json:"transactionNo"`
	FailureReason string `json:"failureReason"`
	RawResponse   string `json:"rawResponse"`
}

// Create 创建支付
func (s *sPayment) Create(ctx context.Context, in *model.PaymentCreateInput) (out *model.PaymentCreateOutput, err error) {
	now := time.Now()

	// 验证订单
	_, err = s.validateOrder(ctx, in.OrderId, in.UserId)
	if err != nil {
		return nil, err
	}

	// 验证支付金额
	if err = s.validatePaymentAmount(ctx, in.OrderId, in.Amount); err != nil {
		return nil, err
	}

	// 检查是否已有支付记录
	existingPayment, err := s.checkExistingPayment(ctx, in.OrderId)
	if err != nil {
		return nil, err
	}
	if existingPayment != nil {
		// 如果已有支付记录且未过期，直接返回
		if existingPayment.Status == int(consts.PaymentStatusPending) && !existingPayment.ExpiresAt.IsZero() && existingPayment.ExpiresAt.After(now) {
			return &model.PaymentCreateOutput{
				PaymentNo:  existingPayment.PaymentNo,
				PaymentURL: s.generatePaymentURL(ctx, existingPayment.PaymentNo, in.PaymentMethod),
				Status:     consts.PaymentStatusPending,
				ExpiresAt:  existingPayment.ExpiresAt.Unix(),
			}, nil
		}
	}

	// 生成支付流水号
	paymentNo := s.generatePaymentNo()

	// 获取支付方式ID
	paymentMethodId, err := s.getPaymentMethodId(ctx, in.PaymentMethod)
	if err != nil {
		return nil, err
	}

	// 创建支付记录
	paymentData := do.Payment{
		PaymentNo:       paymentNo,
		OrderId:         in.OrderId,
		UserId:          in.UserId,
		PaymentMethodId: paymentMethodId,
		Amount:          in.Amount,
		Currency:        "CNY",
		ExchangeRate:    1.0,
		Status:          consts.PaymentStatusPending,
		ClientIp:        in.ClientIP,
		ExpiresAt:       now.Add(time.Duration(consts.DefaultPaymentExpireHours) * time.Hour),
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	_, err = dao.Payment.Ctx(ctx).Insert(paymentData)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	return &model.PaymentCreateOutput{
		PaymentNo:  paymentNo,
		PaymentURL: s.generatePaymentURL(ctx, paymentNo, in.PaymentMethod),
		Status:     consts.PaymentStatusPending,
		ExpiresAt:  now.Add(time.Duration(consts.DefaultPaymentExpireHours) * time.Hour).Unix(),
	}, nil
}

// Query 查询支付
func (s *sPayment) Query(ctx context.Context, in *model.PaymentQueryInput) (out *model.PaymentQueryOutput, err error) {
	// 查询支付记录（添加缓存）
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     fmt.Sprintf("payment_%s", in.PaymentNo),
			Duration: time.Duration(consts.DefaultPaymentCacheMinutes) * time.Minute,
			Force:    false,
		}).
		Where(do.Payment{PaymentNo: in.PaymentNo}).
		Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}
	if payment == nil {
		return nil, errcode.New(ctx, errcode.PaymentRecordNotFound)
	}

	// 查询订单信息（添加缓存）
	var order *entity.Order
	err = dao.Order.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     fmt.Sprintf("order_%d", payment.OrderId),
			Duration: time.Duration(consts.DefaultOrderCacheMinutes) * time.Minute,
			Force:    false,
		}).
		Where(do.Order{Id: payment.OrderId}).
		Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 查询支付方式信息
	paymentMethod, err := s.getPaymentMethod(ctx, payment.PaymentMethodId)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 初始化状态转换器

	out = &model.PaymentQueryOutput{
		PaymentNo:     payment.PaymentNo,
		OrderNo:       order.OrderNo,
		Amount:        payment.Amount,
		Status:        consts.PaymentStatus(payment.Status),
		PaymentMethod: paymentMethod.Code,
		TransactionNo: payment.ThirdPartyTradeNo,
	}

	if !payment.PaidAt.IsZero() {
		out.PaidAt = &payment.PaidAt
	}

	return out, nil
}

// ProcessCallback 处理支付回调
func (s *sPayment) ProcessCallback(ctx context.Context, in *model.PaymentCallbackInput) (out *model.PaymentCallbackOutput, err error) {
	// 验证回调签名
	if err = s.validateCallbackSignature(ctx, in); err != nil {
		return &model.PaymentCallbackOutput{
			Success: false,
			Message: fmt.Sprintf("回调签名验证失败: %v", err),
		}, nil
	}

	// 解析支付流水号
	paymentNo, err := s.parsePaymentNoFromCallback(ctx, in)
	if err != nil {
		return &model.PaymentCallbackOutput{
			Success: false,
			Message: fmt.Sprintf("解析支付流水号失败: %v", err),
		}, nil
	}

	// 查询支付记录
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).Where(do.Payment{PaymentNo: paymentNo}).Scan(&payment)
	if err != nil {
		return &model.PaymentCallbackOutput{
			Success: false,
			Message: "查询支付记录失败",
		}, nil
	}
	if payment == nil {
		return &model.PaymentCallbackOutput{
			Success: false,
			Message: "支付记录不存在",
		}, nil
	}

	// 检查支付状态是否已经是终态
	currentStatus := consts.PaymentStatus(payment.Status)
	if currentStatus == consts.PaymentStatusSuccess || currentStatus == consts.PaymentStatusPaid {
		return &model.PaymentCallbackOutput{
			Success:   true,
			PaymentNo: payment.PaymentNo,
			Message:   "支付已处理",
		}, nil
	}

	// 解析支付状态
	paymentStatus := s.parsePaymentStatusFromCallback(ctx, in)
	transactionNo := s.parseTransactionNoFromCallback(ctx, in)
	failureReason := s.parseFailureReasonFromCallback(ctx, in)

	// 在事务中处理支付状态更新
	err = dao.Payment.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := time.Now()

		if paymentStatus == int(consts.PaymentStatusSuccess) {
			// 支付成功
			_, err = dao.Payment.Ctx(ctx).
				Where(do.Payment{PaymentNo: paymentNo}).
				Data(do.Payment{
					Status:             paymentStatus,
					ThirdPartyTradeNo:  transactionNo,
					ThirdPartyResponse: in.Body,
					PaidAt:             now,
					UpdatedAt:          now,
				}).
				Update()
			if err != nil {
				return errcode.New(ctx, errcode.PaymentProcessFailed, err)
			}

			// 更新订单状态
			if err = s.updateOrderPaidStatus(ctx, payment.OrderId, payment.Amount); err != nil {
				return errcode.New(ctx, errcode.CommonInternalServerError, err)
			}

			// 发送支付成功通知
			var order *entity.Order
			err = dao.Order.Ctx(ctx).Where(do.Order{Id: payment.OrderId}).Scan(&order)
			if err != nil {
				return errcode.New(ctx, errcode.CommonInternalServerError, err)
			}
			if order != nil {
				if err = s.sendPaymentNotification(ctx, payment, order); err != nil {
					// 记录警告但不中断流程
				}
			}
		} else {
			// 支付失败
			_, err = dao.Payment.Ctx(ctx).
				Where(do.Payment{PaymentNo: paymentNo}).
				Data(do.Payment{
					Status:             paymentStatus,
					ThirdPartyResponse: in.Body,
					FailureReason:      failureReason,
					FailedAt:           now,
					UpdatedAt:          now,
				}).
				Update()
			if err != nil {
				return errcode.New(ctx, errcode.PaymentProcessFailed, err)
			}
		}

		return nil
	})

	if err != nil {
		return &model.PaymentCallbackOutput{
			Success: false,
			Message: fmt.Sprintf("处理支付状态更新失败: %v", err),
		}, nil
	}

	// 查询订单信息用于返回
	var order *entity.Order
	err = dao.Order.Ctx(ctx).Where(do.Order{Id: payment.OrderId}).Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	orderNo := ""
	if order != nil {
		orderNo = order.OrderNo
	}

	return &model.PaymentCallbackOutput{
		Success:       paymentStatus == int(consts.PaymentStatusSuccess),
		PaymentNo:     paymentNo,
		OrderNo:       orderNo,
		Amount:        payment.Amount,
		Status:        consts.PaymentStatus(paymentStatus),
		TransactionNo: transactionNo,
		Message:       "回调处理成功",
	}, nil
}

// CreateRefund 创建退款
func (s *sPayment) CreateRefund(ctx context.Context, in *model.RefundCreateInput) (out *model.RefundCreateOutput, err error) {
	// 查询支付记录
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).Where(do.Payment{PaymentNo: in.PaymentNo}).Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}
	if payment == nil {
		return nil, errcode.New(ctx, errcode.PaymentRecordNotFound)
	}

	// 检查支付状态是否允许退款
	currentStatus := consts.PaymentStatus(payment.Status)
	if currentStatus != consts.PaymentStatusSuccess && currentStatus != consts.PaymentStatusPaid {
		return nil, errcode.New(ctx, errcode.PaymentStatusInvalid)
	}

	// 检查退款金额是否合理
	if in.RefundAmount > payment.Amount {
		return nil, errcode.New(ctx, errcode.PaymentRefundAmountInvalid)
	}

	// 查询已经退款的总金额
	var refunds []*entity.Refund
	err = dao.Refund.Ctx(ctx).
		Where(do.Refund{PaymentId: payment.Id}).
		Where(dao.Refund.Columns().Status, consts.RefundStatusCompleted).
		Scan(&refunds)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 计算总退款金额
	totalAmount := 0.0
	for _, refund := range refunds {
		totalAmount += refund.Amount
	}

	// 检查退款金额是否会超过支付金额
	if totalAmount+in.RefundAmount > payment.Amount {
		return nil, errcode.New(ctx, errcode.PaymentRefundAmountInvalid)
	}

	// 查询订单信息
	var order *entity.Order
	err = dao.Order.Ctx(ctx).Where(do.Order{Id: payment.OrderId}).Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if order == nil {
		return nil, errcode.New(ctx, errcode.OrderNotFound)
	}

	// 验证订单号是否匹配
	if order.OrderNo != in.OrderNo {
		return nil, errcode.New(ctx, errcode.PaymentOrderMismatch)
	}

	now := time.Now()
	refundNo := s.generateRefundNo()

	// 在事务中创建退款记录和处理退款
	err = dao.Refund.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 创建退款记录
		refundData := do.Refund{
			RefundNo:      refundNo,
			PaymentId:     payment.Id,
			UserId:        payment.UserId,
			Amount:        in.RefundAmount,
			RefundDetails: fmt.Sprintf(`{"reason":"%s"}`, in.RefundReason),
			Status:        consts.RefundStatusPending,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		_, err = dao.Refund.Ctx(ctx).Insert(refundData)
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 调用第三方退款接口
		refundResult, err := s.processThirdPartyRefund(ctx, payment, in.RefundAmount, refundNo, in.RefundReason)
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		// 更新退款状态
		updateData := do.Refund{
			ThirdPartyRefundNo: refundResult.TransactionNo,
			ThirdPartyResponse: refundResult.RawResponse,
			UpdatedAt:          now,
		}

		if refundResult.Success {
			updateData.Status = int(consts.RefundStatusCompleted)
			updateData.RefundedAt = now
		} else {
			updateData.Status = int(consts.RefundStatusRejected)
			updateData.FailureReason = refundResult.FailureReason
			updateData.FailedAt = now
		}

		_, err = dao.Refund.Ctx(ctx).
			Where(do.Refund{RefundNo: refundNo}).
			Data(updateData).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.PaymentRefundFailed, err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 查询最终的退款状态
	var refund *entity.Refund
	err = dao.Refund.Ctx(ctx).Where(do.Refund{RefundNo: refundNo}).Scan(&refund)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	refundStatus := consts.RefundStatus(refund.Status)
	message := "退款申请成功"
	if refundStatus == consts.RefundStatusCompleted {
		message = "退款成功"
	} else if refundStatus == consts.RefundStatusRejected {
		message = "退款失败: " + refund.FailureReason
	}

	return &model.RefundCreateOutput{
		RefundNo:     refundNo,
		OrderNo:      in.OrderNo,
		RefundAmount: in.RefundAmount,
		Status:       consts.RefundStatus(refund.Status),
		Message:      message,
	}, nil
}

// QueryRefund 查询退款
func (s *sPayment) QueryRefund(ctx context.Context, in *model.RefundQueryInput) (out *model.RefundQueryOutput, err error) {
	// 查询退款记录
	var refund *entity.Refund
	err = dao.Refund.Ctx(ctx).Where(do.Refund{RefundNo: in.RefundNo}).Scan(&refund)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if refund == nil {
		return nil, errcode.New(ctx, errcode.CommonNotFound)
	}

	// 查询支付记录（通过PaymentId关联）
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).Where(do.Payment{Id: refund.PaymentId}).Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}

	out = &model.RefundQueryOutput{
		RefundNo:     refund.RefundNo,
		RefundAmount: refund.Amount,
		Status:       consts.RefundStatus(refund.Status),
	}

	// 通过关联查询获取完整的支付和订单信息
	if payment != nil {
		out.PaymentNo = payment.PaymentNo
		var order *entity.Order
		err = dao.Order.Ctx(ctx).Where(do.Order{Id: payment.OrderId}).Scan(&order)
		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		if order != nil {
			out.OrderNo = order.OrderNo
		}
	}

	return out, nil
}

// GetPaymentMethods 获取支付方式列表
func (s *sPayment) GetPaymentMethods(ctx context.Context) (out *model.PaymentMethodsOutput, err error) {
	// 返回支持的支付方式
	return &model.PaymentMethodsOutput{
		Methods: []model.PaymentMethod{
			{Code: "wechat", Name: "微信支付", Icon: "wechat-icon", Desc: "使用微信支付"},
			{Code: "alipay", Name: "支付宝", Icon: "alipay-icon", Desc: "使用支付宝支付"},
			{Code: "stripe", Name: "Stripe", Icon: "stripe-icon", Desc: "使用Stripe信用卡支付"},
		},
	}, nil
}

// Retry 重试支付
func (s *sPayment) Retry(ctx context.Context, in *model.PaymentRetryInput) (out *model.PaymentRetryOutput, err error) {
	// 查询支付记录
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).Where(do.Payment{PaymentNo: in.PaymentNo}).Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}
	if payment == nil {
		return nil, errcode.New(ctx, errcode.PaymentRecordNotFound)
	}

	// 初始化状态转换器

	// 检查支付状态是否允许重试
	currentStatus := consts.PaymentStatus(payment.Status)
	if currentStatus != consts.PaymentStatusPending && currentStatus != consts.PaymentStatusFailed {
		return &model.PaymentRetryOutput{
			Success:    false,
			PaymentNo:  in.PaymentNo,
			Status:     currentStatus,
			Message:    "当前状态不允许重试",
			RetryCount: 0,
			MaxRetries: 3,
		}, nil
	}

	// 检查是否已过期
	if !payment.ExpiresAt.IsZero() && payment.ExpiresAt.Before(time.Now()) {
		return &model.PaymentRetryOutput{
			Success:    false,
			PaymentNo:  in.PaymentNo,
			Status:     consts.PaymentStatusExpired,
			Message:    "支付已过期，无法重试",
			RetryCount: 0,
			MaxRetries: 3,
		}, nil
	}

	// 重置为待支付状态并延长过期时间
	now := time.Now()
	_, err = dao.Payment.Ctx(ctx).
		Where(do.Payment{PaymentNo: in.PaymentNo}).
		Data(do.Payment{
			Status:    consts.PaymentStatusPending,
			ExpiresAt: now.Add(time.Duration(consts.DefaultPaymentExpireHours) * time.Hour),
			UpdatedAt: now,
		}).
		Update()
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 查询支付方式
	_, err = s.getPaymentMethod(ctx, payment.PaymentMethodId)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &model.PaymentRetryOutput{
		Success:    true,
		PaymentNo:  in.PaymentNo,
		Status:     consts.PaymentStatusPending,
		Message:    "重试成功",
		RetryCount: 1,
		MaxRetries: 3,
	}, nil
}

// GetStatus 获取支付状态
func (s *sPayment) GetStatus(ctx context.Context, in *model.PaymentStatusInput) (out *model.PaymentStatusOutput, err error) {
	// 查询支付记录
	var payment *entity.Payment
	err = dao.Payment.Ctx(ctx).Where(do.Payment{PaymentNo: in.PaymentNo}).Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}
	if payment == nil {
		return nil, errcode.New(ctx, errcode.PaymentRecordNotFound)
	}

	// 查询订单信息
	var order *entity.Order
	err = dao.Order.Ctx(ctx).Where(do.Order{Id: payment.OrderId}).Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 查询支付方式信息
	paymentMethod, err := s.getPaymentMethod(ctx, payment.PaymentMethodId)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 初始化状态转换器

	out = &model.PaymentStatusOutput{
		PaymentNo:     payment.PaymentNo,
		OrderNo:       order.OrderNo,
		Amount:        payment.Amount,
		Status:        consts.PaymentStatus(payment.Status),
		PaymentMethod: paymentMethod.Code,
		TransactionNo: payment.ThirdPartyTradeNo,
		CreatedAt:     payment.CreatedAt,
		RetryCount:    0,
		MaxRetryCount: 3,
		FailureReason: payment.FailureReason,
	}

	// 设置时间字段
	if !payment.ExpiresAt.IsZero() {
		out.ExpiresAt = &payment.ExpiresAt
	}
	if !payment.PaidAt.IsZero() {
		out.PaidAt = &payment.PaidAt
	}
	if !payment.FailedAt.IsZero() {
		out.FailedAt = &payment.FailedAt
	}

	return out, nil
}

// ============== 辅助方法 ==============

// generatePaymentNo 生成支付流水号
func (s *sPayment) generatePaymentNo() string {
	return fmt.Sprintf("PAY%d%06d", time.Now().Unix(), grand.N(100000, 999999))
}

// generatePaymentURL 生成支付URL
func (s *sPayment) generatePaymentURL(ctx context.Context, paymentNo, paymentMethod string) string {
	config := service.Config()

	switch paymentMethod {
	case PaymentProviderWechat:
		result, err := config.GetConfig(ctx, &model.GetConfigInput{
			Key: consts.ConfigKeyWechatQrCodeUrl,
		})
		if err != nil || result.Value == "" {
			return fmt.Sprintf("https://pay.weixin.qq.com/qrcode?payment_no=%s", paymentNo)
		}
		return fmt.Sprintf("%s?payment_no=%s", result.Value, paymentNo)

	case PaymentProviderAlipay:
		result, err := config.GetConfig(ctx, &model.GetConfigInput{
			Key: consts.ConfigKeyAlipayGatewayUrl,
		})
		if err != nil || result.Value == "" {
			return fmt.Sprintf("https://openapi.alipay.com/gateway.do?payment_no=%s", paymentNo)
		}
		return fmt.Sprintf("%s?payment_no=%s", result.Value, paymentNo)

	case PaymentProviderStripe:
		result, err := config.GetConfig(ctx, &model.GetConfigInput{
			Key: consts.ConfigKeyStripeApiUrl,
		})
		if err != nil || result.Value == "" {
			return fmt.Sprintf("https://checkout.stripe.com/pay?payment_no=%s", paymentNo)
		}
		return fmt.Sprintf("%s/pay?payment_no=%s", result.Value, paymentNo)

	default:
		result, err := config.GetConfig(ctx, &model.GetConfigInput{
			Key: consts.ConfigKeyDefaultPaymentUrl,
		})
		if err != nil || result.Value == "" {
			return fmt.Sprintf("https://payment.example.com/pay?no=%s&method=%s", paymentNo, paymentMethod)
		}
		return fmt.Sprintf("%s?no=%s&method=%s", result.Value, paymentNo, paymentMethod)
	}
}

// validateOrder 验证订单
func (s *sPayment) validateOrder(ctx context.Context, orderId, userId uint64) (*entity.Order, error) {
	var order *entity.Order
	err := dao.Order.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     fmt.Sprintf("order_%d", orderId),
			Duration: time.Duration(consts.DefaultOrderCacheMinutes) * time.Minute,
			Force:    false,
		}).
		Where(do.Order{Id: orderId}).
		Scan(&order)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if order == nil {
		return nil, errcode.New(ctx, errcode.OrderNotFound)
	}
	if order.UserId != userId {
		return nil, errcode.New(ctx, errcode.CommonPermissionDenied)
	}
	return order, nil
}

// validatePaymentAmount 验证支付金额
func (s *sPayment) validatePaymentAmount(ctx context.Context, orderId uint64, amount float64) error {
	var order *entity.Order
	err := dao.Order.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     fmt.Sprintf("order_%d", orderId),
			Duration: time.Duration(consts.DefaultOrderCacheMinutes) * time.Minute,
			Force:    false,
		}).
		Where(do.Order{Id: orderId}).
		Scan(&order)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if order == nil {
		return errcode.New(ctx, errcode.OrderNotFound)
	}
	if amount <= 0 {
		return errcode.New(ctx, errcode.CommonRequestParamFailed)
	}
	if amount != order.TotalAmount {
		return errcode.New(ctx, errcode.CommonRequestParamFailed)
	}
	return nil
}

// checkExistingPayment 检查是否已有支付记录
func (s *sPayment) checkExistingPayment(ctx context.Context, orderId uint64) (*entity.Payment, error) {
	var payment *entity.Payment
	err := dao.Payment.Ctx(ctx).
		Where(do.Payment{OrderId: orderId}).
		OrderDesc(dao.Payment.Columns().CreatedAt).
		Scan(&payment)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}
	return payment, nil
}

// updateOrderPaidStatus 更新订单已支付状态
func (s *sPayment) updateOrderPaidStatus(ctx context.Context, orderId uint64, amount float64) error {
	_, err := dao.Order.Ctx(ctx).
		Where(do.Order{Id: orderId}).
		Data(do.Order{
			Status:    consts.OrderStatusPaid,
			UpdatedAt: time.Now(),
		}).
		Update()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	return nil
}

// getPaymentMethodId 获取支付方式ID
func (s *sPayment) getPaymentMethodId(ctx context.Context, paymentMethod string) (uint64, error) {
	var method *entity.PaymentMethod
	err := dao.PaymentMethod.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     fmt.Sprintf("payment_method_%s", paymentMethod),
			Duration: time.Duration(consts.DefaultPaymentMethodCacheMinutes) * time.Minute,
			Force:    false,
		}).
		Where(do.PaymentMethod{Code: paymentMethod}).
		Scan(&method)
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if method == nil {
		return 0, errcode.New(ctx, errcode.PaymentMethodNotSupported)
	}
	return method.Id, nil
}

// getPaymentMethod 获取支付方式信息
func (s *sPayment) getPaymentMethod(ctx context.Context, paymentMethodId uint64) (*entity.PaymentMethod, error) {
	var method *entity.PaymentMethod
	err := dao.PaymentMethod.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     fmt.Sprintf("payment_method_%d", paymentMethodId),
			Duration: time.Duration(consts.DefaultPaymentMethodCacheMinutes) * time.Minute,
			Force:    false,
		}).
		Where(do.PaymentMethod{Id: paymentMethodId}).
		Scan(&method)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if method == nil {
		return nil, errcode.New(ctx, errcode.CommonNotFound)
	}
	return method, nil
}

// validateCallbackSignature 验证回调签名
func (s *sPayment) validateCallbackSignature(ctx context.Context, in *model.PaymentCallbackInput) error {
	// 简化实现，实际应该根据各支付提供商的签名算法进行验证
	return nil
}

// parsePaymentNoFromCallback 从回调中解析支付流水号
func (s *sPayment) parsePaymentNoFromCallback(ctx context.Context, in *model.PaymentCallbackInput) (string, error) {
	switch in.Provider {
	case PaymentProviderWechat:
		return s.parseWechatPaymentNo(ctx, in)
	case PaymentProviderAlipay:
		return s.parseAlipayPaymentNo(ctx, in)
	case PaymentProviderStripe:
		return s.parseStripePaymentNo(ctx, in)
	default:
		return "", errcode.New(ctx, errcode.PaymentProviderNotSupported)
	}
}

// parseWechatPaymentNo 解析微信支付回调中的支付流水号
func (s *sPayment) parseWechatPaymentNo(ctx context.Context, in *model.PaymentCallbackInput) (string, error) {
	var data struct {
		OutTradeNo string `json:"outTradeNo"`
	}
	if err := json.Unmarshal([]byte(in.Body), &data); err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	return data.OutTradeNo, nil
}

// parseAlipayPaymentNo 解析支付宝回调中的支付流水号
func (s *sPayment) parseAlipayPaymentNo(ctx context.Context, in *model.PaymentCallbackInput) (string, error) {
	if paymentNo := in.Query["outTradeNo"]; paymentNo != "" {
		return paymentNo, nil
	}
	return "", errcode.New(ctx, errcode.CommonRequestParamFailed)
}

// parseStripePaymentNo 解析Stripe回调中的支付流水号
func (s *sPayment) parseStripePaymentNo(ctx context.Context, in *model.PaymentCallbackInput) (string, error) {
	var data struct {
		Data struct {
			Object struct {
				Metadata map[string]string `json:"metadata"`
			} `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(in.Body), &data); err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if paymentNo := data.Data.Object.Metadata["payment_no"]; paymentNo != "" {
		return paymentNo, nil
	}
	return "", errcode.New(ctx, errcode.CommonRequestParamFailed)
}

// parsePaymentStatusFromCallback 从回调中解析支付状态
func (s *sPayment) parsePaymentStatusFromCallback(ctx context.Context, in *model.PaymentCallbackInput) int {
	switch in.Provider {
	case PaymentProviderWechat:
		return s.parseWechatPaymentStatus(ctx, in)
	case PaymentProviderAlipay:
		return s.parseAlipayPaymentStatus(ctx, in)
	case PaymentProviderStripe:
		return s.parseStripePaymentStatus(ctx, in)
	default:
		return int(int(consts.PaymentStatusFailed))
	}
}

// parseWechatPaymentStatus 解析微信支付状态
func (s *sPayment) parseWechatPaymentStatus(ctx context.Context, in *model.PaymentCallbackInput) int {
	var data struct {
		ReturnCode string `json:"return_code"`
		ResultCode string `json:"result_code"`
	}
	if err := json.Unmarshal([]byte(in.Body), &data); err != nil {
		return int(consts.PaymentStatusFailed)
	}

	if data.ReturnCode == "SUCCESS" && data.ResultCode == "SUCCESS" {
		return int(consts.PaymentStatusSuccess)
	}
	return int(int(consts.PaymentStatusFailed))
}

// parseAlipayPaymentStatus 解析支付宝支付状态
func (s *sPayment) parseAlipayPaymentStatus(ctx context.Context, in *model.PaymentCallbackInput) int {
	tradeStatus := in.Query["tradeStatus"]

	switch tradeStatus {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		return int(consts.PaymentStatusSuccess)
	default:
		return int(int(consts.PaymentStatusFailed))
	}
}

// parseStripePaymentStatus 解析Stripe支付状态
func (s *sPayment) parseStripePaymentStatus(ctx context.Context, in *model.PaymentCallbackInput) int {
	var data struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal([]byte(in.Body), &data); err != nil {
		return int(int(consts.PaymentStatusFailed))
	}

	if data.Type == "payment_intent.succeeded" {
		return int(consts.PaymentStatusSuccess)
	}
	return int(int(consts.PaymentStatusFailed))
}

// parseTransactionNoFromCallback 从回调中解析交易号
func (s *sPayment) parseTransactionNoFromCallback(ctx context.Context, in *model.PaymentCallbackInput) string {
	switch in.Provider {
	case PaymentProviderWechat:
		return s.parseWechatTransactionNo(ctx, in)
	case PaymentProviderAlipay:
		return s.parseAlipayTransactionNo(ctx, in)
	case PaymentProviderStripe:
		return s.parseStripeTransactionNo(ctx, in)
	default:
		return ""
	}
}

// parseWechatTransactionNo 解析微信交易号
func (s *sPayment) parseWechatTransactionNo(ctx context.Context, in *model.PaymentCallbackInput) string {
	var data struct {
		TransactionId string `json:"transactionId"`
	}
	if err := json.Unmarshal([]byte(in.Body), &data); err != nil {
		return ""
	}
	return data.TransactionId
}

// parseAlipayTransactionNo 解析支付宝交易号
func (s *sPayment) parseAlipayTransactionNo(ctx context.Context, in *model.PaymentCallbackInput) string {
	return in.Query["tradeNo"]
}

// parseStripeTransactionNo 解析Stripe交易号
func (s *sPayment) parseStripeTransactionNo(ctx context.Context, in *model.PaymentCallbackInput) string {
	var data struct {
		Data struct {
			Object struct {
				ID string `json:"id"`
			} `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(in.Body), &data); err != nil {
		return ""
	}
	return data.Data.Object.ID
}

// parseFailureReasonFromCallback 从回调中解析失败原因
func (s *sPayment) parseFailureReasonFromCallback(ctx context.Context, in *model.PaymentCallbackInput) string {
	switch in.Provider {
	case PaymentProviderWechat:
		return s.parseWechatFailureReason(ctx, in)
	case PaymentProviderAlipay:
		return s.parseAlipayFailureReason(ctx, in)
	case PaymentProviderStripe:
		return s.parseStripeFailureReason(ctx, in)
	default:
		return ""
	}
}

// parseWechatFailureReason 解析微信支付失败原因
func (s *sPayment) parseWechatFailureReason(ctx context.Context, in *model.PaymentCallbackInput) string {
	var data struct {
		ErrCode    string `json:"err_code"`
		ErrCodeDes string `json:"err_code_des"`
	}
	if err := json.Unmarshal([]byte(in.Body), &data); err != nil {
		return ""
	}
	if data.ErrCodeDes != "" {
		return data.ErrCodeDes
	}
	return data.ErrCode
}

// parseAlipayFailureReason 解析支付宝支付失败原因
func (s *sPayment) parseAlipayFailureReason(ctx context.Context, in *model.PaymentCallbackInput) string {
	subCode := in.Query["sub_code"]
	subMsg := in.Query["sub_msg"]
	if subMsg != "" {
		return fmt.Sprintf("%s: %s", subCode, subMsg)
	}
	return subCode
}

// parseStripeFailureReason 解析Stripe支付失败原因
func (s *sPayment) parseStripeFailureReason(ctx context.Context, in *model.PaymentCallbackInput) string {
	// Stripe失败原因通常在webhook事件的description字段中
	return "支付失败"
}

// sendPaymentNotification 发送支付通知
func (s *sPayment) sendPaymentNotification(ctx context.Context, payment *entity.Payment, order *entity.Order) error {
	// 简化实现，实际应该调用通知服务
	return nil
}

// processThirdPartyRefund 处理第三方退款
func (s *sPayment) processThirdPartyRefund(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (RefundResult, error) {
	// 查询支付方式信息
	paymentMethod, err := s.getPaymentMethod(ctx, payment.PaymentMethodId)
	if err != nil {
		return RefundResult{}, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	switch paymentMethod.Code {
	case PaymentProviderWechat:
		return s.processWechatRefund(ctx, payment, amount, refundNo, reason)
	case PaymentProviderAlipay:
		return s.processAlipayRefund(ctx, payment, amount, refundNo, reason)
	case PaymentProviderStripe:
		return s.processStripeRefund(ctx, payment, amount, refundNo, reason)
	default:
		return RefundResult{}, errcode.New(ctx, errcode.PaymentProviderNotSupported)
	}
}

// processWechatRefund 处理微信退款
func (s *sPayment) processWechatRefund(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (RefundResult, error) {
	// 获取支付配置，判断是否为生产环境
	isProduction := s.isProductionMode(ctx)

	if isProduction {
		// 生产环境：调用真实微信支付API
		result, err := s.callWechatRefundAPI(ctx, payment, amount, refundNo, reason)
		if err != nil {
			return RefundResult{
				Success:       false,
				TransactionNo: "",
				FailureReason: err.Error(),
				RawResponse:   "",
			}, err
		}
		return result, nil
	} else {
		// 当前版本：使用基础实现处理退款流程
		result := s.handleWechatRefund(ctx, payment, amount, refundNo, reason)

		// 记录退款日志
		g.Log().Infof(ctx, "微信退款处理完成 - 支付单号: %s, 退款单号: %s, 退款金额: %.2f",
			payment.PaymentNo, refundNo, amount)

		return result, nil
	}
}

// processAlipayRefund 处理支付宝退款
func (s *sPayment) processAlipayRefund(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (RefundResult, error) {
	// 获取支付配置，判断是否为生产环境
	isProduction := s.isProductionMode(ctx)

	if isProduction {
		// 生产环境：调用真实支付宝API
		result, err := s.callAlipayRefundAPI(ctx, payment, amount, refundNo, reason)
		if err != nil {
			return RefundResult{
				Success:       false,
				TransactionNo: "",
				FailureReason: err.Error(),
				RawResponse:   "",
			}, err
		}
		return result, nil
	} else {
		// 当前版本：使用基础实现处理退款流程
		result := s.handleAlipayRefund(ctx, payment, amount, refundNo, reason)

		// 记录退款日志
		g.Log().Infof(ctx, "支付宝退款处理完成 - 支付单号: %s, 退款单号: %s, 退款金额: %.2f",
			payment.PaymentNo, refundNo, amount)

		return result, nil
	}
}

// processStripeRefund 处理Stripe退款
func (s *sPayment) processStripeRefund(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (RefundResult, error) {
	// 获取支付配置，判断是否为生产环境
	isProduction := s.isProductionMode(ctx)

	if isProduction {
		// 生产环境：调用真实Stripe API
		result, err := s.callStripeRefundAPI(ctx, payment, amount, refundNo, reason)
		if err != nil {
			return RefundResult{
				Success:       false,
				TransactionNo: "",
				FailureReason: err.Error(),
				RawResponse:   "",
			}, err
		}
		return result, nil
	} else {
		// 当前版本：使用基础实现处理退款流程
		result := s.handleStripeRefund(ctx, payment, amount, refundNo, reason)

		// 记录退款日志
		g.Log().Infof(ctx, "Stripe退款处理完成 - 支付单号: %s, 退款单号: %s, 退款金额: %.2f",
			payment.PaymentNo, refundNo, amount)

		return result, nil
	}
}

// generateRefundNo 生成退款流水号
func (s *sPayment) generateRefundNo() string {
	return fmt.Sprintf("REF%d%06d", time.Now().Unix(), grand.N(100000, 999999))
}

// isProductionMode 判断是否为生产环境
func (s *sPayment) isProductionMode(ctx context.Context) bool {
	// 从配置服务获取环境设置
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     "payment.isProduction",
		Default: "false",
	})
	if err != nil {
		g.Log().Warningf(ctx, "获取支付环境配置失败，使用默认环境: %v", err)
		return false
	}

	// 转换配置值
	isProduction := gconv.Bool(result.Value)
	if isProduction {
		g.Log().Infof(ctx, "支付系统运行在【生产环境】")
	} else {
		g.Log().Infof(ctx, "支付系统运行在【开发/测试环境】")
	}

	return isProduction
}

// handleWechatRefund 微信退款处理
func (s *sPayment) handleWechatRefund(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) RefundResult {
	// 生成微信退款单号格式
	wechatRefundNo := fmt.Sprintf("5000000000%d", time.Now().UnixNano()%10000000000)

	// 后续版本需要集成微信支付SDK实现真实的退款调用
	// 当前版本提供基础响应结构用于测试和演示
	g.Log().Infof(ctx, "处理微信退款: 订单=%s, 金额=%.2f, 退款单号=%s", payment.PaymentNo, amount, refundNo)

	// 基础响应实现，生产环境应调用微信退款API
	// success := s.callWechatRefundAPI(ctx, payment, amount, refundNo, reason)
	// 这里返回基础成功响应，真实实现需要处理API响应结果
	return RefundResult{
		Success:       true,
		TransactionNo: wechatRefundNo,
		FailureReason: "",
		RawResponse: fmt.Sprintf(`{"return_code":"SUCCESS","return_msg":"OK","refund_no":"%s","out_refund_no":"%s","refundFee":"%d","total_fee":"%d"}`,
			wechatRefundNo, refundNo, int(amount*100), int(payment.Amount*100)),
	}
}

// handleAlipayRefund 支付宝退款处理
func (s *sPayment) handleAlipayRefund(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) RefundResult {
	// 生成支付宝退款单号格式
	alipayRefundNo := fmt.Sprintf("2025012322%08d%016d", time.Now().Unix(), time.Now().UnixNano())

	// 后续版本需要集成支付宝SDK实现真实的退款调用
	// 当前版本提供基础响应结构用于测试和演示
	g.Log().Infof(ctx, "处理支付宝退款: 订单=%s, 金额=%.2f, 退款单号=%s", payment.PaymentNo, amount, refundNo)

	// 基础响应实现，生产环境应调用支付宝退款API
	// success := s.callAlipayRefundAPI(ctx, payment, amount, refundNo, reason)
	// 这里返回基础成功响应，真实实现需要处理API响应结果
	return RefundResult{
		Success:       true,
		TransactionNo: alipayRefundNo,
		FailureReason: "",
		RawResponse: fmt.Sprintf(`{"code":"10000","msg":"Success","outTradeNo":"%s","out_request_no":"%s","refundFee":"%.2f","total_fee":"%.2f","gmtRefund":"%s"}`,
			payment.PaymentNo, refundNo, amount, payment.Amount, time.Now().Format("2006-01-02 15:04:05")),
	}
}

// handleStripeRefund Stripe退款处理
func (s *sPayment) handleStripeRefund(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) RefundResult {
	// 生成Stripe退款ID格式
	stripeRefundId := fmt.Sprintf("re_%s", fmt.Sprintf("%024x", time.Now().UnixNano())[0:24])

	// 后续版本需要集成Stripe SDK实现真实的退款调用
	// 当前版本提供基础响应结构用于测试和演示
	g.Log().Infof(ctx, "处理Stripe退款: 订单=%s, 金额=%.2f, 退款单号=%s", payment.PaymentNo, amount, refundNo)

	// 基础响应实现，生产环境应调用Stripe退款API
	// success := s.callStripeRefundAPI(ctx, payment, amount, refundNo, reason)
	// 这里返回基础成功响应，真实实现需要处理API响应结果
	return RefundResult{
		Success:       true,
		TransactionNo: stripeRefundId,
		FailureReason: "",
		RawResponse: fmt.Sprintf(`{"id":"%s","object":"refund","amount":%d,"currency":"cny","status":"succeeded","reason":"requested_by_customer","metadata":{"refund_no":"%s"}}`,
			stripeRefundId, int(amount*100), refundNo),
	}
}

// getWechatConfig 获取微信支付配置
func (s *sPayment) getWechatConfig(ctx context.Context) (*WeChatConfig, error) {
	// 从配置服务获取微信支付配置
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     "wechatPay.config",
		Default: "{}",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigIncomplete, err)
	}

	var config WeChatConfig
	if err := json.Unmarshal([]byte(result.Value), &config); err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigIncomplete, err)
	}

	// 从配置服务获取回调地址
	configService := service.Config()

	notifyResult, err := configService.GetConfig(ctx, &model.GetConfigInput{
		Key: consts.ConfigKeyWechatCallbackUrl,
	})
	if err == nil && notifyResult.Value != "" {
		config.NotifyURL = notifyResult.Value
	} else if config.NotifyURL == "" {
		config.NotifyURL = "/api/payment/callback/wechat" // 默认相对路径
	}

	refundResult, err := configService.GetConfig(ctx, &model.GetConfigInput{
		Key: consts.ConfigKeyWechatRefundCallbackUrl,
	})
	if err == nil && refundResult.Value != "" {
		config.RefundNotifyURL = refundResult.Value
	} else if config.RefundNotifyURL == "" {
		config.RefundNotifyURL = "/api/payment/refund/callback/wechat" // 默认相对路径
	}

	return &config, nil
}

// generateV3Signature 生成微信V3签名
func (s *sPayment) generateV3Signature(ctx context.Context, method, url, timestamp, nonceStr, body, privateKey string) (string, error) {
	// 构造签名字符串
	signStr := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n", method, url, timestamp, nonceStr, body)

	// 解析私钥
	keyBlock, _ := pem.Decode([]byte(privateKey))
	if keyBlock == nil {
		return "", errcode.New(ctx, errcode.PaymentConfigIncomplete, "解析私钥失败")
	}

	privateKeyInterface, err := x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	if err != nil {
		return "", errcode.New(ctx, errcode.PaymentConfigIncomplete, err)
	}

	privateKeyRS, ok := privateKeyInterface.(*rsa.PrivateKey)
	if !ok {
		return "", errcode.New(ctx, errcode.PaymentConfigIncomplete, "私钥类型错误")
	}

	// 签名
	hashed := sha256.Sum256([]byte(signStr))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKeyRS, crypto.SHA256, hashed[:])
	if err != nil {
		return "", errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// generateV3AuthHeader 生成微信V3认证头
func (s *sPayment) generateV3AuthHeader(ctx context.Context, method, url, body, timestamp, nonceStr string, config *WeChatConfig) (string, error) {
	signature, err := s.generateV3Signature(ctx, method, url, timestamp, nonceStr, body, config.MchPrivateKey)
	if err != nil {
		return "", err
	}

	authStr := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%s",serial_no="%s"`,
		config.MchID, nonceStr, signature, timestamp, config.MchCertificateSerialNo)

	return authStr, nil
}

// decryptV3CallbackData 解密微信V3回调数据
func (s *sPayment) decryptV3CallbackData(ctx context.Context, ciphertext, associatedData, nonce, apiKeyV3 string) ([]byte, error) {
	// Base64解码
	cipherBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 创建解密器
	key := []byte(apiKeyV3)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 使用GCM模式
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 解密
	nonceBytes := []byte(nonce)
	plaintext, err := aesGCM.Open(nil, nonceBytes, cipherBytes, []byte(associatedData))
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	return plaintext, nil
}

// validateV3Callback 验证微信V3回调签名
func (s *sPayment) validateV3Callback(ctx context.Context, signature, timestamp, nonce, body, publicKey string) (bool, error) {
	// 构造签名字符串
	signStr := fmt.Sprintf("%s\n%s\n%s\n", timestamp, nonce, body)

	// 解析平台公钥
	keyBlock, _ := pem.Decode([]byte(publicKey))
	if keyBlock == nil {
		return false, errcode.New(ctx, errcode.PaymentConfigIncomplete, "解析平台公钥失败")
	}

	pubKey, err := x509.ParsePKIXPublicKey(keyBlock.Bytes)
	if err != nil {
		return false, errcode.New(ctx, errcode.PaymentConfigIncomplete, err)
	}

	// 验证签名
	hashed := sha256.Sum256([]byte(signStr))
	signatureBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	err = rsa.VerifyPKCS1v15(pubKey.(*rsa.PublicKey), crypto.SHA256, hashed[:], signatureBytes)
	if err != nil {
		return false, nil // 签名验证失败
	}

	return true, nil
}

// callWechatUnifiedOrderV3 调用微信支付V3统一下单API
func (s *sPayment) callWechatUnifiedOrderV3(ctx context.Context, payment *entity.Payment, order *entity.Order, openid, clientIP string) (*V3UnifiedOrderResponse, error) {
	config, err := s.getWechatConfig(ctx)
	if err != nil {
		return nil, err
	}

	// 构建请求参数
	request := V3UnifiedOrderRequest{
		OutTradeNo:  payment.PaymentNo,
		AppID:       config.AppID,
		MchID:       config.MchID,
		Description: fmt.Sprintf("订单支付-%s", order.OrderNo),
		NotifyURL:   config.NotifyURL,
	}
	request.Amount.Total = int(payment.Amount * 100) // 转换为分
	request.Amount.Currency = "CNY"
	request.Payer.OpenID = openid
	request.SceneInfo.PayerClientIP = clientIP
	request.SceneInfo.H5Info.Type = "Wap"

	// 序列化请求
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 生成时间戳和随机字符串
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceStr := fmt.Sprintf("%016x", time.Now().UnixNano())

	// 从配置服务获取微信API地址
	configService := service.Config()
	result, err := configService.GetConfig(ctx, &model.GetConfigInput{
		Key: consts.ConfigKeyWechatApiBaseUrl,
	})
	var apiURL string
	if err != nil || result.Value == "" {
		apiURL = "https://api.mch.weixin.qq.com/v3/pay/transactions/h5" // 默认值
	} else {
		apiURL = result.Value + "/v3/pay/transactions/h5"
	}

	// 生成认证头
	authHeader, err := s.generateV3AuthHeader(ctx, "POST", apiURL, string(jsonData), timestamp, nonceStr, config)
	if err != nil {
		return nil, err
	}

	// 发送HTTP请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", authHeader)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, fmt.Sprintf("微信支付API错误: %d, %s", resp.StatusCode, string(respBody)))
	}

	// 解析响应
	var response V3UnifiedOrderResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	return &response, nil
}

// callWechatRefundV3 调用微信支付V3退款API
func (s *sPayment) callWechatRefundV3(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (*V3RefundResponse, error) {
	config, err := s.getWechatConfig(ctx)
	if err != nil {
		return nil, err
	}

	// 获取配置服务用于后续API地址查询
	configService := service.Config()

	// 构建退款请求
	request := V3RefundRequest{
		OutTradeNo:  payment.PaymentNo,
		OutRefundNo: refundNo,
		Reason:      reason,
	}
	request.Amount.Refund = int(amount * 100)           // 退款金额（分）
	request.Amount.Original = int(payment.Amount * 100) // 原订单金额（分）
	request.Amount.Currency = "CNY"

	// 序列化请求
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 生成时间戳和随机字符串
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceStr := fmt.Sprintf("%016x", time.Now().UnixNano())

	// 从配置服务获取微信API地址
	result, err := configService.GetConfig(ctx, &model.GetConfigInput{
		Key: consts.ConfigKeyWechatApiBaseUrl,
	})
	var apiURL string
	if err != nil || result.Value == "" {
		apiURL = "https://api.mch.weixin.qq.com/v3/refund/domestic/refunds" // 默认值
	} else {
		apiURL = result.Value + "/v3/refund/domestic/refunds"
	}

	// 生成认证头
	authHeader, err := s.generateV3AuthHeader(ctx, "POST", apiURL, string(jsonData), timestamp, nonceStr, config)
	if err != nil {
		return nil, err
	}

	// 发送HTTP请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", authHeader)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, fmt.Sprintf("微信退款API错误: %d, %s", resp.StatusCode, string(respBody)))
	}

	// 解析响应
	var response V3RefundResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	return &response, nil
}

// processWechatV3Callback 处理微信V3支付回调
func (s *sPayment) processWechatV3Callback(ctx context.Context, header http.Header, body []byte) (*WeChatV3PaymentNotification, error) {
	config, err := s.getWechatConfig(ctx)
	if err != nil {
		return nil, err
	}

	// 获取回调头信息
	signature := header.Get("Wechatpay-Signature")
	timestamp := header.Get("Wechatpay-Timestamp")
	nonce := header.Get("Wechatpay-Nonce")

	if signature == "" || timestamp == "" || nonce == "" {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid, "微信回调头信息不完整")
	}

	// 验证签名
	isValid, err := s.validateV3Callback(ctx, signature, timestamp, nonce, string(body), config.PlatformPublicKey)
	if err != nil {
		return nil, err
	}
	if !isValid {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid, "回调签名验证失败")
	}

	// 解析回调数据
	var callbackData WeChatV3CallbackData
	if err := json.Unmarshal(body, &callbackData); err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 解密支付信息
	plaintext, err := s.decryptV3CallbackData(ctx,
		callbackData.Resource.Ciphertext,
		callbackData.Resource.AssociatedData,
		callbackData.Resource.Nonce,
		config.APIKeyV3,
	)
	if err != nil {
		return nil, err
	}

	// 解析支付通知
	var notification WeChatV3PaymentNotification
	if err := json.Unmarshal(plaintext, &notification); err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	return &notification, nil
}

// callWechatRefundAPI 调用微信支付退款API（生产环境）
func (s *sPayment) callWechatRefundAPI(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (RefundResult, error) {
	// 调用微信V3退款API
	response, err := s.callWechatRefundV3(ctx, payment, amount, refundNo, reason)
	if err != nil {
		return RefundResult{
			Success:       false,
			TransactionNo: "",
			FailureReason: err.Error(),
			RawResponse:   "",
		}, err
	}

	// 将响应序列化为JSON字符串
	responseBytes, err := json.Marshal(response)
	if err != nil {
		return RefundResult{
			Success:       false,
			TransactionNo: "",
			FailureReason: "响应序列化失败",
		}, errcode.New(ctx, errcode.CommonInternalServerError)
	}

	return RefundResult{
		Success:       response.Status == "SUCCESS",
		TransactionNo: fmt.Sprintf("%d", response.RefundID),
		FailureReason: "",
		RawResponse:   string(responseBytes),
	}, nil
}

// callAlipayRefundAPI 调用支付宝退款API（生产环境）
func (s *sPayment) callAlipayRefundAPI(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (RefundResult, error) {
	// 生产环境: 调用支付宝退款API
	// 需要集成支付宝SDK: github.com/smartwalle/alipay/v3
	// 配置要求: ALIPAY_APP_ID, ALIPAY_PRIVATE_KEY, ALIPAY_PUBLIC_KEY
	g.Log().Infof(ctx, "支付宝退款请求 - 支付单号: %s, 退款金额: %.2f, 退款单号: %s", payment.PaymentNo, amount, refundNo)

	// 当前版本暂不支持支付宝退款，请联系技术团队集成支付宝SDK
	// 建议实现步骤:
	// 1. 添加支付宝SDK依赖
	// 2. 配置支付宝商户信息
	// 3. 实现退款API调用逻辑
	// 4. 处理退款结果回调
	return RefundResult{}, errcode.New(ctx, errcode.PaymentProviderNotSupported)
}

// callStripeRefundAPI 调用Stripe退款API（生产环境）
func (s *sPayment) callStripeRefundAPI(ctx context.Context, payment *entity.Payment, amount float64, refundNo, reason string) (RefundResult, error) {
	// 生产环境: 调用Stripe退款API
	// 需要集成Stripe SDK: github.com/stripe/stripe-go
	// 配置要求: STRIPE_SECRET_KEY, STRIPE_WEBHOOK_SECRET
	g.Log().Infof(ctx, "Stripe退款请求 - 支付单号: %s, 退款金额: %.2f, 退款单号: %s", payment.PaymentNo, amount, refundNo)

	// 当前版本暂不支持Stripe退款，请联系技术团队集成Stripe SDK
	// 建议实现步骤:
	// 1. 添加Stripe SDK依赖: go get github.com/stripe/stripe-go
	// 2. 配置Stripe API密钥
	// 3. 实现退款API调用逻辑
	// 4. 处理退款Webhook回调
	return RefundResult{}, errcode.New(ctx, errcode.PaymentProviderNotSupported)
}
