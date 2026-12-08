package repo

import (
	"context"

	"supplypilot/internal/data/model"
)

// WarehouseRepo 定义仓库持久化操作，由 data 层实现。
type WarehouseRepo interface {
	// 创建仓库并返回落库后的记录。
	Create(ctx context.Context, warehouse *model.Warehouse) (*model.Warehouse, error)

	// 根据 ID 查询仓库。
	GetByID(ctx context.Context, id int64) (*model.Warehouse, error)

	// 根据仓库编码查询仓库。
	GetByCode(ctx context.Context, code string) (*model.Warehouse, error)

	// 按状态游标分页查询仓库。
	List(ctx context.Context, cursor int64, limit int, status int32) ([]*model.Warehouse, bool, error)

	// 按 ID 更新请求提供的仓库字段。
	Update(ctx context.Context, id int64, changes map[string]any) error
}
