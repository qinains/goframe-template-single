package model

import (
	"encoding/json"
)

// AliyunSmsRequest 阿里云短信请求数据对象
type AliyunSmsRequest struct {
	// 公共参数
	Format           string `json:"format" dc:"返回值的类型，支持JSON和XML"`
	Version          string `json:"version" dc:"API版本号"`
	AccessKeyId      string `json:"accessKeyId" dc:"阿里云颁发给用户的访问服务所用的密钥ID"`
	SignatureMethod  string `json:"signatureMethod" dc:"签名方式"`
	Timestamp        string `json:"timestamp" dc:"请求时间戳"`
	SignatureVersion string `json:"signatureVersion" dc:"签名算法版本"`
	SignatureNonce   string `json:"signatureNonce" dc:"唯一随机数"`
	Action           string `json:"action" dc:"接口名称"`

	// 业务参数
	PhoneNumbers  string               `json:"phoneNumbers" dc:"手机号"`
	SignName      string               `json:"signName" dc:"短信签名"`
	TemplateCode  string               `json:"templateCode" dc:"短信模板CODE"`
	TemplateParam *AliyunTemplateParam `json:"templateParam" dc:"短信模板变量"`
	OutId         string               `json:"outId" dc:"外部流水号"`
}

// AliyunTemplateParam 阿里云短信模板参数数据对象
type AliyunTemplateParam struct {
	Code string `json:"code" dc:"验证码"`
}

// ToMap 转换为map[string]string用于签名
func (r *AliyunSmsRequest) ToMap() map[string]string {
	result := make(map[string]string)

	// 添加字符串字段
	result["Format"] = r.Format
	result["Version"] = r.Version
	result["AccessKeyId"] = r.AccessKeyId
	result["SignatureMethod"] = r.SignatureMethod
	result["Timestamp"] = r.Timestamp
	result["SignatureVersion"] = r.SignatureVersion
	result["SignatureNonce"] = r.SignatureNonce
	result["Action"] = r.Action
	result["PhoneNumbers"] = r.PhoneNumbers
	result["SignName"] = r.SignName
	result["TemplateCode"] = r.TemplateCode
	result["OutId"] = r.OutId

	// 处理模板参数
	if r.TemplateParam != nil {
		templateParamJson, err := json.Marshal(r.TemplateParam)
		if err != nil {
			// 在模型转换中，如果JSON序列化失败，记录日志并使用空值
			result["TemplateParam"] = "{}"
		} else {
			result["TemplateParam"] = string(templateParamJson)
		}
	}

	return result
}
