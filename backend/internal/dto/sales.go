package dto

import (
	"time"

	"supplypilot/internal/data/model"
)

type SalesOrderIDRequest struct {
	ID int64 `uri:"id" binding:"gt=0"`
}

type CreateSalesOrderRequest struct {
	OrderNo     string                  `json:"order_no" binding:"required"`
	WarehouseID int64                   `json:"warehouse_id" binding:"gt=0"`
	Items       []SalesOrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

type SalesOrderItemRequest struct {
	ProductID int64 `json:"product_id" binding:"gt=0"`
	Quantity  int64 `json:"quantity" binding:"gt=0"`
}

type ListSalesOrdersRequest struct {
	Cursor      int64   `form:"cursor" binding:"gte=0"`
	PageSize    *int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	WarehouseID *int64  `form:"warehouse_id" binding:"omitempty,gt=0"`
	Status      *string `form:"status" binding:"omitempty,oneof=pending shipped cancelled"`
}

type SummarizeSalesRequest struct {
	From        time.Time `form:"from" binding:"required"`
	To          time.Time `form:"to" binding:"required"`
	WarehouseID *int64    `form:"warehouse_id" binding:"omitempty,gt=0"`
	ProductID   *int64    `form:"product_id" binding:"omitempty,gt=0"`
}

type SalesOrderResponse struct {
	*model.SalesOrder
	Items []*model.SalesOrderDetail `json:"items"`
}

type ListSalesOrdersResponse struct {
	Items      []SalesOrderResponse `json:"items"`
	NextCursor string               `json:"next_cursor"`
	HasMore    bool                 `json:"has_more"`
}
