package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/data/model"
	"supplypilot/internal/data/query"
	"supplypilot/internal/repo"
)

type warehouseRepo struct {
	data *Data
}

func NewWarehouseRepo(data *Data) repo.WarehouseRepo {
	return &warehouseRepo{data: data}
}

// Create 创建仓库并返回写入的记录。
func (r *warehouseRepo) Create(ctx context.Context, warehouse *model.Warehouse) (*model.Warehouse, error) {
	// 仓库表的 DATETIME 精确到秒。
	now := time.Now().Truncate(time.Second)
	warehouse.CreatedAt = now
	warehouse.UpdatedAt = now

	if err := r.data.query.Warehouse.WithContext(ctx).Create(warehouse); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apierrors.ErrWarehouseCodeConflict
		}
		return nil, err
	}

	return warehouse, nil
}

func (r *warehouseRepo) GetByID(ctx context.Context, id int64) (*model.Warehouse, error) {
	warehouses := r.data.query.Warehouse
	warehouse, err := warehouses.WithContext(ctx).Where(warehouses.ID.Eq(id)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierrors.ErrWarehouseNotFound
		}
		return nil, err
	}

	return warehouse, nil
}

func (r *warehouseRepo) GetByCode(ctx context.Context, code string) (*model.Warehouse, error) {
	warehouses := r.data.query.Warehouse
	warehouse, err := warehouses.WithContext(ctx).Where(warehouses.WarehouseCode.Eq(code)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierrors.ErrWarehouseNotFound
		}
		return nil, err
	}

	return warehouse, nil
}

func (r *warehouseRepo) List(ctx context.Context, cursor int64, limit int, status int32) ([]*model.Warehouse, bool, error) {
	warehouses := r.data.query.Warehouse
	items, err := warehouses.WithContext(ctx).
		Where(warehouses.ID.Gt(cursor), warehouses.Status.Eq(status)).
		Order(warehouses.ID.Asc()).
		Limit(limit + 1).
		Find()
	if err != nil {
		return nil, false, err
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return items, hasMore, nil
}

func (r *warehouseRepo) Update(ctx context.Context, id int64, changes map[string]any) error {
	warehouses := r.data.query.Warehouse
	result, err := warehouses.WithContext(ctx).Where(warehouses.ID.Eq(id)).Updates(changes)
	if err != nil {
		return err
	}
	if result.RowsAffected > 0 {
		return nil
	}

	// MySQL 可能将值未变化的更新报告为 0 行。
	count, err := warehouses.WithContext(ctx).Where(warehouses.ID.Eq(id)).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return apierrors.ErrWarehouseNotFound
	}

	return nil
}

func requireWarehouses(ctx context.Context, tx *query.Query, ids ...int64) error {
	warehouses := tx.Warehouse
	count, err := warehouses.WithContext(ctx).Where(warehouses.ID.In(ids...)).Count()
	if err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return apierrors.ErrWarehouseNotFound
	}
	return nil
}
