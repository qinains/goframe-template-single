package cart

import (
	"context"
	"fmt"
	"strings"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"

	"github.com/gogf/gf/v2/database/gdb"
)

type sCart struct{}

func New() *sCart {
	return &sCart{}
}

// Add 添加商品到购物车
func (s *sCart) Add(ctx context.Context, in *model.CartAddInput) error {
	// 检查产品是否存在且可用
	product, err := s.checkProductAvailable(ctx, in.ProductId)
	if err != nil {
		return err
	}

	// 如果是多规格商品，检查SKU
	var sku *entity.ProductSku
	if in.SkuId != nil {
		sku, err = s.checkSkuAvailable(ctx, *in.SkuId)
		if err != nil {
			return err
		}
	}

	// 检查库存
	if sku != nil {
		if sku.StockQuantity < in.Quantity {
			return errcode.New(ctx, errcode.ProductInsufficientStock)
		}
	} else {
		if product.StockQuantity < in.Quantity {
			return errcode.New(ctx, errcode.ProductInsufficientStock)
		}
	}

	// 获取或创建用户购物车
	cartId, err := s.getOrCreateCart(ctx, in.UserId)
	if err != nil {
		return err
	}

	// 检查是否已存在相同的商品
	var existingItem *entity.CartItem
	if sku != nil {
		err = dao.CartItem.Ctx(ctx).
			Where(do.CartItem{
				CartId:    cartId,
				ProductId: in.ProductId,
				SkuId:     *in.SkuId,
			}).
			Scan(&existingItem)
	} else {
		err = dao.CartItem.Ctx(ctx).
			Where(do.CartItem{
				CartId:    cartId,
				ProductId: in.ProductId,
			}).
			Where(dao.CartItem.Columns().SkuId, "is null").
			Scan(&existingItem)
	}

	if err != nil {
		return errcode.New(ctx, errcode.CartAddFailed, err)
	}

	// 计算单价
	unitPrice := 0.0
	if sku != nil {
		unitPrice = float64(sku.Price)
	} else {
		unitPrice = float64(product.Price)
	}

	// 使用事务处理购物车操作
	return dao.Cart.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if existingItem != nil {
			// 更新现有商品数量
			newQuantity := existingItem.Quantity + in.Quantity

			// 再次检查库存
			if sku != nil {
				if sku.StockQuantity < newQuantity {
					return errcode.New(ctx, errcode.ProductInsufficientStock)
				}
			} else {
				if product.StockQuantity < newQuantity {
					return errcode.New(ctx, errcode.ProductInsufficientStock)
				}
			}

			_, err = dao.CartItem.Ctx(ctx).
				Where(dao.CartItem.Columns().Id, existingItem.Id).
				Data(do.CartItem{
					Quantity:   newQuantity,
					TotalPrice: unitPrice * float64(newQuantity),
					UpdatedAt:  time.Now(),
				}).
				Update()
		} else {
			// 添加新商品
			cartItemData := do.CartItem{
				CartId:     cartId,
				ProductId:  in.ProductId,
				Quantity:   in.Quantity,
				UnitPrice:  unitPrice,
				TotalPrice: unitPrice * float64(in.Quantity),
				AddedAt:    time.Now(),
				UpdatedAt:  time.Now(),
			}

			if sku != nil {
				cartItemData.SkuId = *in.SkuId
			}

			_, err = dao.CartItem.Ctx(ctx).Data(cartItemData).Insert()
		}

		if err != nil {
			return errcode.New(ctx, errcode.CartItemAddedFailed, err)
		}

		// 更新购物车总金额和总数量
		return s.updateCartSummary(ctx, cartId)
	})
}

// Update 更新购物车商品数量
func (s *sCart) Update(ctx context.Context, in *model.CartUpdateInput) (*model.CartUpdateOutput, error) {
	// 检查购物车商品是否存在
	var cartItem *entity.CartItem
	err := dao.CartItem.Ctx(ctx).
		Where(do.CartItem{
			Id: in.Id,
		}).
		Scan(&cartItem)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartItemNotFound, err)
	}
	if cartItem == nil {
		return nil, errcode.New(ctx, errcode.CartItemNotFound)
	}

	// 验证用户权限
	cart, err := s.getCartById(ctx, cartItem.CartId)
	if err != nil {
		return nil, err
	}
	if cart.UserId != in.UserId {
		return nil, errcode.New(ctx, errcode.CartPermissionDenied)
	}

	// 构建更新数据
	updateData := do.CartItem{
		UpdatedAt: time.Now(),
	}

	// 处理数量更新
	if in.Quantity != nil {
		quantity := *in.Quantity

		// 检查库存
		if cartItem.SkuId != 0 {
			sku, err := s.checkSkuAvailable(ctx, cartItem.SkuId)
			if err != nil {
				return nil, err
			}
			if sku.StockQuantity < quantity {
				return nil, errcode.New(ctx, errcode.ProductInsufficientStock)
			}
		} else {
			product, err := s.checkProductAvailable(ctx, cartItem.ProductId)
			if err != nil {
				return nil, err
			}
			if product.StockQuantity < quantity {
				return nil, errcode.New(ctx, errcode.ProductInsufficientStock)
			}
		}

		// 更新数量和小计
		unitPrice := cartItem.UnitPrice
		updateData.Quantity = quantity
		updateData.TotalPrice = unitPrice * float64(quantity)
	}

	// 执行更新
	_, err = dao.CartItem.Ctx(ctx).
		Where(dao.CartItem.Columns().Id, in.Id).
		Data(updateData).
		Update()

	if err != nil {
		return nil, errcode.New(ctx, errcode.CartItemUpdateFailed, err)
	}

	// 更新购物车总金额和总数量
	err = s.updateCartSummary(ctx, cartItem.CartId)
	if err != nil {
		return nil, err
	}

	return &model.CartUpdateOutput{
		Success: true,
		Message: "更新成功",
	}, nil
}

// Remove 移除购物车商品
func (s *sCart) Remove(ctx context.Context, in *model.CartRemoveInput) (*model.CartRemoveOutput, error) {
	// 检查购物车商品是否存在
	var cartItem *entity.CartItem
	err := dao.CartItem.Ctx(ctx).
		Where(do.CartItem{
			Id: in.Id,
		}).
		Scan(&cartItem)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartItemNotFound, err)
	}
	if cartItem == nil {
		return nil, errcode.New(ctx, errcode.CartItemNotFound)
	}

	// 验证用户权限
	cart, err := s.getCartById(ctx, cartItem.CartId)
	if err != nil {
		return nil, err
	}
	if cart.UserId != in.UserId {
		return nil, errcode.New(ctx, errcode.CartPermissionDenied)
	}

	// 使用事务处理删除操作
	err = dao.Cart.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除购物车商品
		_, err = dao.CartItem.Ctx(ctx).
			Where(dao.CartItem.Columns().Id, in.Id).
			Delete()
		if err != nil {
			return errcode.New(ctx, errcode.CartItemRemoveFailed, err)
		}

		// 更新购物车总金额和总数量
		return s.updateCartSummary(ctx, cartItem.CartId)
	})
	if err != nil {
		return nil, err
	}

	return &model.CartRemoveOutput{
		Success: true,
		Message: "移除成功",
	}, nil
}

// Clear 清空购物车
func (s *sCart) Clear(ctx context.Context, in *model.CartClearInput) (*model.CartClearOutput, error) {
	// 获取用户购物车
	cart, err := s.getUserCart(ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		return &model.CartClearOutput{
			Success:      true,
			ClearedCount: 0,
			Message:      "购物车已为空",
		}, nil
	}

	// 获取清空前的商品数量
	count, err := dao.CartItem.Ctx(ctx).
		Where(do.CartItem{
			CartId: cart.Id,
		}).
		Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartClearFailed, err)
	}

	// 使用事务处理清空操作
	err = dao.Cart.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除所有购物车商品
		_, err := dao.CartItem.Ctx(ctx).
			Where(do.CartItem{
				CartId: cart.Id,
			}).
			Delete()
		if err != nil {
			return errcode.New(ctx, errcode.CartClearFailed, err)
		}

		// 重置购物车总金额和总数量
		_, err = dao.Cart.Ctx(ctx).
			Where(dao.Cart.Columns().Id, cart.Id).
			Data(do.Cart{
				TotalQuantity: 0,
				TotalAmount:   0,
				UpdatedAt:     time.Now(),
			}).
			Update()
		if err != nil {
			return errcode.New(ctx, errcode.CartClearFailed, err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &model.CartClearOutput{
		Success:      true,
		ClearedCount: count,
		Message:      fmt.Sprintf("成功清空%d个商品", count),
	}, nil
}

// List 获取购物车列表
func (s *sCart) List(ctx context.Context, in *model.CartListInput) (*model.CartListOutput, error) {
	// 获取用户购物车
	cart, err := s.getUserCart(ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		// 购物车不存在，返回空列表
		return &model.CartListOutput{
			Items:         []*model.CartItemOutput{},
			TotalItems:    0,
			TotalQuantity: 0,
			Subtotal:      0.0,
			TotalAmount:   0.0,
		}, nil
	}

	// 查询购物车商品
	var cartItems []*entity.CartItem
	err = dao.CartItem.Ctx(ctx).
		Where(do.CartItem{
			CartId: cart.Id,
		}).
		OrderDesc(dao.CartItem.Columns().AddedAt).
		Scan(&cartItems)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartListFailed, err)
	}

	// 构建购物车商品输出
	items := make([]*model.CartItemOutput, 0, len(cartItems))
	totalQuantity := 0
	subtotal := 0.0

	for _, cartItem := range cartItems {
		// 查询产品信息
		productInfo := s.getProductInfo(ctx, cartItem.ProductId)
		var skuInfo *model.SkuInfo = nil
		if cartItem.SkuId != 0 {
			skuInfo = s.getSkuInfo(ctx, cartItem.SkuId)
		}

		// 检查商品有效性
		isValid, invalidMsg := s.checkItemValidity(ctx, cartItem, productInfo, skuInfo)

		// 转换为输出格式
		var productOutput *model.ProductOutput = nil
		if productInfo != nil {
			productOutput = &model.ProductOutput{
				Id:            productInfo.Id,
				Name:          productInfo.Name,
				Description:   productInfo.Description,
				Price:         productInfo.Price,
				OriginalPrice: productInfo.OriginalPrice,
				Images:        s.parseImages(productInfo.Images),
			}
		}

		var skuOutput *model.SkuOutput = nil
		if skuInfo != nil {
			skuOutput = &model.SkuOutput{
				Id:            skuInfo.Id,
				Name:          skuInfo.Name,
				Price:         skuInfo.Price,
				StockQuantity: skuInfo.StockQuantity,
			}
		}

		itemOutput := &model.CartItemOutput{
			Id:         cartItem.Id,
			ProductId:  cartItem.ProductId,
			SkuId:      nil,
			Quantity:   cartItem.Quantity,
			Product:    productOutput, // 产品信息
			Sku:        skuOutput,     // SKU信息
			Subtotal:   cartItem.TotalPrice,
			IsValid:    isValid,
			InvalidMsg: invalidMsg,
			CreatedAt:  cartItem.AddedAt,
			UpdatedAt:  cartItem.UpdatedAt,
		}

		if cartItem.SkuId != 0 {
			skuId := cartItem.SkuId
			itemOutput.SkuId = &skuId
		}

		items = append(items, itemOutput)
		totalQuantity += cartItem.Quantity
		subtotal += cartItem.TotalPrice
	}

	return &model.CartListOutput{
		Items:         items,
		TotalItems:    len(items),
		TotalQuantity: totalQuantity,
		Subtotal:      subtotal,
		TotalAmount:   cart.TotalAmount,
	}, nil
}

// Check 检查购物车商品有效性
func (s *sCart) Check(ctx context.Context, in *model.CartCheckInput) (*model.CartCheckOutput, error) {
	// 获取购物车列表
	cartList, err := s.List(ctx, &model.CartListInput{
		UserId: in.UserId,
	})
	if err != nil {
		return nil, err
	}

	// 如果指定了ItemIds，只检查指定商品
	itemMap := make(map[uint64]bool)
	if len(in.ItemIds) > 0 {
		for _, id := range in.ItemIds {
			itemMap[id] = true
		}
	}

	validItems := make([]*model.CartItemOutput, 0)
	invalidItems := make([]*model.CartItemOutput, 0)
	totalAmount := 0.0
	canCheckout := true

	for _, item := range cartList.Items {
		// 如果指定了ItemIds，跳过不在列表中的商品
		if len(itemMap) > 0 && !itemMap[item.Id] {
			continue
		}

		if item.IsValid {
			validItems = append(validItems, item)
			totalAmount += item.Subtotal
		} else {
			invalidItems = append(invalidItems, item)
			canCheckout = false
		}
	}

	errorMessage := ""
	if !canCheckout {
		errorMessage = "购物车中存在无效商品，无法结算"
	}

	return &model.CartCheckOutput{
		ValidItems:   validItems,
		InvalidItems: invalidItems,
		CanCheckout:  canCheckout,
		TotalAmount:  totalAmount,
		ErrorMessage: errorMessage,
	}, nil
}

// Sync 同步购物车
func (s *sCart) Sync(ctx context.Context, in *model.CartSyncInput) (*model.CartSyncOutput, error) {
	// 使用事务处理同步操作
	err := dao.Cart.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取用户购物车
		cart, err := s.getUserCart(ctx, in.UserId)
		if err != nil {
			return errcode.New(ctx, errcode.CartListFailed, err)
		}

		// 获取现有购物车商品
		var existingItems []*entity.CartItem
		err = dao.CartItem.Ctx(ctx).
			Where(do.CartItem{CartId: cart.Id}).
			Scan(&existingItems)
		if err != nil {
			return errcode.New(ctx, errcode.CartListFailed, err)
		}

		// 创建现有商品映射
		existingMap := make(map[string]*entity.CartItem)
		for _, item := range existingItems {
			key := fmt.Sprintf("%d_%d", item.ProductId, item.SkuId)
			existingMap[key] = item
		}

		// conflictItems - 根据业务需要可在此实现冲突商品检测逻辑

		// 处理同步操作
		for _, syncItem := range in.Items {
			// 检查商品是否有效
			product, err := s.checkProductAvailable(ctx, syncItem.ProductId)
			if err != nil {
				continue // 跳过无效商品
			}

			var sku *entity.ProductSku
			if syncItem.SkuId != nil {
				sku, err = s.checkSkuAvailable(ctx, *syncItem.SkuId)
				if err != nil {
					continue // 跳过无效SKU
				}
			}

			// 检查是否已存在相同的商品
			var existingItem *entity.CartItem
			if sku != nil {
				err = dao.CartItem.Ctx(ctx).
					Where(do.CartItem{
						CartId:    cart.Id,
						ProductId: syncItem.ProductId,
						SkuId:     *syncItem.SkuId,
					}).
					Scan(&existingItem)
			} else {
				err = dao.CartItem.Ctx(ctx).
					Where(do.CartItem{
						CartId:    cart.Id,
						ProductId: syncItem.ProductId,
					}).
					Where(dao.CartItem.Columns().SkuId, "is null").
					Scan(&existingItem)
			}

			if err != nil {
				continue
			}

			// 计算单价
			unitPrice := 0.0
			if sku != nil {
				unitPrice = sku.Price
			} else {
				unitPrice = product.Price
			}

			if existingItem != nil {
				// 更新现有商品数量
				newQuantity := existingItem.Quantity + syncItem.Quantity

				// 检查库存限制
				maxQuantity := 999 // 假设最大购买数量
				if sku != nil {
					if sku.StockQuantity < newQuantity {
						newQuantity = sku.StockQuantity
					}
				} else {
					if product.StockQuantity < newQuantity {
						newQuantity = product.StockQuantity
					}
				}

				if newQuantity > maxQuantity {
					newQuantity = maxQuantity
				}

				_, err = dao.CartItem.Ctx(ctx).
					Where(dao.CartItem.Columns().Id, existingItem.Id).
					Data(do.CartItem{
						Quantity:   newQuantity,
						TotalPrice: unitPrice * float64(newQuantity),
						UpdatedAt:  time.Now(),
					}).
					Update()
			} else {
				// 添加新商品
				cartItemData := do.CartItem{
					CartId:     cart.Id,
					ProductId:  syncItem.ProductId,
					Quantity:   syncItem.Quantity,
					UnitPrice:  unitPrice,
					TotalPrice: unitPrice * float64(syncItem.Quantity),
					AddedAt:    time.Now(),
					UpdatedAt:  time.Now(),
				}

				if sku != nil {
					cartItemData.SkuId = *syncItem.SkuId
				}

				_, err = dao.CartItem.Ctx(ctx).Data(cartItemData).Insert()
			}

			if err != nil {
				continue // 忽略错误，继续处理下一个商品
			}
		}

		// 更新购物车总金额和总数量
		return s.updateCartSummary(ctx, cart.Id)
	})

	if err != nil {
		return nil, errcode.New(ctx, errcode.CartUpdateFailed, err)
	}

	// 获取购物车详情信息
	cartListOutput, err := s.List(ctx, &model.CartListInput{UserId: in.UserId})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartListFailed, err)
	}

	// 构建同步输出
	return &model.CartSyncOutput{
		Success:       true,
		ConflictItems: []uint64{},
		Cart:          cartListOutput,
		Message:       "购物车同步成功",
	}, nil
}

// 辅助方法

// checkProductAvailable 检查产品是否可用
func (s *sCart) checkProductAvailable(ctx context.Context, productId uint64) (*entity.Product, error) {
	var product *entity.Product
	err := dao.Product.Ctx(ctx).
		Where(do.Product{
			Id: productId,
		}).
		Where(dao.Product.Columns().Status, consts.ProductStatusOnline).
		Scan(&product)
	if err != nil {
		return nil, errcode.New(ctx, errcode.ProductNotFound, err)
	}
	if product == nil {
		return nil, errcode.New(ctx, errcode.ProductNotFound)
	}
	return product, nil
}

// checkSkuAvailable 检查SKU是否可用
func (s *sCart) checkSkuAvailable(ctx context.Context, skuId uint64) (*entity.ProductSku, error) {
	var sku *entity.ProductSku
	err := dao.ProductSku.Ctx(ctx).
		Where(do.ProductSku{
			Id: skuId,
		}).
		Where(dao.ProductSku.Columns().Status, consts.SkuStatusActive).
		Scan(&sku)
	if err != nil {
		return nil, errcode.New(ctx, errcode.ProductSKUNotFound, err)
	}
	if sku == nil {
		return nil, errcode.New(ctx, errcode.ProductSKUNotFound)
	}
	return sku, nil
}

// getOrCreateCart 获取或创建购物车
func (s *sCart) getOrCreateCart(ctx context.Context, userId uint64) (uint64, error) {
	// 先查询现有购物车
	cart, err := s.getUserCart(ctx, userId)
	if err != nil {
		return 0, err
	}

	if cart != nil {
		return cart.Id, nil
	}

	// 创建新购物车
	result, err := dao.Cart.Ctx(ctx).
		Data(do.Cart{
			UserId:        userId,
			TotalQuantity: 0,
			TotalAmount:   0,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}).
		Insert()
	if err != nil {
		return 0, errcode.New(ctx, errcode.CartCreateFailed, err)
	}

	cartId, err := result.LastInsertId()
	if err != nil {
		return 0, errcode.New(ctx, errcode.CartCreateFailed, err)
	}

	return uint64(cartId), nil
}

// getUserCart 获取用户购物车
func (s *sCart) getUserCart(ctx context.Context, userId uint64) (*entity.Cart, error) {
	var cart *entity.Cart
	err := dao.Cart.Ctx(ctx).
		Where(do.Cart{
			UserId: userId,
		}).
		OrderDesc(dao.Cart.Columns().CreatedAt).
		Scan(&cart)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartNotFound, err)
	}
	return cart, nil
}

// getCartById 根据ID获取购物车
func (s *sCart) getCartById(ctx context.Context, cartId uint64) (*entity.Cart, error) {
	var cart *entity.Cart
	err := dao.Cart.Ctx(ctx).
		Where(do.Cart{
			Id: cartId,
		}).
		Scan(&cart)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartNotFound, err)
	}
	if cart == nil {
		return nil, errcode.New(ctx, errcode.CartNotFound)
	}
	return cart, nil
}

// updateCartSummary 更新购物车总金额和总数量
func (s *sCart) updateCartSummary(ctx context.Context, cartId uint64) error {
	// 统计购物车商品总数和总金额
	var summary struct {
		TotalQuantity int     `json:"totalQuantity"`
		TotalAmount   float64 `json:"totalAmount"`
	}

	err := dao.CartItem.Ctx(ctx).
		Fields(dao.CartItem.Columns().Quantity, dao.CartItem.Columns().TotalPrice).
		Where(do.CartItem{
			CartId: cartId,
		}).
		Scan(&summary)
	if err != nil {
		return errcode.New(ctx, errcode.CartCalculateFailed, err)
	}

	// 更新购物车汇总信息
	_, err = dao.Cart.Ctx(ctx).
		Where(dao.Cart.Columns().Id, cartId).
		Data(do.Cart{
			TotalQuantity: summary.TotalQuantity,
			TotalAmount:   summary.TotalAmount,
			UpdatedAt:     time.Now(),
		}).
		Update()

	if err != nil {
		return errcode.New(ctx, errcode.CartUpdateFailed, err)
	}

	return nil
}

// getProductInfo 获取产品信息
func (s *sCart) getProductInfo(ctx context.Context, productId uint64) *model.ProductInfo {
	product := &entity.Product{}
	err := dao.Product.Ctx(ctx).
		Where(dao.Product.Columns().Id, productId).
		Fields(dao.Product.Columns().Name, dao.Product.Columns().Description,
			dao.Product.Columns().Price, dao.Product.Columns().OriginalPrice, dao.Product.Columns().Images).
		Scan(product)
	if err != nil {
		return nil
	}

	return &model.ProductInfo{
		Id:            product.Id,
		Name:          product.Name,
		Description:   product.Description,
		Price:         float64(product.Price),
		OriginalPrice: float64(product.OriginalPrice),
		Images:        product.Images,
	}
}

// getSkuInfo 获取SKU信息
func (s *sCart) getSkuInfo(ctx context.Context, skuId uint64) *model.SkuInfo {
	sku := &entity.ProductSku{}
	err := dao.ProductSku.Ctx(ctx).
		Where(dao.ProductSku.Columns().Id, skuId).
		Fields(dao.ProductSku.Columns().Name, dao.ProductSku.Columns().Price, dao.ProductSku.Columns().StockQuantity).
		Scan(sku)
	if err != nil {
		return nil
	}

	return &model.SkuInfo{
		Id:            sku.Id,
		Name:          sku.Name,
		Price:         float64(sku.Price),
		StockQuantity: sku.StockQuantity,
	}
}

// checkItemValidity 检查商品有效性
func (s *sCart) checkItemValidity(ctx context.Context, cartItem *entity.CartItem, product *model.ProductInfo, skuInfo *model.SkuInfo) (bool, string) {
	// 检查产品是否存在且有效
	if product == nil {
		return false, "商品不存在"
	}

	// 检查SKU是否存在且有效
	if cartItem.SkuId != 0 && skuInfo == nil {
		return false, "商品规格不存在"
	}

	// 检查库存
	if skuInfo != nil && skuInfo.StockQuantity < cartItem.Quantity {
		return false, "SKU库存不足"
	} else if skuInfo == nil && product.Id > 0 {
		// 检查产品主库存
		if product.StockQuantity < cartItem.Quantity {
			return false, "商品库存不足"
		}
	}

	return true, ""
}

// parseImages 解析产品图片
func (s *sCart) parseImages(images string) []string {
	if images == "" {
		return []string{}
	}

	// 解析图片URL，假设是逗号分隔的格式
	if strings.Contains(images, ",") {
		return strings.Split(images, ",")
	}

	return []string{images}
}

// MoveToFavorites 移动到收藏夹
func (s *sCart) MoveToFavorites(ctx context.Context, in *model.MoveToFavoritesInput) (*model.MoveToFavoritesOutput, error) {
	// 检查购物车商品是否存在
	var cartItem *entity.CartItem
	err := dao.CartItem.Ctx(ctx).
		Where(do.CartItem{
			Id: in.Id,
		}).
		Scan(&cartItem)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartItemNotFound)
	}
	if cartItem == nil {
		return nil, errcode.New(ctx, errcode.CartItemNotFound)
	}

	// 验证用户权限
	cart, err := s.getCartById(ctx, cartItem.CartId)
	if err != nil {
		return nil, err
	}
	if cart.UserId != in.UserId {
		return nil, errcode.New(ctx, errcode.CartPermissionDenied)
	}

	// 使用事务处理删除操作
	err = dao.Cart.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除购物车商品
		_, err = dao.CartItem.Ctx(ctx).
			Where(dao.CartItem.Columns().Id, in.Id).
			Delete()
		if err != nil {
			return errcode.New(ctx, errcode.CartItemRemoveFailed)
		}

		// 更新购物车总金额和总数量
		err = s.updateCartSummary(ctx, cartItem.CartId)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &model.MoveToFavoritesOutput{
		Success:    true,
		FavoriteId: cartItem.ProductId,
		Message:    "商品已从购物车移除",
	}, nil
}

// BatchUpdate 批量更新购物车
func (s *sCart) BatchUpdate(ctx context.Context, in *model.BatchUpdateCartInput) (*model.BatchUpdateCartOutput, error) {
	if len(in.Items) == 0 {
		return &model.BatchUpdateCartOutput{
			Success:      false,
			UpdatedItems: []model.BatchUpdateCartResultRes{},
			FailedItems:  []model.BatchUpdateCartResultRes{},
			Message:      "没有需要更新的商品",
		}, nil
	}

	// 初始化结果
	updatedItems := make([]model.BatchUpdateCartResultRes, 0)
	failedItems := make([]model.BatchUpdateCartResultRes, 0)

	// 使用事务处理批量更新
	err := dao.Cart.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, item := range in.Items {
			// 检查购物车商品是否存在
			var cartItem *entity.CartItem
			err := dao.CartItem.Ctx(ctx).
				Where(do.CartItem{
					Id: item.Id,
				}).
				Scan(&cartItem)
			if err != nil {
				failedItems = append(failedItems, model.BatchUpdateCartResultRes{
					Id:      item.Id,
					Success: false,
					Message: fmt.Sprintf("查询购物车商品失败: %v", err),
				})
				continue
			}

			if cartItem == nil {
				failedItems = append(failedItems, model.BatchUpdateCartResultRes{
					Id:      item.Id,
					Success: false,
					Message: "购物车商品不存在",
				})
				continue
			}

			// 验证用户权限
			cart, err := s.getCartById(ctx, cartItem.CartId)
			if err != nil {
				failedItems = append(failedItems, model.BatchUpdateCartResultRes{
					Id:      item.Id,
					Success: false,
					Message: fmt.Sprintf("查询购物车失败: %v", err),
				})
				continue
			}
			if cart.UserId != in.UserId {
				failedItems = append(failedItems, model.BatchUpdateCartResultRes{
					Id:      item.Id,
					Success: false,
					Message: "无权限操作此购物车商品",
				})
				continue
			}

			// 构建更新数据
			updateData := do.CartItem{
				UpdatedAt: time.Now(),
			}

			// 处理数量更新
			if item.Quantity != nil {
				quantity := *item.Quantity

				// 检查库存
				if cartItem.SkuId != 0 {
					sku, err := s.checkSkuAvailable(ctx, cartItem.SkuId)
					if err != nil {
						failedItems = append(failedItems, model.BatchUpdateCartResultRes{
							Id:      item.Id,
							Success: false,
							Message: fmt.Sprintf("检查SKU失败: %v", err),
						})
						continue
					}
					if sku.StockQuantity < quantity {
						failedItems = append(failedItems, model.BatchUpdateCartResultRes{
							Id:      item.Id,
							Success: false,
							Message: "SKU库存不足",
						})
						continue
					}
				} else {
					product, err := s.checkProductAvailable(ctx, cartItem.ProductId)
					if err != nil {
						failedItems = append(failedItems, model.BatchUpdateCartResultRes{
							Id:      item.Id,
							Success: false,
							Message: fmt.Sprintf("检查商品失败: %v", err),
						})
						continue
					}
					if product.StockQuantity < quantity {
						failedItems = append(failedItems, model.BatchUpdateCartResultRes{
							Id:      item.Id,
							Success: false,
							Message: "商品库存不足",
						})
						continue
					}
				}

				// 更新数量和小计
				unitPrice := cartItem.UnitPrice
				updateData.Quantity = quantity
				updateData.TotalPrice = unitPrice * float64(quantity)
			}

			// 执行更新
			_, err = dao.CartItem.Ctx(ctx).
				Where(dao.CartItem.Columns().Id, item.Id).
				Data(updateData).
				Update()

			if err != nil {
				failedItems = append(failedItems, model.BatchUpdateCartResultRes{
					Id:      item.Id,
					Success: false,
					Message: fmt.Sprintf("更新失败: %v", err),
				})
				continue
			}

			// 记录成功更新
			updatedItems = append(updatedItems, model.BatchUpdateCartResultRes{
				Id:      item.Id,
				Success: true,
				Message: "更新成功",
			})
		}

		// 更新购物车总金额和总数量
		// 获取用户购物车
		userCart, err := s.getUserCart(ctx, in.UserId)
		if err != nil {
			return err
		}
		if userCart != nil {
			err = s.updateCartSummary(ctx, userCart.Id)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, errcode.New(ctx, errcode.CartUpdateFailed, err)
	}

	// 判断整体是否成功
	success := len(failedItems) == 0
	message := fmt.Sprintf("批量更新完成，成功：%d，失败：%d", len(updatedItems), len(failedItems))

	return &model.BatchUpdateCartOutput{
		Success:      success,
		UpdatedItems: updatedItems,
		FailedItems:  failedItems,
		Message:      message,
	}, nil
}

// Statistics 购物车统计
func (s *sCart) Statistics(ctx context.Context, in *model.CartStatisticsInput) (*model.CartStatisticsOutput, error) {
	// 获取用户购物车
	cart, err := s.getUserCart(ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		return &model.CartStatisticsOutput{
			TotalItems:     0,
			TotalQuantity:  0,
			TotalAmount:    0.0,
			ValidItems:     0,
			ValidAmount:    0.0,
			InvalidItems:   0,
			SelectedItems:  0,
			SelectedAmount: 0.0,
			PhysicalItems:  0,
			DigitalItems:   0,
			VirtualItems:   0,
			LastUpdated:    time.Now().Format("2006-01-02 15:04:05"),
		}, nil
	}

	// 查询购物车商品
	var cartItems []*entity.CartItem
	err = dao.CartItem.Ctx(ctx).
		Where(do.CartItem{
			CartId: cart.Id,
		}).
		Scan(&cartItems)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartListFailed, err)
	}

	// 初始化统计变量
	totalItems := 0
	totalQuantity := 0
	totalAmount := 0.0
	validItems := 0
	validAmount := 0.0
	invalidItems := 0
	selectedItems := 0
	selectedAmount := 0.0
	physicalItems := 0
	digitalItems := 0
	virtualItems := 0

	// 遍历购物车商品进行统计
	for _, cartItem := range cartItems {
		totalItems++
		totalQuantity += cartItem.Quantity
		totalAmount += cartItem.TotalPrice

		// 检查商品有效性
		productInfo := s.getProductInfo(ctx, cartItem.ProductId)
		var skuInfo *model.SkuInfo = nil
		if cartItem.SkuId != 0 {
			skuInfo = s.getSkuInfo(ctx, cartItem.SkuId)
		}

		isValid, _ := s.checkItemValidity(ctx, cartItem, productInfo, skuInfo)

		if isValid {
			validItems++
			validAmount += cartItem.TotalPrice
		} else {
			invalidItems++
		}

		// 默认所有商品都是选中的，实际项目中可扩展CartItem表来支持Selected字段
		selectedItems++
		selectedAmount += cartItem.TotalPrice

		// 按商品类型分类统计
		// 实际项目中可查询Product表的BusinessType字段进行分类
		physicalItems++
	}

	return &model.CartStatisticsOutput{
		TotalItems:     totalItems,
		TotalQuantity:  totalQuantity,
		TotalAmount:    totalAmount,
		ValidItems:     validItems,
		ValidAmount:    validAmount,
		InvalidItems:   invalidItems,
		SelectedItems:  selectedItems,
		SelectedAmount: selectedAmount,
		PhysicalItems:  physicalItems,
		DigitalItems:   digitalItems,
		VirtualItems:   virtualItems,
		LastUpdated:    cart.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// Calculate 购物车金额计算
func (s *sCart) Calculate(ctx context.Context, in *model.CartCalculateInput) (*model.CartCalculateOutput, error) {
	// 获取用户购物车
	cart, err := s.getUserCart(ctx, in.UserId)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartListFailed, err)
	}

	// 获取购物车商品
	var cartItems []*entity.CartItem
	err = dao.CartItem.Ctx(ctx).
		Where(do.CartItem{CartId: cart.Id}).
		Scan(&cartItems)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartListFailed, err)
	}

	// 过滤指定商品
	var filteredItems []*entity.CartItem
	if len(in.ItemIds) > 0 {
		itemIdMap := make(map[uint64]bool)
		for _, itemId := range in.ItemIds {
			itemIdMap[itemId] = true
		}
		for _, item := range cartItems {
			if itemIdMap[item.Id] {
				filteredItems = append(filteredItems, item)
			}
		}
	} else {
		filteredItems = cartItems
	}

	// 初始化计算结果
	var calculateItems []model.CalculateItemOutput
	subtotal := 0.0
	validItems := 0

	// 遍历商品进行计算
	for _, cartItem := range filteredItems {
		// 获取商品信息
		product, err := s.checkProductAvailable(ctx, cartItem.ProductId)
		if err != nil {
			// 商品无效，跳过
			calculateItems = append(calculateItems, model.CalculateItemOutput{
				Id:             cartItem.Id,
				ProductId:      cartItem.ProductId,
				ProductName:    "商品不存在",
				ProductImage:   "",
				Quantity:       cartItem.Quantity,
				UnitPrice:      0.0,
				OriginalPrice:  0.0,
				TotalPrice:     0.0,
				DiscountAmount: 0.0,
				FinalPrice:     0.0,
				IsValid:        false,
				InvalidReason:  "商品不存在或已下架",
			})
			continue
		}

		// 获取SKU信息（如果有）
		var sku *entity.ProductSku
		unitPrice := product.Price
		originalPrice := product.OriginalPrice
		productImage := "" // 从Images字段解析第一个图片

		if cartItem.SkuId != 0 {
			sku, err = s.checkSkuAvailable(ctx, cartItem.SkuId)
			if err != nil {
				// SKU无效，使用商品默认价格
				sku = nil
			} else {
				unitPrice = sku.Price
				originalPrice = sku.OriginalPrice
				productImage = sku.ImageUrl
			}
		}

		totalPrice := float64(cartItem.Quantity) * unitPrice
		discountAmount := float64(cartItem.Quantity) * (originalPrice - unitPrice)
		finalPrice := totalPrice

		subtotal += finalPrice
		validItems++

		calculateItems = append(calculateItems, model.CalculateItemOutput{
			Id:             cartItem.Id,
			ProductId:      cartItem.ProductId,
			ProductName:    product.Name,
			ProductImage:   productImage,
			Quantity:       cartItem.Quantity,
			UnitPrice:      unitPrice,
			OriginalPrice:  originalPrice,
			TotalPrice:     totalPrice,
			DiscountAmount: discountAmount,
			FinalPrice:     finalPrice,
			IsValid:        true,
			InvalidReason:  "",
		})
	}

	// 优惠券折扣计算
	couponDiscount := 0.0
	// 优惠券折扣功能将在后续版本中实现，当前版本暂不支持
	// if in.CouponCode != "" {
	//     couponDiscount = s.calculateCouponDiscount(ctx, in.CouponCode, subtotal)
	// }

	// 运费计算（固定费率）
	shippingFee := 0.0
	// 运费计算功能将在后续版本中实现，当前版本暂免运费
	// if in.ShippingInfo != nil {
	//     shippingFee = s.calculateShippingFee(ctx, in.ShippingInfo)
	// }
	freeShippingAmount := 99.0 // 免运费门槛
	freeShipping := subtotal >= freeShippingAmount

	if !freeShipping {
		shippingFee = 10.0 // 固定运费10元
	}

	// 计算总金额
	totalAmount := subtotal - couponDiscount + shippingFee
	savedAmount := couponDiscount

	return &model.CartCalculateOutput{
		Items:              calculateItems,
		Subtotal:           subtotal,
		DiscountAmount:     couponDiscount,
		CouponDiscount:     couponDiscount,
		ShippingFee:        shippingFee,
		TotalAmount:        totalAmount,
		SavedAmount:        savedAmount,
		FreeShipping:       freeShipping,
		FreeShippingAmount: freeShippingAmount,
	}, nil
}

// Merge 合并购物车
func (s *sCart) Merge(ctx context.Context, in *model.CartMergeInput) (*model.CartMergeOutput, error) {
	var result *model.CartMergeOutput
	err := dao.Cart.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取用户购物车
		cart, err := s.getUserCart(ctx, in.UserId)
		if err != nil {
			return errcode.New(ctx, errcode.CartListFailed, err)
		}

		// 获取现有购物车商品
		var existingItems []*entity.CartItem
		err = dao.CartItem.Ctx(ctx).
			Where(do.CartItem{CartId: cart.Id}).
			Scan(&existingItems)
		if err != nil {
			return errcode.New(ctx, errcode.CartListFailed, err)
		}

		// 创建现有商品映射
		existingMap := make(map[string]*entity.CartItem)
		for _, item := range existingItems {
			key := fmt.Sprintf("%d_%d", item.ProductId, item.SkuId)
			existingMap[key] = item
		}

		var addedItems []uint64
		var updatedItems []uint64
		var failedItems []uint64

		// 处理游客购物车商品
		for _, guestItem := range in.GuestItems {
			key := fmt.Sprintf("%d_%d", guestItem.ProductId, func() uint64 {
				if guestItem.SkuId != nil {
					return *guestItem.SkuId
				}
				return 0
			}())

			if existingItem, exists := existingMap[key]; exists {
				// 更新现有商品数量
				newQuantity := existingItem.Quantity + guestItem.Quantity
				_, err = dao.CartItem.Ctx(ctx).
					Where(do.CartItem{Id: existingItem.Id}).
					Data(do.CartItem{
						Quantity:  newQuantity,
						UnitPrice: guestItem.UnitPrice,
						UpdatedAt: time.Now(),
					}).
					Update()
				if err != nil {
					failedItems = append(failedItems, guestItem.ProductId)
					continue
				}
				updatedItems = append(updatedItems, existingItem.Id)
			} else {
				// 添加新商品
				cartItemData := &do.CartItem{
					CartId:     cart.Id,
					ProductId:  guestItem.ProductId,
					Quantity:   guestItem.Quantity,
					UnitPrice:  guestItem.UnitPrice,
					TotalPrice: float64(guestItem.Quantity) * guestItem.UnitPrice,
				}

				if guestItem.SkuId != nil {
					cartItemData.SkuId = *guestItem.SkuId
				}

				_, err = dao.CartItem.Ctx(ctx).Data(cartItemData).Insert()
				if err != nil {
					failedItems = append(failedItems, guestItem.ProductId)
					continue
				}
				// 记录成功添加的商品ID
				addedItems = append(addedItems, guestItem.ProductId)
			}
		}

		// 更新购物车总金额和总数量
		err = s.updateCartSummary(ctx, cart.Id)
		if err != nil {
			return errcode.New(ctx, errcode.CartUpdateFailed, err)
		}

		// 获取合并后的购物车列表
		cartList, err := s.List(ctx, &model.CartListInput{UserId: in.UserId})
		if err != nil {
			return errcode.New(ctx, errcode.CartListFailed, err)
		}

		success := len(failedItems) == 0
		message := "合并完成"
		if len(failedItems) > 0 {
			message = fmt.Sprintf("合并完成，%d个商品失败", len(failedItems))
		}

		result = &model.CartMergeOutput{
			Success:      success,
			AddedItems:   addedItems,
			UpdatedItems: updatedItems,
			FailedItems:  failedItems,
			TotalItems:   len(cartList.Items),
			Message:      message,
			Cart:         cartList,
		}
		return nil
	})
	return result, err
}
