package dto

import "supplypilot/internal/data/model"

type WarehouseIDRequest struct {
	ID int64 `uri:"id" binding:"gt=0"`
}

type CreateWarehouseRequest struct {
	WarehouseCode string `json:"warehouse_code" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Region        string `json:"region"`
}

type UpdateWarehouseRequest struct {
	Name   *string `json:"name,omitempty"`
	Region *string `json:"region,omitempty"`
	Status *int32  `json:"status,omitempty" binding:"omitempty,oneof=1 2"`
}

type ListWarehousesRequest struct {
	Cursor   int64 `form:"cursor" binding:"gte=0"`
	PageSize *int  `form:"page_size" binding:"omitempty,min=1,max=100"`
	Status   int32 `form:"status" binding:"required,oneof=1 2"`
}

type ListWarehousesResponse struct {
	Items      []*model.Warehouse `json:"items"`
	NextCursor string             `json:"next_cursor"`
	HasMore    bool               `json:"has_more"`
}
