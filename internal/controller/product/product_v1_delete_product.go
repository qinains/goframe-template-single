package product

import (
	"context"

	"goframe-template-single/api/product/v1"
	"goframe-template-single/internal/service"
)

// DeleteProduct 删除产品请求
func (c *ControllerV1) DeleteProduct(ctx context.Context, req *v1.DeleteProductReq) (res *v1.DeleteProductRes, err error) {
	// 调用服务层删除产品
	err = service.Product().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.DeleteProductRes{
		Success: true,
	}, nil
}
