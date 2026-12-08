package repo

import (
	"context"
	"time"

	"supplypilot/internal/data/model"
)

// CreateTransferInput 包含创建调拨单所需的字段。
type CreateTransferInput struct {
	RequestID       string
	FromWarehouseID int64
	ToWarehouseID   int64
	Items           []TransferItemInput
}

// TransferItemInput 指定要调拨的商品和数量。
type TransferItemInput struct {
	ProductID int64
	Quantity  int64
}

// TransferDetail 包含调拨单和商品明细。
type TransferDetail struct {
	Transfer *model.InventoryTransfer
	Items    []*model.InventoryTransferDetail
}

// SalesStockRepo 定义销售出库需要的库存操作。
type SalesStockRepo interface {
	// 在当前事务中扣减可用库存，为销售明细记录一条出库流水。
	DeductForSale(ctx context.Context, warehouseID, productID, quantity, salesOrderDetailID int64, shippedAt time.Time) error
}

// PurchaseStockRepo 定义采购收货需要的库存操作。
type PurchaseStockRepo interface {
	// 在当前事务中增加实物库存，为采购明细记录一条入库流水。
	ReceiveForPurchase(ctx context.Context, warehouseID, productID, quantity, purchaseOrderDetailID int64, receivedAt time.Time) error
}

// InventoryRepo 定义库存和调拨的持久化操作，由 data 层实现。
type InventoryRepo interface {
	SalesStockRepo
	PurchaseStockRepo

	// 按仓库和商品游标分页查询库存。
	ListStocks(ctx context.Context, cursor int64, limit int, warehouseID, productID *int64) (stocks []*model.Inventory, hasMore bool, err error)

	// 登记期初库存并写入流水。重复请求返回已有流水，created 为 false。
	ReceiveOpeningStock(ctx context.Context, requestID string, warehouseID, productID, quantity int64) (movement *model.InventoryMovement, created bool, err error)

	// 创建调拨单和明细并预留库存。相同请求重复提交时返回已有调拨单。
	CreateTransfer(ctx context.Context, input CreateTransferInput) (*TransferDetail, error)

	// 按调拨单游标分页，返回每张单及其明细。
	ListTransfers(ctx context.Context, cursor int64, limit int, status *string) (transfers []*TransferDetail, hasMore bool, err error)

	// 根据 ID 查询调拨单和明细。
	GetTransferByID(ctx context.Context, id int64) (*TransferDetail, error)

	// 确认整单出库，扣减源仓实物量及预留量并写入流水。
	DispatchTransfer(ctx context.Context, id int64) (*TransferDetail, error)

	// 确认整单收货，增加目标仓实物量并写入流水。
	ReceiveTransfer(ctx context.Context, id int64) (*TransferDetail, error)

	// 取消尚未出库的调拨并释放预留库存。
	CancelTransfer(ctx context.Context, id int64) (*TransferDetail, error)
}
