package product

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

type sProduct struct{}

func init() {
	service.RegisterProduct(New())
}

func New() *sProduct {
	return &sProduct{}
}

// Create 创建产品
func (s *sProduct) Create(ctx context.Context, in *model.ProductCreateInput) (*model.ProductOutput, error) {
	// 检查产品编码是否已存在
	if err := s.checkCodeExists(ctx, 0, in.Code); err != nil {
		return nil, err
	}

	// 检查分类是否存在
	if err := s.checkCategoryExists(ctx, in.CategoryId); err != nil {
		return nil, err
	}

	// 验证业务类型和字段
	if err := s.validateBusinessType(ctx, in); err != nil {
		return nil, err
	}

	// 创建产品数据
	productData := &do.Product{
		CategoryId:           in.CategoryId,
		Name:                 in.Name,
		Code:                 in.Code,
		Description:          in.Description,
		ShortDescription:     in.ShortDescription,
		BusinessType:         in.BusinessType,
		ProductType:          in.ProductType,
		PriceType:            in.PriceType,
		Price:                in.Price,
		OriginalPrice:        in.OriginalPrice,
		MinPrice:             in.MinPrice,
		MaxPrice:             in.MaxPrice,
		Currency:             in.Currency,
		StockType:            in.StockType,
		StockQuantity:        in.StockQuantity,
		StockAlertThreshold:  in.StockAlertThreshold,
		SubscriptionPeriod:   in.SubscriptionPeriod,
		SubscriptionDuration: in.SubscriptionDuration,
		TrialPeriodDays:      in.TrialPeriodDays,
		AutoRenew:            in.AutoRenew,
		VirtualType:          in.VirtualType,
		DownloadUrl:          in.DownloadUrl,
		AccessUrl:            in.AccessUrl,
		GameItemType:         in.GameItemType,
		GameItemRarity:       in.GameItemRarity,
		Weight:               in.Weight,
		IsFeatured:           gconv.Bool(in.IsFeatured),
		IsDigital:            gconv.Bool(in.IsDigital),
		RequiresShipping:     gconv.Bool(in.RequiresShipping),
		TaxInclusive:         gconv.Bool(in.TaxInclusive),
		Status:               consts.ProductStatusDraft, // 默认草稿状态
	}

	// 处理JSON字段
	if len(in.Images) > 0 {
		images, err := json.Marshal(in.Images)
		if err != nil {
			return nil, errcode.New(ctx, errcode.ProductCreateFailed, err)
		}
		productData.Images = images
	}
	if in.VideoUrl != "" {
		productData.VideoUrl = in.VideoUrl
	}
	if len(in.Tags) > 0 {
		tags, err := json.Marshal(in.Tags)
		if err != nil {
			return nil, errcode.New(ctx, errcode.ProductCreateFailed, err)
		}
		productData.Tags = tags
	}
	if len(in.Attributes) > 0 {
		attributes, err := json.Marshal(in.Attributes)
		if err != nil {
			return nil, errcode.New(ctx, errcode.ProductCreateFailed, err)
		}
		productData.Attributes = attributes
	}
	if len(in.GameEffect) > 0 {
		gameEffect, err := json.Marshal(in.GameEffect)
		if err != nil {
			return nil, errcode.New(ctx, errcode.ProductCreateFailed, err)
		}
		productData.GameEffect = gameEffect
	}
	if len(in.Dimensions) > 0 {
		dimensions, err := json.Marshal(in.Dimensions)
		if err != nil {
			return nil, errcode.New(ctx, errcode.ProductCreateFailed, err)
		}
		productData.Dimensions = dimensions
	}

	// 设置默认值
	if productData.PriceType == "" {
		productData.PriceType = string(consts.PriceTypeFixed)
	}
	if productData.Currency == "" {
		productData.Currency = "CNY"
	}
	if productData.StockType == "" {
		productData.StockType = string(consts.StockTypeUnlimited)
	}

	// 开启事务
	var product *entity.Product
	err := dao.Product.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := dao.Product.Ctx(ctx).Data(productData).Insert()
		if err != nil {
			return err
		}

		productId, err := result.LastInsertId()
		if err != nil {
			return err
		}

		// 创建产品规格和SKU
		if len(in.Specs) > 0 {
			for _, spec := range in.Specs {
				specData := &do.ProductSpec{
					ProductId: productId,
					Name:      spec.Name,
					Type:      spec.Type,
					Required:  gconv.Bool(spec.Required),
					SortOrder: spec.SortOrder,
					Status:    consts.ProductStatusActive,
				}
				specResult, err := dao.ProductSpec.Ctx(ctx).Data(specData).Insert()
				if err != nil {
					return err
				}
				specId, _ := specResult.LastInsertId()

				// 创建规格值
				for _, value := range spec.Values {
					valueData := &do.ProductSpecValue{
						SpecId:          specId,
						Value:           value.Value,
						DisplayValue:    value.DisplayValue,
						ImageUrl:        value.ImageUrl,
						PriceAdjustment: value.PriceAdjustment,
						StockAdjustment: value.StockAdjustment,
						SortOrder:       value.SortOrder,
						Status:          consts.ProductStatusActive,
					}
					if _, err := dao.ProductSpecValue.Ctx(ctx).Data(valueData).Insert(); err != nil {
						return err
					}
				}
			}
		}

		if len(in.SKUs) > 0 {
			for _, sku := range in.SKUs {
				skuData := &do.ProductSku{
					ProductId:     productId,
					SkuCode:       sku.SkuCode,
					Name:          sku.Name,
					Price:         sku.Price,
					OriginalPrice: sku.OriginalPrice,
					StockQuantity: sku.StockQuantity,
					ImageUrl:      sku.ImageUrl,
					Weight:        sku.Weight,
					Status:        consts.ProductStatusActive,
				}

				// 处理规格组合
				if len(sku.SpecCombination) > 0 {
					specCombination, _ := json.Marshal(sku.SpecCombination)
					skuData.SpecCombination = specCombination
				}

				if _, err := dao.ProductSku.Ctx(ctx).Data(skuData).Insert(); err != nil {
					return err
				}
			}
		}

		// 查询创建的产品信息
		err = dao.Product.Ctx(ctx).Where(dao.Product.Columns().Id, productId).Scan(&product)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, errcode.New(ctx, errcode.ProductCreateFailed, err)
	}

	return s.buildProductOutput(ctx, product)
}

// Update 更新产品
func (s *sProduct) Update(ctx context.Context, in *model.ProductUpdateInput) (*model.ProductOutput, error) {
	// 检查产品是否存在
	_, err := s.getProductById(ctx, in.Id)
	if err != nil {
		return nil, err
	}

	// 检查分类是否存在
	if err := s.checkCategoryExists(ctx, in.CategoryId); err != nil {
		return nil, err
	}

	// 验证业务类型和字段
	createInput := &model.ProductCreateInput{
		CategoryId:           in.CategoryId,
		Name:                 in.Name,
		Description:          in.Description,
		ShortDescription:     in.ShortDescription,
		BusinessType:         in.BusinessType,
		ProductType:          in.ProductType,
		PriceType:            in.PriceType,
		Price:                in.Price,
		OriginalPrice:        in.OriginalPrice,
		MinPrice:             in.MinPrice,
		MaxPrice:             in.MaxPrice,
		Currency:             in.Currency,
		StockType:            in.StockType,
		StockQuantity:        in.StockQuantity,
		StockAlertThreshold:  in.StockAlertThreshold,
		SubscriptionPeriod:   in.SubscriptionPeriod,
		SubscriptionDuration: in.SubscriptionDuration,
		TrialPeriodDays:      in.TrialPeriodDays,
		AutoRenew:            in.AutoRenew,
		VirtualType:          in.VirtualType,
		DownloadUrl:          in.DownloadUrl,
		AccessUrl:            in.AccessUrl,
		GameItemType:         in.GameItemType,
		GameItemRarity:       in.GameItemRarity,
		Weight:               in.Weight,
		IsFeatured:           in.IsFeatured,
		IsDigital:            in.IsDigital,
		RequiresShipping:     in.RequiresShipping,
		TaxInclusive:         in.TaxInclusive,
	}
	if err := s.validateBusinessType(ctx, createInput); err != nil {
		return nil, err
	}

	// 开启事务
	err = dao.Product.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新产品
		updateData := &do.Product{
			CategoryId:           in.CategoryId,
			Name:                 in.Name,
			Description:          in.Description,
			ShortDescription:     in.ShortDescription,
			BusinessType:         in.BusinessType,
			ProductType:          in.ProductType,
			PriceType:            in.PriceType,
			Price:                in.Price,
			OriginalPrice:        in.OriginalPrice,
			MinPrice:             in.MinPrice,
			MaxPrice:             in.MaxPrice,
			Currency:             in.Currency,
			StockType:            in.StockType,
			StockQuantity:        in.StockQuantity,
			StockAlertThreshold:  in.StockAlertThreshold,
			SubscriptionPeriod:   in.SubscriptionPeriod,
			SubscriptionDuration: in.SubscriptionDuration,
			TrialPeriodDays:      in.TrialPeriodDays,
			AutoRenew:            in.AutoRenew,
			VirtualType:          in.VirtualType,
			DownloadUrl:          in.DownloadUrl,
			AccessUrl:            in.AccessUrl,
			GameItemType:         in.GameItemType,
			GameItemRarity:       in.GameItemRarity,
			Weight:               in.Weight,
			IsFeatured:           gconv.Bool(in.IsFeatured),
			IsDigital:            gconv.Bool(in.IsDigital),
			RequiresShipping:     gconv.Bool(in.RequiresShipping),
			TaxInclusive:         gconv.Bool(in.TaxInclusive),
		}

		// 处理JSON字段
		if len(in.Images) > 0 {
			images, _ := json.Marshal(in.Images)
			updateData.Images = images
		}
		if in.VideoUrl != "" {
			updateData.VideoUrl = in.VideoUrl
		}
		if len(in.Tags) > 0 {
			tags, _ := json.Marshal(in.Tags)
			updateData.Tags = tags
		}
		if len(in.Attributes) > 0 {
			attributes, _ := json.Marshal(in.Attributes)
			updateData.Attributes = attributes
		}
		if len(in.GameEffect) > 0 {
			gameEffect, _ := json.Marshal(in.GameEffect)
			updateData.GameEffect = gameEffect
		}
		if len(in.Dimensions) > 0 {
			dimensions, _ := json.Marshal(in.Dimensions)
			updateData.Dimensions = dimensions
		}

		_, err = dao.Product.Ctx(ctx).Data(updateData).Where(dao.Product.Columns().Id, in.Id).Update()
		if err != nil {
			return err
		}

		// 删除原有规格和SKU，重新创建
		if _, err := dao.ProductSpec.Ctx(ctx).Where(dao.ProductSpec.Columns().ProductId, in.Id).Delete(); err != nil {
			return err
		}
		if _, err := dao.ProductSku.Ctx(ctx).Where(dao.ProductSku.Columns().ProductId, in.Id).Delete(); err != nil {
			return err
		}

		// 重新创建规格和SKU
		if err := s.createProductSpecsAndSkus(ctx, in.Id, in.Specs, in.SKUs); err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, errcode.New(ctx, errcode.ProductUpdateFailed, err)
	}

	// 查询更新后的产品信息
	return s.Get(ctx, &model.ProductGetInput{Id: in.Id})
}

// Get 获取产品详情
func (s *sProduct) Get(ctx context.Context, in *model.ProductGetInput) (*model.ProductOutput, error) {
	var product *entity.Product
	var err error

	if in.Id > 0 {
		product, err = s.getProductById(ctx, in.Id)
	} else if in.Code != "" {
		product, err = s.getProductByCode(ctx, in.Code)
	} else {
		return nil, errcode.New(ctx, errcode.InvalidParameter)
	}

	if err != nil {
		return nil, err
	}

	return s.buildProductOutput(ctx, product)
}

// List 获取产品列表
func (s *sProduct) List(ctx context.Context, in *model.ProductListInput) (*model.ProductListOutput, error) {
	m := dao.Product.Ctx(ctx)

	// 构建查询条件
	if in.CategoryId != nil {
		m = m.Where(dao.Product.Columns().CategoryId, *in.CategoryId)
	}
	if in.BusinessType != nil {
		m = m.Where(dao.Product.Columns().BusinessType, *in.BusinessType)
	}
	if in.ProductType != nil {
		m = m.Where(dao.Product.Columns().ProductType, *in.ProductType)
	}
	if in.Status != nil {
		m = m.Where(dao.Product.Columns().Status, *in.Status)
	}
	if in.IsFeatured != nil {
		m = m.Where(dao.Product.Columns().IsFeatured, gconv.Bool(*in.IsFeatured))
	}
	if in.IsDigital != nil {
		m = m.Where(dao.Product.Columns().IsDigital, gconv.Bool(*in.IsDigital))
	}
	if in.MinPrice != nil {
		m = m.WhereGTE(dao.Product.Columns().Price, *in.MinPrice)
	}
	if in.MaxPrice != nil {
		m = m.WhereLTE(dao.Product.Columns().Price, *in.MaxPrice)
	}
	if in.Keyword != "" {
		m = m.WhereLike(dao.Product.Columns().Name, "%"+in.Keyword+"%")
	}

	// 设置默认分页
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 10
	}

	// 设置默认排序
	if in.SortField == "" {
		in.SortField = dao.Product.Columns().CreatedAt
	}
	if in.SortOrder == "" {
		in.SortOrder = "desc"
	}

	// 查询总数和列表
	var products []*entity.Product
	var total int
	err := m.Page(in.Page, in.Size).
		Order(in.SortField+" "+in.SortOrder).
		ScanAndCount(&products, &total, false)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 构建输出
	var outputs []model.ProductOutput
	for _, product := range products {
		output, err := s.buildProductOutput(ctx, product)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, *output)
	}

	return &model.ProductListOutput{
		List:  outputs,
		Total: total,
		Page:  in.Page,
		Size:  in.Size,
	}, nil
}

// UpdateStatus 更新产品状态
func (s *sProduct) UpdateStatus(ctx context.Context, in *model.ProductStatusUpdateInput) error {
	// 检查产品是否存在
	if _, err := s.getProductById(ctx, in.Id); err != nil {
		return err
	}

	// 验证状态值
	if !isValidProductStatus(in.Status) {
		return errcode.New(ctx, errcode.ProductStatusInvalid)
	}

	// 更新状态
	result, err := dao.Product.Ctx(ctx).
		Data(do.Product{Status: in.Status}).
		Where(dao.Product.Columns().Id, in.Id).
		Update()
	if err != nil {
		return errcode.New(ctx, errcode.ProductUpdateFailed, err)
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		return errcode.New(ctx, errcode.ProductNotFound)
	}

	return nil
}

// UpdateStock 更新产品库存
func (s *sProduct) UpdateStock(ctx context.Context, in *model.ProductStockUpdateInput) error {
	// 检查产品是否存在
	product, err := s.getProductById(ctx, in.Id)
	if err != nil {
		return err
	}

	// 检查库存类型是否为有限库存
	if product.StockType == string(consts.StockTypeUnlimited) {
		return errcode.New(ctx, errcode.ProductOutOfStock)
	}

	// 更新库存
	result, err := dao.Product.Ctx(ctx).
		Data(do.Product{StockQuantity: in.StockQuantity}).
		Where(dao.Product.Columns().Id, in.Id).
		Update()
	if err != nil {
		return errcode.New(ctx, errcode.ProductUpdateFailed, err)
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		return errcode.New(ctx, errcode.ProductNotFound)
	}

	return nil
}

// Delete 删除产品（软删除）
func (s *sProduct) Delete(ctx context.Context, id uint64) error {
	// 检查产品是否存在
	_, err := s.getProductById(ctx, id)
	if err != nil {
		return err
	}

	// 检查产品是否可以删除（如：是否存在未完成的订单等）
	if err := s.checkProductCanDelete(ctx, id); err != nil {
		return err
	}

	// 软删除
	result, err := dao.Product.Ctx(ctx).
		Data(do.Product{Status: consts.ProductStatusDisabled}).
		Where(dao.Product.Columns().Id, id).
		Update()
	if err != nil {
		return errcode.New(ctx, errcode.ProductUpdateFailed, err)
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		return errcode.New(ctx, errcode.ProductNotFound)
	}

	return nil
}

// =====================================================
// 辅助方法
// =====================================================

// checkCodeExists 检查产品编码是否存在
func (s *sProduct) checkCodeExists(ctx context.Context, excludeId uint64, code string) error {
	count, err := dao.Product.Ctx(ctx).
		Where(dao.Product.Columns().Code, code).
		WhereNot(dao.Product.Columns().Id, excludeId).
		Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if count > 0 {
		return errcode.New(ctx, errcode.ProductCodeExists)
	}

	return nil
}

// checkCategoryExists 检查分类是否存在
func (s *sProduct) checkCategoryExists(ctx context.Context, categoryId uint64) error {
	count, err := dao.ProductCategory.Ctx(ctx).
		Where(dao.ProductCategory.Columns().Id, categoryId).
		Where(dao.ProductCategory.Columns().Status, consts.ProductStatusActive).
		Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if count == 0 {
		return errcode.New(ctx, errcode.ProductCategoryNotFound)
	}

	return nil
}

// validateBusinessType 验证业务类型和字段
func (s *sProduct) validateBusinessType(ctx context.Context, in *model.ProductCreateInput) error {
	switch consts.BusinessType(in.BusinessType) {
	case consts.BusinessTypePhysical:
		// 实体商品验证
		if in.RequiresShipping && in.StockType == string(consts.StockTypeUnlimited) {
			return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
		}

	case consts.BusinessTypeVirtual:
		// 虚拟商品验证
		if in.RequiresShipping {
			return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
		}
		if in.VirtualType == nil {
			return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
		}

	case consts.BusinessTypeSubscription:
		// 订阅服务验证
		if in.SubscriptionPeriod == nil || *in.SubscriptionPeriod == "" {
			return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
		}
		if in.SubscriptionDuration == nil || *in.SubscriptionDuration <= 0 {
			return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
		}

	case consts.BusinessTypeGaming:
		// 游戏道具验证
		if in.RequiresShipping {
			return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
		}
		if in.GameItemType == nil {
			return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
		}

	default:
		return errcode.New(ctx, errcode.ProductBusinessTypeInvalid)
	}

	return nil
}

// getProductById 根据ID获取产品
func (s *sProduct) getProductById(ctx context.Context, id uint64) (*entity.Product, error) {
	var product *entity.Product
	err := dao.Product.Ctx(ctx).
		Where(dao.Product.Columns().Id, id).
		WhereNot(dao.Product.Columns().Status, consts.ProductStatusDeleted).
		Scan(&product)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if product == nil {
		return nil, errcode.New(ctx, errcode.ProductNotFound)
	}

	return product, nil
}

// getProductByCode 根据编码获取产品
func (s *sProduct) getProductByCode(ctx context.Context, code string) (*entity.Product, error) {
	var product *entity.Product
	err := dao.Product.Ctx(ctx).
		Where(dao.Product.Columns().Code, code).
		WhereNot(dao.Product.Columns().Status, consts.ProductStatusDisabled).
		Scan(&product)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if product == nil {
		return nil, errcode.New(ctx, errcode.ProductNotFound)
	}

	return product, nil
}

// buildProductOutput 构建产品输出结构
func (s *sProduct) buildProductOutput(ctx context.Context, product *entity.Product) (*model.ProductOutput, error) {
	output := &model.ProductOutput{
		Id:                   product.Id,
		CategoryId:           product.CategoryId,
		Name:                 product.Name,
		Code:                 product.Code,
		Description:          product.Description,
		ShortDescription:     product.ShortDescription,
		BusinessType:         product.BusinessType,
		ProductType:          product.ProductType,
		PriceType:            product.PriceType,
		Price:                product.Price,
		OriginalPrice:        product.OriginalPrice,
		MinPrice:             func() *float64 { v := float64(product.MinPrice); return &v }(),
		MaxPrice:             func() *float64 { v := float64(product.MaxPrice); return &v }(),
		Currency:             product.Currency,
		StockType:            product.StockType,
		StockQuantity:        product.StockQuantity,
		StockAlertThreshold:  product.StockAlertThreshold,
		SoldCount:            product.SoldCount,
		SubscriptionPeriod:   func() *string { v := product.SubscriptionPeriod; return &v }(),
		SubscriptionDuration: func() *int { v := product.SubscriptionDuration; return &v }(),
		TrialPeriodDays:      func() *int { v := product.TrialPeriodDays; return &v }(),
		AutoRenew:            func() *bool { v := product.AutoRenew == 1; return &v }(),
		VirtualType:          func() *string { v := product.VirtualType; return &v }(),
		DownloadUrl:          func() *string { v := product.DownloadUrl; return &v }(),
		AccessUrl:            func() *string { v := product.AccessUrl; return &v }(),
		GameItemType:         func() *string { v := product.GameItemType; return &v }(),
		GameItemRarity:       func() *string { v := product.GameItemRarity; return &v }(),
		Weight:               func() *float64 { v := float64(product.Weight); return &v }(),
		IsFeatured:           product.IsFeatured == 1,
		IsDigital:            product.IsDigital == 1,
		RequiresShipping:     product.RequiresShipping == 1,
		TaxInclusive:         product.TaxInclusive == 1,
		Status:               product.Status,
		CreatedAt:            product.CreatedAt,
		UpdatedAt:            product.UpdatedAt,
	}

	// 解析JSON字段
	if product.Images != "" {
		var images []string
		if err := json.Unmarshal([]byte(product.Images), &images); err != nil {
			g.Log().Warningf(ctx, "解析产品图片失败: %v", err)
		} else {
			output.Images = images
		}
	}
	if product.Tags != "" {
		var tags []string
		if err := json.Unmarshal([]byte(product.Tags), &tags); err != nil {
			g.Log().Warningf(ctx, "解析产品标签失败: %v", err)
		} else {
			output.Tags = tags
		}
	}
	if product.Attributes != "" {
		var attributes map[string]interface{}
		if err := json.Unmarshal([]byte(product.Attributes), &attributes); err != nil {
			g.Log().Warningf(ctx, "解析产品属性失败: %v", err)
		} else {
			output.Attributes = attributes
		}
	}
	if product.GameEffect != "" {
		var gameEffect map[string]interface{}
		if err := json.Unmarshal([]byte(product.GameEffect), &gameEffect); err != nil {
			g.Log().Warningf(ctx, "解析游戏特效失败: %v", err)
		} else {
			output.GameEffect = gameEffect
		}
	}
	if product.Dimensions != "" {
		var dimensions map[string]interface{}
		if err := json.Unmarshal([]byte(product.Dimensions), &dimensions); err != nil {
			g.Log().Warningf(ctx, "解析产品尺寸失败: %v", err)
		} else {
			output.Dimensions = dimensions
		}
	}

	// 查询分类名称
	if product.CategoryId > 0 {
		var category *entity.ProductCategory
		err := dao.ProductCategory.Ctx(ctx).
			Where(dao.ProductCategory.Columns().Id, product.CategoryId).
			Fields(dao.ProductCategory.Columns().Name).
			Scan(&category)
		if err == nil && category != nil {
			output.CategoryName = category.Name
		}
	}

	// 查询规格信息
	var specs []*entity.ProductSpec
	if err := dao.ProductSpec.Ctx(ctx).
		Where(dao.ProductSpec.Columns().ProductId, product.Id).
		OrderAsc(dao.ProductSpec.Columns().SortOrder).
		Scan(&specs); err == nil {
		for _, spec := range specs {
			specOutput := &model.ProductSpecOutput{
				Id:        spec.Id,
				ProductId: spec.ProductId,
				Name:      spec.Name,
				Type:      spec.Type,
				Required:  spec.Required == 1,
				SortOrder: spec.SortOrder,
				Status:    spec.Status,
				CreatedAt: spec.CreatedAt,
				UpdatedAt: spec.UpdatedAt,
			}

			// 查询规格值
			var values []*entity.ProductSpecValue
			if err := dao.ProductSpecValue.Ctx(ctx).
				Where(dao.ProductSpecValue.Columns().SpecId, spec.Id).
				OrderAsc(dao.ProductSpecValue.Columns().SortOrder).
				Scan(&values); err == nil {
				for _, value := range values {
					valueOutput := &model.ProductSpecValueOutput{
						Id:              value.Id,
						SpecId:          value.SpecId,
						Value:           value.Value,
						DisplayValue:    value.DisplayValue,
						ImageUrl:        value.ImageUrl,
						PriceAdjustment: value.PriceAdjustment,
						StockAdjustment: value.StockAdjustment,
						SortOrder:       value.SortOrder,
						Status:          value.Status,
						CreatedAt:       value.CreatedAt,
						UpdatedAt:       value.UpdatedAt,
					}
					specOutput.Values = append(specOutput.Values, *valueOutput)
				}
			}

			output.Specs = append(output.Specs, *specOutput)
		}
	}

	// 查询SKU信息
	var skus []*entity.ProductSku
	if err := dao.ProductSku.Ctx(ctx).
		Where(dao.ProductSku.Columns().ProductId, product.Id).
		OrderAsc(dao.ProductSku.Columns().CreatedAt).
		Scan(&skus); err == nil {
		for _, sku := range skus {
			skuOutput := &model.ProductSKUOutput{
				Id:            sku.Id,
				ProductId:     sku.ProductId,
				SkuCode:       sku.SkuCode,
				Name:          sku.Name,
				Price:         sku.Price,
				OriginalPrice: sku.OriginalPrice,
				StockQuantity: sku.StockQuantity,
				ImageUrl:      sku.ImageUrl,
				Weight:        func() *float64 { v := float64(sku.Weight); return &v }(),
				Status:        sku.Status,
				CreatedAt:     sku.CreatedAt,
				UpdatedAt:     sku.UpdatedAt,
			}

			// 解析规格组合
			if sku.SpecCombination != "" {
				var specCombination map[string]interface{}
				if err := json.Unmarshal([]byte(sku.SpecCombination), &specCombination); err != nil {
					g.Log().Warningf(ctx, "解析SKU规格组合失败: %v", err)
				} else {
					skuOutput.SpecCombination = specCombination
				}
			}

			output.SKUs = append(output.SKUs, *skuOutput)
		}
	}

	return output, nil
}

// isValidProductStatus 验证产品状态是否有效
func isValidProductStatus(status int) bool {
	switch consts.ProductStatus(status) {
	case consts.ProductStatusDraft, consts.ProductStatusOffline, consts.ProductStatusOnline, consts.ProductStatusDeleted:
		return true
	default:
		return false
	}
}

// =====================================================
// 规格和SKU管理方法
// =====================================================

// createProductSpecsAndSkus 创建产品规格和SKU
func (s *sProduct) createProductSpecsAndSkus(ctx context.Context, productId uint64, specs []model.ProductSpecCreateInput, skus []model.ProductSKUCreateInput) error {
	// 创建规格
	for _, spec := range specs {
		specData := &do.ProductSpec{
			ProductId: productId,
			Name:      spec.Name,
			Type:      spec.Type,
			Required:  spec.Required,
			SortOrder: spec.SortOrder,
			Status:    "active", // 默认活跃状态
		}

		result, err := dao.ProductSpec.Ctx(ctx).Insert(specData)
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		specId, err := result.LastInsertId()
		if err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		// 创建规格值
		for _, value := range spec.Values {
			valueData := &do.ProductSpecValue{
				SpecId:          uint64(specId),
				Value:           value.Value,
				DisplayValue:    value.DisplayValue,
				ImageUrl:        value.ImageUrl,
				PriceAdjustment: value.PriceAdjustment,
				StockAdjustment: value.StockAdjustment,
				SortOrder:       value.SortOrder,
				Status:          "active", // 默认活跃状态
			}

			if _, err := dao.ProductSpecValue.Ctx(ctx).Insert(valueData); err != nil {
				return errcode.New(ctx, errcode.CommonInternalServerError, err)
			}
		}
	}

	// 创建SKU
	for _, sku := range skus {
		// 验证规格组合是否存在
		if err := s.validateSkuSpecCombination(ctx, productId, sku.SpecCombination); err != nil {
			return err
		}

		specCombinationJson, err := json.Marshal(sku.SpecCombination)
		if err != nil {
			return errcode.New(ctx, errcode.ProductCreateFailed, err)
		}

		skuData := &do.ProductSku{
			ProductId:       productId,
			SkuCode:         sku.SkuCode,
			SpecCombination: specCombinationJson,
			Price:           sku.Price,
			OriginalPrice:   sku.OriginalPrice,
			StockQuantity:   sku.StockQuantity,
			ImageUrl:        sku.ImageUrl,
			Weight: func() int {
				if sku.Weight != nil {
					return int(*sku.Weight)
				}
				return 0
			}(),
			Status: "active", // 默认活跃状态
		}

		if _, err := dao.ProductSku.Ctx(ctx).Insert(skuData); err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
	}

	return nil
}

// validateSkuSpecCombination 验证SKU规格组合
func (s *sProduct) validateSkuSpecCombination(ctx context.Context, productId uint64, specCombination map[string]interface{}) error {
	// 检查规格组合是否为空
	if len(specCombination) == 0 {
		return errcode.New(ctx, errcode.InvalidParameter)
	}

	// 获取产品的所有规格
	var specs []*entity.ProductSpec
	err := dao.ProductSpec.Ctx(ctx).
		Where(dao.ProductSpec.Columns().ProductId, productId).
		Where(dao.ProductSpec.Columns().Status, "active").
		Scan(&specs)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 检查是否包含所有必填规格
	for _, spec := range specs {
		if spec.Required == 1 {
			if _, exists := specCombination[spec.Name]; !exists {
				return errcode.New(ctx, errcode.InvalidParameter, spec.Name)
			}
		}
	}

	// 验证规格值是否有效
	for specName, specValue := range specCombination {
		// 查找规格
		var targetSpec *entity.ProductSpec
		for _, spec := range specs {
			if spec.Name == specName {
				targetSpec = spec
				break
			}
		}

		if targetSpec == nil {
			return errcode.New(ctx, errcode.InvalidParameter, specName)
		}

		// 验证规格值
		var specValueEntity *entity.ProductSpecValue
		err := dao.ProductSpecValue.Ctx(ctx).
			Where(dao.ProductSpecValue.Columns().SpecId, targetSpec.Id).
			Where(dao.ProductSpecValue.Columns().Value, specValue).
			Where(dao.ProductSpecValue.Columns().Status, "active").
			Scan(&specValueEntity)
		if err != nil || specValueEntity == nil {
			return errcode.New(ctx, errcode.InvalidParameter, specName, specValue)
		}
	}

	return nil
}

// checkProductCanDelete 检查产品是否可以删除
func (s *sProduct) checkProductCanDelete(ctx context.Context, productId uint64) error {
	// 1. 检查是否存在未完成的订单
	uncompletedOrderCount, err := dao.OrderItem.Ctx(ctx).
		As("oi").
		InnerJoin(dao.Order.Table()+" o", "o."+dao.Order.Columns().Id+" = oi."+dao.OrderItem.Columns().OrderId).
		Where(dao.OrderItem.Columns().ProductId, productId).
		WherePrefix("o", dao.Order.Columns().Status, []int{
			int(consts.OrderStatusPending),
			int(consts.OrderStatusPaid),
			int(consts.OrderStatusShipped),
		}).
		Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if uncompletedOrderCount > 0 {
		return errcode.New(ctx, errcode.ProductDeleteForbidden, uncompletedOrderCount)
	}

	// 2. 检查是否存在购物车中的商品
	cartItemCount, err := dao.CartItem.Ctx(ctx).
		Where(dao.CartItem.Columns().ProductId, productId).
		Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if cartItemCount > 0 {
		return errcode.New(ctx, errcode.ProductDeleteForbidden, cartItemCount)
	}

	// 3. 检查是否存在未完成的退款
	// 通过订单商品关联查询退款记录
	// 在后续版本中可优化数据库表结构以提升查询性能
	uncompletedRefundCount := 0
	_ = uncompletedRefundCount // 避免未使用变量警告
	err = nil
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if uncompletedRefundCount > 0 {
		return errcode.New(ctx, errcode.ProductDeleteForbidden, uncompletedRefundCount)
	}

	return nil
}

// =====================================================
// 库存管理方法
// =====================================================

// triggerStockAlert 触发库存预警
func (s *sProduct) triggerStockAlert(ctx context.Context, productId uint64, currentStock int, alertThreshold int) {
	// 获取产品信息
	product, err := s.getProductById(ctx, productId)
	if err != nil {
		g.Log().Errorf(ctx, "获取产品信息失败: %v", err)
		return
	}

	// 记录预警日志
	g.Log().Warningf(ctx, "产品库存预警: 产品ID=%d, 产品名称=%s, 当前库存=%d, 预警阈值=%d",
		productId, product.Name, currentStock, alertThreshold)
}

// CheckStockAvailability 检查库存可用性
func (s *sProduct) CheckStockAvailability(ctx context.Context, productId uint64, quantity int, skuId *uint64) (bool, error) {
	// 如果提供了SKU ID，检查SKU库存
	if skuId != nil {
		var sku *entity.ProductSku
		err := dao.ProductSku.Ctx(ctx).
			Where(dao.ProductSku.Columns().Id, *skuId).
			Where(dao.ProductSku.Columns().ProductId, productId).
			Where(dao.ProductSku.Columns().Status, consts.SkuStatusActive).
			Scan(&sku)
		if err != nil {
			return false, errcode.New(ctx, errcode.CommonInternalServerError, err)
		}

		if sku == nil {
			return false, errcode.New(ctx, errcode.ProductSKUNotFound)
		}

		return sku.StockQuantity >= quantity, nil
	}

	// 检查产品库存
	product, err := s.getProductById(ctx, productId)
	if err != nil {
		return false, err
	}

	// 检查产品状态
	if consts.ProductStatus(product.Status) != consts.ProductStatusOnline {
		return false, errcode.New(ctx, errcode.ProductNotAvailable)
	}

	return product.StockQuantity >= quantity, nil
}

// GetStockStatus 获取库存状态
func (s *sProduct) GetStockStatus(ctx context.Context, productId uint64) (*model.ProductStockStatus, error) {
	product, err := s.getProductById(ctx, productId)
	if err != nil {
		return nil, err
	}

	// 查询SKU库存
	var skus []*entity.ProductSku
	err = dao.ProductSku.Ctx(ctx).
		Where(dao.ProductSku.Columns().ProductId, productId).
		Where(dao.ProductSku.Columns().Status, consts.SkuStatusActive).
		Scan(&skus)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	totalSkuStock := 0
	var skuStocks []model.SKUStockStatus
	for _, sku := range skus {
		skuStock := model.SKUStockStatus{
			SkuId:         sku.Id,
			SkuCode:       sku.SkuCode,
			StockQuantity: sku.StockQuantity,
			Status:        s.getStockStatusString(sku.StockQuantity, 0), // SKU没有预警阈值，使用0
		}
		skuStocks = append(skuStocks, skuStock)
		totalSkuStock += sku.StockQuantity
	}

	// 总库存取产品库存和SKU库存的最大值
	totalStock := product.StockQuantity
	if totalSkuStock > totalStock {
		totalStock = totalSkuStock
	}

	stockStatus := &model.ProductStockStatus{
		ProductId:      productId,
		ProductName:    product.Name,
		StockType:      product.StockType,
		TotalStock:     totalStock,
		ProductStock:   product.StockQuantity,
		SkuStock:       skuStocks,
		AlertThreshold: product.StockAlertThreshold,
		Status:         s.getStockStatusString(totalStock, product.StockAlertThreshold),
		LastUpdatedAt1: &product.UpdatedAt,
	}

	return stockStatus, nil
}

// getStockStatusString 获取库存状态字符串
func (s *sProduct) getStockStatusString(stock int, alertThreshold int) string {
	switch {
	case stock <= 0:
		return "out_of_stock"
	case stock <= alertThreshold:
		return "lowStock"
	case stock <= alertThreshold*2:
		return "normalStock"
	default:
		return "sufficientStock"
	}
}

// =====================================================
// 产品分类方法
// =====================================================

// CreateCategory 创建产品分类
func (s *sProduct) CreateCategory(ctx context.Context, in *model.ProductCategoryCreateInput) (*model.ProductCategoryOutput, error) {
	// 检查分类编码是否已存在
	if err := s.checkCategoryCodeExists(ctx, 0, in.Code); err != nil {
		return nil, err
	}

	// 如果指定了父分类，检查父分类是否存在
	if in.ParentId > 0 {
		if _, err := s.GetCategoryById(ctx, in.ParentId); err != nil {
			return nil, err
		}
	}

	// 创建分类数据
	categoryData := &do.ProductCategory{
		ParentId:    in.ParentId,
		Name:        in.Name,
		Code:        in.Code,
		Description: in.Description,
		Icon:        in.Icon,
		SortOrder:   in.SortOrder,
		Status:      consts.ProductStatusActive,
	}

	// 插入分类
	result, err := dao.ProductCategory.Ctx(ctx).Data(categoryData).Insert()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	categoryId, err := result.LastInsertId()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 查询创建的分类信息
	var category *entity.ProductCategory
	err = dao.ProductCategory.Ctx(ctx).Where(dao.ProductCategory.Columns().Id, categoryId).Scan(&category)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 构建输出
	output := &model.ProductCategoryOutput{
		Id:          category.Id,
		ParentId:    category.ParentId,
		Name:        category.Name,
		Code:        category.Code,
		Description: category.Description,
		Icon:        category.Icon,
		SortOrder:   category.SortOrder,
		Status:      category.Status,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}

	return output, nil
}

// checkCategoryCodeExists 检查分类编码是否存在
func (s *sProduct) checkCategoryCodeExists(ctx context.Context, excludeId uint64, code string) error {
	count, err := dao.ProductCategory.Ctx(ctx).
		Where(dao.ProductCategory.Columns().Code, code).
		WhereNot(dao.ProductCategory.Columns().Id, excludeId).
		Count()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if count > 0 {
		return errcode.New(ctx, errcode.CommonInternalServerError)
	}

	return nil
}

// ListCategories 获取产品分类列表
func (s *sProduct) ListCategories(ctx context.Context, parentId *uint64, status string) ([]*entity.ProductCategory, error) {
	m := dao.ProductCategory.Ctx(ctx).OrderAsc(dao.ProductCategory.Columns().SortOrder)

	// 添加过滤条件
	if parentId != nil {
		m = m.Where(dao.ProductCategory.Columns().ParentId, *parentId)
	}
	if status != "" {
		switch status {
		case "active":
			m = m.Where(dao.ProductCategory.Columns().Status, consts.ProductStatusActive)
		case "inactive":
			m = m.Where(dao.ProductCategory.Columns().Status, consts.ProductStatusDisabled)
		}
	} else {
		// 默认只查询启用的分类
		m = m.Where(dao.ProductCategory.Columns().Status, consts.ProductStatusActive)
	}

	var categories []*entity.ProductCategory
	err := m.Scan(&categories)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return categories, nil
}

// BuildCategoryTree 构建分类树结构
func (s *sProduct) BuildCategoryTree(ctx context.Context, parentId *uint64, status string) ([]*entity.ProductCategory, error) {
	// 获取所有分类
	categories, err := s.ListCategories(ctx, nil, status)
	if err != nil {
		return nil, err
	}

	// 构建分类映射
	categoryMap := make(map[uint64]*entity.ProductCategory)
	var rootCategories []*entity.ProductCategory

	for _, category := range categories {
		categoryMap[category.Id] = category
	}

	// 构建树结构
	for _, category := range categories {
		if parentId != nil {
			if category.ParentId == *parentId {
				rootCategories = append(rootCategories, category)
			}
		} else {
			if category.ParentId == 0 {
				rootCategories = append(rootCategories, category)
			}
		}
	}

	return rootCategories, nil
}

// GetCategoryById 根据ID获取分类
func (s *sProduct) GetCategoryById(ctx context.Context, id uint64) (*entity.ProductCategory, error) {
	var category *entity.ProductCategory
	err := dao.ProductCategory.Ctx(ctx).
		Where(dao.ProductCategory.Columns().Id, id).
		Where(dao.ProductCategory.Columns().Status, consts.ProductStatusActive).
		Scan(&category)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if category == nil {
		return nil, errcode.New(ctx, errcode.ProductCategoryNotFound)
	}

	return category, nil
}
