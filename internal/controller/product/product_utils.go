package product

import (
	"goframe-template-single/internal/consts"
	"time"

	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"
)

// getStatusString 获取状态字符串
func getStatusString(status int) string {
	switch consts.ProductStatus(status) {
	case consts.ProductStatusOnline: // 10
		return "online"
	case consts.ProductStatusOffline: // 20
		return "offline"
	case consts.ProductStatusDraft: // 30
		return "draft"
	case consts.ProductStatusDisabled: // 99
		return "deleted"
	default:
		return "offline"
	}
}

// isNewProduct 检查是否为新品(30天内)
func isNewProduct(product interface{}) bool {
	if product == nil {
		return false
	}

	// 类型断言，支持不同的产品模型类型
	var createdAt time.Time
	switch p := product.(type) {
	case *model.ProductOutput:
		createdAt = p.CreatedAt
	case model.ProductOutput:
		createdAt = p.CreatedAt
	default:
		return false
	}

	// 30天内发布的商品为新品
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	return createdAt.After(thirtyDaysAgo)
}

// buildChildCategories 构建子分类
func buildChildCategories(parentId uint64, categories []*entity.ProductCategory) []interface{} {
	var children []interface{}

	for _, category := range categories {
		if category.ParentId == parentId {
			child := map[string]interface{}{
				"id":           category.Id,
				"parentId":     category.ParentId,
				"name":         category.Name,
				"description":  category.Description,
				"iconUrl":      category.Icon,      // 使用Icon字段
				"sort":         category.SortOrder, // 使用SortOrder字段
				"status":       getStatusString(int(category.Status)),
				"productCount": 0, // 这里可以添加统计逻辑
				"children":     buildChildCategories(category.Id, categories),
			}
			children = append(children, child)
		}
	}

	return children
}
