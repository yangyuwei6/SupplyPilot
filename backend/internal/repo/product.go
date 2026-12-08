package repo

import (
	"context"

	"supplypilot/internal/data/model"
)

// ProductRepo 定义商品持久化操作，由 data 层实现。
type ProductRepo interface {
	// 创建商品
	Create(ctx context.Context, product *model.Product) (*model.Product, error)

	// 根据 ID 查询商品
	GetByID(ctx context.Context, id int64) (*model.Product, error)

	// 根据SKUCode查询商品
	GetBySKUCode(ctx context.Context, skuCode string) (*model.Product, error)

	// 游标分页查询商品
	List(ctx context.Context, cursor int64, limit int) ([]*model.Product, bool, error)

	// 按 ID 更新请求提供的商品字段
	Update(ctx context.Context, id int64, changes map[string]any) error

	// 删除商品
	Delete(ctx context.Context, id int64) error
}
