package shipping

import (
	"context"

	"goframe-template-single/api/shipping/v1"
	"goframe-template-single/internal/service"
)

// GetShippingCompanies 获取物流公司列表请求
func (c *ControllerV1) GetShippingCompanies(ctx context.Context, req *v1.GetShippingCompaniesReq) (res *v1.GetShippingCompaniesRes, err error) {
	// 调用服务层获取物流公司列表
	output, err := service.Shipping().QueryCompanies(ctx)
	if err != nil {
		return nil, err
	}

	// 转换业务层模型到API响应模型
	companies := make([]v1.ShippingCompany, 0, len(output.Companies))
	for _, company := range output.Companies {
		companyRes := v1.ShippingCompany{
			Code:        company.Code,
			Name:        company.Name,
			Description: company.Description,
			Website:     company.Website,
			Phone:       company.Phone,
		}
		companies = append(companies, companyRes)
	}

	// 构建响应
	return &v1.GetShippingCompaniesRes{
		Companies: companies,
	}, nil
}
