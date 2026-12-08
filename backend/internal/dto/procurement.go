package dto

import (
	"time"

	"supplypilot/internal/data/model"
)

type PurchaseOrderIDRequest struct {
	ID int64 `uri:"id" binding:"gt=0"`
}

type CreatePurchaseOrderRequest struct {
	OrderNo      string                     `json:"order_no" binding:"required"`
	WarehouseID  int64                      `json:"warehouse_id" binding:"gt=0"`
	SupplierName string                     `json:"supplier_name" binding:"required"`
	ExpectedAt   time.Time                  `json:"expected_at" binding:"required"`
	Items        []PurchaseOrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

type PurchaseOrderItemRequest struct {
	ProductID int64    `json:"product_id" binding:"gt=0"`
	Quantity  int64    `json:"quantity" binding:"gt=0"`
	UnitPrice *float64 `json:"unit_price" binding:"required,gte=0"`
}

type ListPurchaseOrdersRequest struct {
	Cursor      int64   `form:"cursor" binding:"gte=0"`
	PageSize    *int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	WarehouseID *int64  `form:"warehouse_id" binding:"omitempty,gt=0"`
	Status      *string `form:"status" binding:"omitempty,oneof=pending received cancelled"`
}

type UpdatePurchaseOrderRequest struct {
	ExpectedAt time.Time `json:"expected_at" binding:"required"`
}

type PurchaseOrderResponse struct {
	*model.PurchaseOrder
	Items []*model.PurchaseOrderDetail `json:"items"`
}

type ListPurchaseOrdersResponse struct {
	Items      []PurchaseOrderResponse `json:"items"`
	NextCursor string                  `json:"next_cursor"`
	HasMore    bool                    `json:"has_more"`
}
