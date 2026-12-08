package dto

import "supplypilot/internal/data/model"

type TransferIDRequest struct {
	ID int64 `uri:"id" binding:"gt=0"`
}

type ListStocksRequest struct {
	Cursor      int64  `form:"cursor" binding:"gte=0"`
	PageSize    *int   `form:"page_size" binding:"omitempty,min=1,max=100"`
	WarehouseID *int64 `form:"warehouse_id" binding:"omitempty,gt=0"`
	ProductID   *int64 `form:"product_id" binding:"omitempty,gt=0"`
}

type ReceiveOpeningStockRequest struct {
	RequestID   string `json:"request_id" binding:"required"`
	WarehouseID int64  `json:"warehouse_id" binding:"gt=0"`
	ProductID   int64  `json:"product_id" binding:"gt=0"`
	Quantity    int64  `json:"quantity" binding:"gt=0"`
}

type CreateTransferRequest struct {
	RequestID       string                `json:"request_id" binding:"required"`
	FromWarehouseID int64                 `json:"from_warehouse_id" binding:"gt=0"`
	ToWarehouseID   int64                 `json:"to_warehouse_id" binding:"gt=0"`
	Items           []TransferItemRequest `json:"items" binding:"required,min=1,dive"`
}

type TransferItemRequest struct {
	ProductID int64 `json:"product_id" binding:"gt=0"`
	Quantity  int64 `json:"quantity" binding:"gt=0"`
}

type ListTransfersRequest struct {
	Cursor   int64   `form:"cursor" binding:"gte=0"`
	PageSize *int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	Status   *string `form:"status" binding:"omitempty,oneof=reserved in_transit received cancelled"`
}

type InventoryStockResponse struct {
	*model.Inventory
	AvailableQty int64 `json:"available_qty"`
}

type ListStocksResponse struct {
	Items      []InventoryStockResponse `json:"items"`
	NextCursor string                   `json:"next_cursor"`
	HasMore    bool                     `json:"has_more"`
}

type InventoryTransferResponse struct {
	*model.InventoryTransfer
	Items []*model.InventoryTransferDetail `json:"items"`
}

type ListTransfersResponse struct {
	Items      []InventoryTransferResponse `json:"items"`
	NextCursor string                      `json:"next_cursor"`
	HasMore    bool                        `json:"has_more"`
}
