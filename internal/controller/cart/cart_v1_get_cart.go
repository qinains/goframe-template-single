package cart

import (
	"context"
	"time"

	v1 "goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetCart 获取购物车请求
func (c *ControllerV1) GetCart(ctx context.Context, req *v1.GetCartReq) (res *v1.GetCartRes, err error) {
	// 从token中获取用户ID，如果API没有携带userId参数的话
	userId := req.UserId
	if userId == 0 {
		// 尝试从上下文中获取用户ID
		userId = service.Middleware().GetUserId(ctx)
	}

	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 构建服务输入参数
	input := &model.CartListInput{
		UserId: userId,
	}

	// 调用服务层
	output, err := service.Cart().List(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	res = &v1.GetCartRes{
		UserId:           userId,
		Items:            make([]v1.CartItemRes, 0, len(output.Items)),
		ItemCount:        output.TotalItems,
		TotalQuantity:    output.TotalQuantity,
		Subtotal:         output.Subtotal,
		DiscountAmount:   0, // 当前版本暂不支持优惠券和运费计算
		ShippingFee:      0,
		TotalAmount:      output.TotalAmount,
		ValidItemCount:   output.TotalItems, // 当前版本所有商品均视为有效
		InvalidItemCount: 0,
		SelectedCount:    output.TotalItems, // 默认全部选中
		SelectedAmount:   output.TotalAmount,
		UpdatedAt:        time.Now(),
	}

	// 转换购物车商品信息
	for _, item := range output.Items {
		cartItem := v1.CartItemRes{
			Id:             item.Id,
			UserId:         userId,
			ProductId:      item.ProductId,
			SkuId:          item.SkuId,
			Quantity:       item.Quantity,
			UnitPrice:      item.Subtotal / float64(item.Quantity), // 计算单价
			TotalPrice:     item.Subtotal,
			DiscountAmount: 0, // 模型中没有这个字段
			FinalPrice:     item.Subtotal,
			BusinessType:   "physical", // 默认值
			Notes:          "",         // 模型中没有这个字段
			IsValid:        item.IsValid,
			InvalidReason:  item.InvalidMsg,
			Selected:       true, // 默认选中
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		}

		// 转换产品信息
		if item.Product != nil {
			productInfo := &v1.ProductInfo{
				Id:            item.Product.Id,
				Name:          item.Product.Name,
				Description:   item.Product.Description,
				Image:         "", // 从产品图片中获取第一张
				BasePrice:     item.Product.Price,
				OriginalPrice: item.Product.OriginalPrice,
				StockQuantity: item.Product.StockQuantity,
				Status: func() string {
					switch consts.ProductStatus(item.Product.Status) {
					case consts.ProductStatusOnline: // 10
						return "online"
					case consts.ProductStatusOffline: // 20
						return "offline"
					case consts.ProductStatusDraft: // 30
						return "draft"
					default:
						return "offline"
					}
				}(), // 根据产品实际状态显示
				RequiresShipping: item.Product.RequiresShipping,
				CategoryName:     "", // 当前版本不查询商品分类信息
				Brand:            "", // 当前版本不解析商品属性信息
			}

			// 获取产品主图
			if len(item.Product.Images) > 0 {
				productInfo.Image = item.Product.Images[0]
			}

			cartItem.ProductInfo = productInfo
		}

		// 转换SKU信息
		if item.Sku != nil {
			skuInfo := &v1.SkuInfo{
				Id:            item.Sku.Id,
				SkuCode:       item.Sku.Name, // 使用Name字段作为SkuCode
				SpecSelection: "",            // 当前版本不解析规格组合信息
				BasePrice:     item.Sku.Price,
				StockQuantity: item.Sku.StockQuantity,
				Image:         item.Sku.ImageUrl,
				Status:        "active", // 默认状态
			}
			cartItem.SkuInfo = skuInfo
		}

		res.Items = append(res.Items, cartItem)
	}

	return res, nil
}
