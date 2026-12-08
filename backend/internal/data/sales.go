package data

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/biz"
	"supplypilot/internal/data/model"
	"supplypilot/internal/data/query"
	"supplypilot/internal/repo"
)

type salesRepo struct {
	data *Data
}

func NewSalesRepo(data *Data) repo.SalesRepo {
	return &salesRepo{data: data}
}

func (r *salesRepo) CreateOrder(ctx context.Context, order *model.SalesOrder, items []*model.SalesOrderDetail) (*model.SalesOrder, []*model.SalesOrderDetail, error) {
	items = slices.Clone(items)
	slices.SortFunc(items, func(a, b *model.SalesOrderDetail) int { return cmp.Compare(a.ProductID, b.ProductID) })
	productIDs := make([]int64, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.ProductID)
	}

	order.Status = biz.SalesOrderPending
	order.CreatedAt = time.Now().Truncate(time.Second)
	err := query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		if err := tx.SalesOrder.WithContext(ctx).Create(order); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apierrors.ErrSalesOrderNoConflict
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
		return tx.SalesOrderDetail.WithContext(ctx).Create(items...)
	})
	if err != nil {
		if errors.Is(err, apierrors.ErrSalesOrderNoConflict) {
			return r.orderByNumber(ctx, order, items)
		}
		return nil, nil, err
	}
	return order, items, nil
}

func (r *salesRepo) orderByNumber(ctx context.Context, requested *model.SalesOrder, requestedItems []*model.SalesOrderDetail) (*model.SalesOrder, []*model.SalesOrderDetail, error) {
	orders := r.data.query.SalesOrder
	order, err := orders.WithContext(ctx).Where(orders.OrderNo.Eq(requested.OrderNo)).First()
	if err != nil {
		return nil, nil, err
	}
	if order.WarehouseID != requested.WarehouseID {
		return nil, nil, apierrors.ErrSalesOrderNoConflict
	}

	items, err := loadSalesOrderItems(ctx, r.data.query, order.ID)
	if err != nil {
		return nil, nil, err
	}
	if !slices.EqualFunc(items, requestedItems, func(a, b *model.SalesOrderDetail) bool {
		return a.ProductID == b.ProductID && a.Quantity == b.Quantity
	}) {
		return nil, nil, apierrors.ErrSalesOrderNoConflict
	}
	return order, items, nil
}

func (r *salesRepo) ListOrders(ctx context.Context, cursor int64, limit int, warehouseID *int64, status *string) ([]*model.SalesOrder, []*model.SalesOrderDetail, bool, error) {
	orders := r.data.query.SalesOrder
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
	items, err := loadSalesOrderItems(ctx, r.data.query, ids...)
	if err != nil {
		return nil, nil, false, err
	}
	return headers, items, hasMore, nil
}

func (r *salesRepo) GetOrderByID(ctx context.Context, id int64) (*model.SalesOrder, []*model.SalesOrderDetail, error) {
	order, err := loadSalesOrder(ctx, r.data.query, id, false)
	if err != nil {
		return nil, nil, err
	}
	items, err := loadSalesOrderItems(ctx, r.data.query, id)
	if err != nil {
		return nil, nil, err
	}
	return order, items, nil
}

func (r *salesRepo) GetOrderForUpdate(ctx context.Context, id int64) (*model.SalesOrder, error) {
	tx, err := requireTransaction(ctx)
	if err != nil {
		return nil, err
	}
	return loadSalesOrder(ctx, tx, id, true)
}

func (r *salesRepo) GetOrderItems(ctx context.Context, id int64) ([]*model.SalesOrderDetail, error) {
	tx, err := requireTransaction(ctx)
	if err != nil {
		return nil, err
	}
	return loadSalesOrderItems(ctx, tx, id)
}

func (r *salesRepo) MarkOrderShipped(ctx context.Context, id int64, shippedAt time.Time) error {
	tx, err := requireTransaction(ctx)
	if err != nil {
		return err
	}
	orders := tx.SalesOrder
	_, err = orders.WithContext(ctx).Where(orders.ID.Eq(id)).
		UpdateColumnSimple(orders.Status.Value(biz.SalesOrderShipped), orders.ShippedAt.Value(shippedAt))
	if err != nil {
		return err
	}
	return nil
}

func (r *salesRepo) CancelOrder(ctx context.Context, id int64) (*model.SalesOrder, []*model.SalesOrderDetail, error) {
	var order *model.SalesOrder
	var items []*model.SalesOrderDetail
	err := query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		var err error
		order, err = loadSalesOrder(ctx, tx, id, true)
		if err != nil {
			return err
		}
		cancelled := order.Status == biz.SalesOrderCancelled
		if !cancelled && order.Status != biz.SalesOrderPending {
			return apierrors.ErrSalesOrderState
		}

		if !cancelled {
			orders := tx.SalesOrder
			if _, err := orders.WithContext(ctx).Where(orders.ID.Eq(id)).
				UpdateColumnSimple(orders.Status.Value(biz.SalesOrderCancelled)); err != nil {
				return err
			}
			order.Status = biz.SalesOrderCancelled
		}
		items, err = loadSalesOrderItems(ctx, tx, id)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return order, items, nil
}

func loadSalesOrder(ctx context.Context, q *query.Query, id int64, lock bool) (*model.SalesOrder, error) {
	orders := q.SalesOrder
	current := orders.WithContext(ctx).Where(orders.ID.Eq(id))
	if lock {
		current = current.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	order, err := current.First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierrors.ErrSalesOrderNotFound
		}
		return nil, err
	}
	return order, nil
}

func (r *salesRepo) SummarizeSales(ctx context.Context, from, to time.Time, warehouseID, productID *int64) ([]repo.SalesSummaryItem, error) {
	orders := r.data.query.SalesOrder
	details := r.data.query.SalesOrderDetail
	summary := orders.WithContext(ctx).
		Select(orders.WarehouseID, details.ProductID, details.Quantity.Sum().As("sold_qty")).
		Join(details, details.OrderID.EqCol(orders.ID)).
		Where(orders.Status.Eq(biz.SalesOrderShipped), orders.ShippedAt.Gte(from), orders.ShippedAt.Lt(to))
	if warehouseID != nil {
		summary = summary.Where(orders.WarehouseID.Eq(*warehouseID))
	}
	if productID != nil {
		summary = summary.Where(details.ProductID.Eq(*productID))
	}

	items := []repo.SalesSummaryItem{}
	err := summary.Group(orders.WarehouseID, details.ProductID).
		Order(orders.WarehouseID.Asc(), details.ProductID.Asc()).Scan(&items)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func loadSalesOrderItems(ctx context.Context, q *query.Query, ids ...int64) ([]*model.SalesOrderDetail, error) {
	details := q.SalesOrderDetail
	return details.WithContext(ctx).Where(details.OrderID.In(ids...)).
		Order(details.OrderID.Asc(), details.ProductID.Asc()).Find()
}
