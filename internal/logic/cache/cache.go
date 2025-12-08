package cache

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/service"
)

type sCache struct{}

func init() {
	service.RegisterCache(New())
}

func New() service.ICache {
	return &sCache{}
}

// ClearAllCache 清理所有缓存
func (s *sCache) ClearAllCache(ctx context.Context) error {
	// 清理数据库查询缓存
	if err := g.DB().GetCore().ClearCacheAll(ctx); err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 清理Redis缓存（如果配置了Redis）
	if g.Redis() != nil {
		// 清空所有Redis键
		if _, err := g.Redis().Do(ctx, "FLUSHALL"); err != nil {
			return errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
	}

	g.Log().Infof(ctx, "所有缓存已清理完成")
	return nil
}
