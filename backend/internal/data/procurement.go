package data

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"gorm.io/gorm"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/biz"
	"supplypilot/internal/data/model"
	"supplypilot/internal/data/query"
	"supplypilot/internal/repo"
)

type procurementRepo struct {
	data *Data
}

func NewProcurementRepo(data *Data) repo.ProcurementRepo {
	return &procurementRepo{data: data}
}

func (r *procurementRepo) CreateOrder(ctx context.Context, order *model.PurchaseOrder, items []*model.PurchaseOrderDetail) (*model.PurchaseOrder, []*model.PurchaseOrderDetail, error) {
	items = slices.Clone(items)
	slices.SortFunc(items, func(a, b *model.PurchaseOrderDetail) int { return cmp.Compare(a.ProductID, b.ProductID) })
	productIDs := make([]int64, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.ProductID)
	}

	order.CreatedAt = time.Now().Truncate(time.Second)
	err := query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		if err := tx.PurchaseOrder.WithContext(ctx).Create(order); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apierrors.ErrPurchaseOrderNoConflict
			}
			return err
		}
		if err := lockProducts(ctx, tx, productIDs...); err != nil {
			return err
		}
		if err := requireWarehouses(ctx, tx, order.WarehouseID); err != nil {
			return err
		}

		for _, item := range items {
			item.OrderID = order.ID
		}
		return tx.PurchaseOrderDetail.WithContext(ctx).Create(items...)
	})
	if err != nil {
		if errors.Is(err, apierrors.ErrPurchaseOrderNoConflict) {
			return r.orderByNumber(ctx, order, items)
		}
		return nil, nil, err
	}
	return order, items, nil
}

func (r *procurementRepo) ListOrders(ctx context.Context, cursor int64, limit int, warehouseID *int64, status *string) ([]*model.PurchaseOrder, []*model.PurchaseOrderDetail, bool, error) {
	q := r.data.queryForContext(ctx)
	orders := q.PurchaseOrder
	list := orders.WithContext(ctx).Where(orders.ID.Gt(cursor))
	if warehouseID != nil {
		list = list.Where(orders.WarehouseID.Eq(*warehouseID))
	}
	if status != nil {
		list = list.Where(orders.Status.Eq(*status))
	}

	headers, err := list.Order(orders.ID.Asc()).Limit(limit + 1).Find()
	if err != nil {
		return nil, nil, false, err
	}

	hasMore := len(headers) > limit
	if hasMore {
		headers = headers[:limit]
	}
	if len(headers) == 0 {
		return headers, nil, false, nil
	}

	ids := make([]int64, 0, len(headers))
	for _, header := range headers {
		ids = append(ids, header.ID)
	}
	items, err := loadPurchaseOrderItems(ctx, q, ids...)
	if err != nil {
		return nil, nil, false, err
	}
	return headers, items, hasMore, nil
}

func (r *procurementRepo) GetOrderByID(ctx context.Context, id int64) (*model.PurchaseOrder, []*model.PurchaseOrderDetail, error) {
	q := r.data.queryForContext(ctx)
	orders := q.PurchaseOrder
	order, err := orders.WithContext(ctx).Where(orders.ID.Eq(id)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, apierrors.ErrPurchaseOrderNotFound
		}
		return nil, nil, err
	}

	items, err := loadPurchaseOrderItems(ctx, q, id)
	if err != nil {
		return nil, nil, err
	}
	return order, items, nil
}

func (r *procurementRepo) Update(ctx context.Context, id int64, changes map[string]any) (bool, error) {
	orders := r.data.queryForContext(ctx).PurchaseOrder
	result, err := orders.WithContext(ctx).Where(orders.ID.Eq(id), orders.Status.Eq(biz.PurchaseOrderPending)).Updates(changes)
	if err != nil {
		return false, err
	}
	return result.RowsAffected > 0, nil
}

func (r *procurementRepo) orderByNumber(ctx context.Context, requested *model.PurchaseOrder, requestedItems []*model.PurchaseOrderDetail) (*model.PurchaseOrder, []*model.PurchaseOrderDetail, error) {
	q := r.data.query
	orders := q.PurchaseOrder
	order, err := orders.WithContext(ctx).Where(orders.OrderNo.Eq(requested.OrderNo)).First()
	if err != nil {
		return nil, nil, err
	}
	if order.WarehouseID != requested.WarehouseID || order.SupplierName != requested.SupplierName || !order.ExpectedAt.Equal(requested.ExpectedAt) {
		return nil, nil, apierrors.ErrPurchaseOrderNoConflict
	}

	items, err := loadPurchaseOrderItems(ctx, q, order.ID)
	if err != nil {
		return nil, nil, err
	}
	if !slices.EqualFunc(items, requestedItems, func(a, b *model.PurchaseOrderDetail) bool {
		return a.ProductID == b.ProductID && a.Quantity == b.Quantity && a.UnitPrice == b.UnitPrice
	}) {
		return nil, nil, apierrors.ErrPurchaseOrderNoConflict
	}
	return order, items, nil
}

func loadPurchaseOrderItems(ctx context.Context, q *query.Query, ids ...int64) ([]*model.PurchaseOrderDetail, error) {
	details := q.PurchaseOrderDetail
	return details.WithContext(ctx).Where(details.OrderID.In(ids...)).
		Order(details.OrderID.Asc(), details.ProductID.Asc()).Find()
}
