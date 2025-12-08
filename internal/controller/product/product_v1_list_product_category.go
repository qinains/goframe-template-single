package product

import (
	"context"

	v1 "goframe-template-single/api/product/v1"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

// ListProductCategory 获取产品分类列表请求
func (c *ControllerV1) ListProductCategory(ctx context.Context, req *v1.ListProductCategoryReq) (res *v1.ListProductCategoryRes, err error) {
	// 获取分类列表
	categories, err := service.Product().ListCategories(ctx, req.ParentId, req.Status)
	if err != nil {
		return nil, err
	}

	// 构建响应
	res = &v1.ListProductCategoryRes{
		Categories: make([]v1.ProductCategoryRes, 0, len(categories)),
	}

	// 转换数据格式
	for _, category := range categories {
		id := uint64(category.Id)
		var parentId *uint64
		if category.ParentId > 0 {
			pid := uint64(category.ParentId)
			parentId = &pid
		}

		// 获取分类下产品数量
		productCount, err := dao.Product.Ctx(ctx).
			Where(dao.Product.Columns().CategoryId, id).
			Where(dao.Product.Columns().Status, "active").
			Count()
		if err != nil {
			productCount = 0
		}

		// 获取子分类
		var children []v1.ProductCategoryRes
		// 当前版本默认不包含子分类，可在后续版本中添加IncludeChildren参数
		includeChildren := false
		if includeChildren {
			var subCategories []*entity.ProductCategory
			err := dao.ProductCategory.Ctx(ctx).
				Where(dao.ProductCategory.Columns().ParentId, id).
				Where(dao.ProductCategory.Columns().Status, "active").
				OrderAsc(dao.ProductCategory.Columns().SortOrder).
				Scan(&subCategories)
			if err != nil {
				return nil, errcode.New(ctx, errcode.ProductCategoryQueryFailed, err)
			}

			children = make([]v1.ProductCategoryRes, 0, len(subCategories))
			for _, subCat := range subCategories {
				// 获取子分类的产品数量
				subProductCount, subErr := dao.Product.Ctx(ctx).
					Where(dao.Product.Columns().CategoryId, subCat.Id).
					Where(dao.Product.Columns().Status, "active").
					Count()
				if subErr != nil {
					subProductCount = 0
				}

				children = append(children, v1.ProductCategoryRes{
					Id:           subCat.Id,
					Name:         subCat.Name,
					Description:  subCat.Description,
					ParentId:     &subCat.ParentId,
					Image:        subCat.Icon,
					SortOrder:    subCat.SortOrder,
					Status:       getStatusString(subCat.Status),
					ProductCount: int(subProductCount),
				})
			}
		}

		categoryRes := v1.ProductCategoryRes{
			Id:           id,
			Name:         category.Name,
			Description:  category.Description,
			ParentId:     parentId,
			Image:        category.Icon,
			SortOrder:    category.SortOrder,
			Status:       getStatusString(int(category.Status)),
			ProductCount: productCount,
			Children:     children,
			CreatedAt:    category.CreatedAt,
			UpdatedAt:    category.UpdatedAt,
		}
		res.Categories = append(res.Categories, categoryRes)
	}

	return res, nil
}
