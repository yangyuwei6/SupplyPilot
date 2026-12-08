package biz

import (
	"context"
	"fmt"
	"strconv"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/data/model"
	"supplypilot/internal/dto"
	"supplypilot/internal/repo"
)

type WarehouseUsecase struct {
	warehouses repo.WarehouseRepo
}

func NewWarehouseUsecase(warehouses repo.WarehouseRepo) *WarehouseUsecase {
	return &WarehouseUsecase{warehouses: warehouses}
}

func (uc *WarehouseUsecase) Create(ctx context.Context, req dto.CreateWarehouseRequest) (*model.Warehouse, error) {
	warehouse := &model.Warehouse{
		WarehouseCode: req.WarehouseCode,
		Name:          req.Name,
		Region:        req.Region,
	}
	return uc.warehouses.Create(ctx, warehouse)
}

func (uc *WarehouseUsecase) GetByID(ctx context.Context, id int64) (*model.Warehouse, error) {
	return uc.warehouses.GetByID(ctx, id)
}

func (uc *WarehouseUsecase) List(ctx context.Context, req dto.ListWarehousesRequest) (*dto.ListWarehousesResponse, error) {
	limit := defaultPageSize
	if req.PageSize != nil {
		limit = *req.PageSize
	}

	items, hasMore, err := uc.warehouses.List(ctx, req.Cursor, limit, req.Status)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*model.Warehouse{}
	}

	response := &dto.ListWarehousesResponse{Items: items, HasMore: hasMore}
	if hasMore {
		response.NextCursor = strconv.FormatInt(items[len(items)-1].ID, 10)
	}
	return response, nil
}

func (uc *WarehouseUsecase) Update(ctx context.Context, id int64, req dto.UpdateWarehouseRequest) error {
	changes := make(map[string]any, 3)
	if req.Name != nil {
		changes["name"] = *req.Name
	}
	if req.Region != nil {
		changes["region"] = *req.Region
	}
	if req.Status != nil {
		changes["status"] = *req.Status
	}
	if len(changes) == 0 {
		return fmt.Errorf("%w: at least one editable field is required", apierrors.ErrInvalidWarehouseInput)
	}

	return uc.warehouses.Update(ctx, id, changes)
}
