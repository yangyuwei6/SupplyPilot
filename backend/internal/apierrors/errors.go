package apierrors

import "errors"

var (
	ErrInvalidProductInput = errors.New("invalid product input")
	ErrProductNotFound     = errors.New("product not found")
	ErrProductSKUConflict  = errors.New("product SKU already exists")
	ErrProductInUse        = errors.New("product is referenced by inventory, sales, or purchase orders")

	ErrInvalidWarehouseInput = errors.New("invalid warehouse input")
	ErrWarehouseNotFound     = errors.New("warehouse not found")
	ErrWarehouseCodeConflict = errors.New("warehouse code already exists")

	ErrInvalidInventoryInput     = errors.New("invalid inventory input")
	ErrInventoryTransferNotFound = errors.New("inventory transfer not found")
	ErrInsufficientStock         = errors.New("insufficient available stock")
	ErrInventoryRequestConflict  = errors.New("request ID already used with different parameters")
	ErrInventoryTransferState    = errors.New("transfer status does not allow this operation")

	ErrInvalidSalesInput    = errors.New("invalid sales input")
	ErrSalesOrderNotFound   = errors.New("sales order not found")
	ErrSalesOrderNoConflict = errors.New("order number already used with different parameters")
	ErrSalesOrderState      = errors.New("sales order status does not allow this operation")

	ErrInvalidProcurementInput = errors.New("invalid procurement input")
	ErrPurchaseOrderNotFound   = errors.New("purchase order not found")
	ErrPurchaseOrderNoConflict = errors.New("purchase order number already used with different parameters")
	ErrPurchaseOrderState      = errors.New("purchase order status does not allow this operation")
)
