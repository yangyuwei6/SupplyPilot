package repo

import (
	"context"

	"supplypilot/internal/data/model"
)

// ProcurementRepo 定义采购单及其明细的持久化操作。
type ProcurementRepo interface {
	// 在同一事务中创建采购单和明细。
	CreateOrder(ctx context.Context, order *model.PurchaseOrder, items []*model.PurchaseOrderDetail) (*model.PurchaseOrder, []*model.PurchaseOrderDetail, error)

	// 按仓库和状态游标分页查询采购单，并批量返回对应明细。
	ListOrders(ctx context.Context, cursor int64, limit int, warehouseID *int64, status *string) (orders []*model.PurchaseOrder, items []*model.PurchaseOrderDetail, hasMore bool, err error)

	// 根据 ID 查询采购单和明细，沿用上下文中的事务。
	GetOrderByID(ctx context.Context, id int64) (*model.PurchaseOrder, []*model.PurchaseOrderDetail, error)

	// 按 ID 更新待收货采购单，updated 表示是否有记录发生变化。
	Update(ctx context.Context, id int64, changes map[string]any) (updated bool, err error)
}
