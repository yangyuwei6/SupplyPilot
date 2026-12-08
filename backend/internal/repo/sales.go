package repo

import (
	"context"
	"time"

	"supplypilot/internal/data/model"
)

// SalesSummaryItem 是按仓库和商品汇总的已出库数量。
type SalesSummaryItem struct {
	WarehouseID int64 `json:"warehouse_id"`
	ProductID   int64 `json:"product_id"`
	SoldQty     int64 `json:"sold_qty"`
}

// SalesRepo 定义销售订单和销量查询的持久化操作
type SalesRepo interface {
	// 创建销售单和明细。相同订单编号和内容重复提交时返回已有订单。
	CreateOrder(ctx context.Context, order *model.SalesOrder, items []*model.SalesOrderDetail) (*model.SalesOrder, []*model.SalesOrderDetail, error)

	// 按仓库和状态游标分页查询销售单，并批量返回对应的明细。
	ListOrders(ctx context.Context, cursor int64, limit int, warehouseID *int64, status *string) (orders []*model.SalesOrder, items []*model.SalesOrderDetail, hasMore bool, err error)

	// 根据 ID 查询销售单和明细。
	GetOrderByID(ctx context.Context, id int64) (*model.SalesOrder, []*model.SalesOrderDetail, error)

	// 在当前事务中锁定并读取销售单。
	GetOrderForUpdate(ctx context.Context, id int64) (*model.SalesOrder, error)

	// 在当前事务中按商品 ID 升序读取销售明细。
	GetOrderItems(ctx context.Context, id int64) ([]*model.SalesOrderDetail, error)

	// 在当前事务中记录销售单的出库状态和时间。
	MarkOrderShipped(ctx context.Context, id int64, shippedAt time.Time) error

	// 取消待出库的销售单。
	CancelOrder(ctx context.Context, id int64) (*model.SalesOrder, []*model.SalesOrderDetail, error)

	// 按出库时间汇总各仓库和商品的销量，时间范围包含 from、不包含 to。
	SummarizeSales(ctx context.Context, from, to time.Time, warehouseID, productID *int64) ([]SalesSummaryItem, error)
}
