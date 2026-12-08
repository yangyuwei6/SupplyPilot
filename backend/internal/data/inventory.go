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

type inventoryRepo struct {
	data *Data
}

func NewInventoryRepo(data *Data) repo.InventoryRepo {
	return &inventoryRepo{data: data}
}

func (r *inventoryRepo) ListStocks(ctx context.Context, cursor int64, limit int, warehouseID, productID *int64) ([]*model.Inventory, bool, error) {
	stocks := r.data.query.Inventory
	list := stocks.WithContext(ctx).Where(stocks.ID.Gt(cursor))
	if warehouseID != nil {
		list = list.Where(stocks.WarehouseID.Eq(*warehouseID))
	}
	if productID != nil {
		list = list.Where(stocks.ProductID.Eq(*productID))
	}

	items, err := list.Order(stocks.ID.Asc()).Limit(limit + 1).Find()
	if err != nil {
		return nil, false, err
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return items, hasMore, nil
}

func (r *inventoryRepo) ReceiveOpeningStock(ctx context.Context, requestID string, warehouseID, productID, quantity int64) (*model.InventoryMovement, bool, error) {
	movement := &model.InventoryMovement{
		WarehouseID:   warehouseID,
		ProductID:     productID,
		RequestID:     &requestID,
		Action:        "opening_receipt",
		QuantityDelta: quantity,
		CreatedAt:     time.Now().Truncate(time.Second),
	}
	err := query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		if err := tx.InventoryMovement.WithContext(ctx).Create(movement); err != nil {
			return err
		}
		if err := lockProducts(ctx, tx, productID); err != nil {
			return err
		}
		if err := requireWarehouses(ctx, tx, warehouseID); err != nil {
			return err
		}
		return addInventoryStock(ctx, tx, warehouseID, productID, quantity)
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			existing, err := r.openingStockByRequest(ctx, requestID, warehouseID, productID, quantity)
			if err != nil {
				return nil, false, err
			}
			return existing, false, nil
		}
		return nil, false, err
	}

	return movement, true, nil
}

func (r *inventoryRepo) openingStockByRequest(ctx context.Context, requestID string, warehouseID, productID, quantity int64) (*model.InventoryMovement, error) {
	movements := r.data.query.InventoryMovement
	movement, err := movements.WithContext(ctx).Where(movements.RequestID.Eq(requestID)).First()
	if err != nil {
		return nil, err
	}
	if movement.WarehouseID != warehouseID || movement.ProductID != productID || movement.QuantityDelta != quantity {
		return nil, apierrors.ErrInventoryRequestConflict
	}

	return movement, nil
}

func (r *inventoryRepo) CreateTransfer(ctx context.Context, input repo.CreateTransferInput) (*repo.TransferDetail, error) {
	// 按商品 ID 预留库存，使不同调拨单以相同顺序更新余额。
	items := slices.Clone(input.Items)
	slices.SortFunc(items, func(a, b repo.TransferItemInput) int { return cmp.Compare(a.ProductID, b.ProductID) })
	productIDs := make([]int64, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.ProductID)
	}

	now := time.Now().Truncate(time.Second)
	detail := &repo.TransferDetail{
		Transfer: &model.InventoryTransfer{
			RequestID:       input.RequestID,
			FromWarehouseID: input.FromWarehouseID,
			ToWarehouseID:   input.ToWarehouseID,
			Status:          biz.TransferReserved,
			CreatedAt:       now,
			UpdatedAt:       now,
		},
		Items: make([]*model.InventoryTransferDetail, 0, len(items)),
	}
	err := query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		if err := tx.InventoryTransfer.WithContext(ctx).Create(detail.Transfer); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apierrors.ErrInventoryRequestConflict
			}
			return err
		}
		if err := lockProducts(ctx, tx, productIDs...); err != nil {
			return err
		}
		if err := requireWarehouses(ctx, tx, input.FromWarehouseID, input.ToWarehouseID); err != nil {
			return err
		}

		db := tx.Inventory.WithContext(ctx).UnderlyingDB()
		for _, item := range items {
			result := db.Exec(`
				UPDATE inventories SET reserved_qty = reserved_qty + ?
				WHERE warehouse_id = ? AND product_id = ? AND on_hand_qty - reserved_qty >= ?
			`, item.Quantity, input.FromWarehouseID, item.ProductID, item.Quantity)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return apierrors.ErrInsufficientStock
			}
			detail.Items = append(detail.Items, &model.InventoryTransferDetail{
				TransferID: detail.Transfer.ID,
				ProductID:  item.ProductID,
				Quantity:   item.Quantity,
			})
		}
		return tx.InventoryTransferDetail.WithContext(ctx).Create(detail.Items...)
	})
	if err != nil {
		if errors.Is(err, apierrors.ErrInventoryRequestConflict) {
			return r.transferByRequest(ctx, input, items)
		}
		return nil, err
	}

	return detail, nil
}

func (r *inventoryRepo) transferByRequest(ctx context.Context, input repo.CreateTransferInput, items []repo.TransferItemInput) (*repo.TransferDetail, error) {
	transfers := r.data.query.InventoryTransfer
	transfer, err := transfers.WithContext(ctx).Where(transfers.RequestID.Eq(input.RequestID)).First()
	if err != nil {
		return nil, err
	}
	if transfer.FromWarehouseID != input.FromWarehouseID || transfer.ToWarehouseID != input.ToWarehouseID {
		return nil, apierrors.ErrInventoryRequestConflict
	}
	detail, err := loadTransferDetail(ctx, r.data.query, transfer)
	if err != nil {
		return nil, err
	}
	if len(detail.Items) != len(items) {
		return nil, apierrors.ErrInventoryRequestConflict
	}
	for i, item := range items {
		if detail.Items[i].ProductID != item.ProductID || detail.Items[i].Quantity != item.Quantity {
			return nil, apierrors.ErrInventoryRequestConflict
		}
	}
	return detail, nil
}

func (r *inventoryRepo) ListTransfers(ctx context.Context, cursor int64, limit int, status *string) ([]*repo.TransferDetail, bool, error) {
	transfers := r.data.query.InventoryTransfer
	list := transfers.WithContext(ctx).Where(transfers.ID.Gt(cursor))
	if status != nil {
		list = list.Where(transfers.Status.Eq(*status))
	}
	headers, err := list.Order(transfers.ID.Asc()).Limit(limit + 1).Find()
	if err != nil {
		return nil, false, err
	}

	hasMore := len(headers) > limit
	if hasMore {
		headers = headers[:limit]
	}
	result := make([]*repo.TransferDetail, 0, len(headers))
	if len(headers) == 0 {
		return result, false, nil
	}

	ids := make([]int64, 0, len(headers))
	byID := make(map[int64]*repo.TransferDetail, len(headers))
	for _, header := range headers {
		detail := &repo.TransferDetail{Transfer: header, Items: []*model.InventoryTransferDetail{}}
		ids = append(ids, header.ID)
		byID[header.ID] = detail
		result = append(result, detail)
	}

	details := r.data.query.InventoryTransferDetail
	items, err := details.WithContext(ctx).Where(details.TransferID.In(ids...)).Order(details.ProductID.Asc()).Find()
	if err != nil {
		return nil, false, err
	}
	for _, item := range items {
		detail := byID[item.TransferID]
		detail.Items = append(detail.Items, item)
	}

	return result, hasMore, nil
}

func (r *inventoryRepo) GetTransferByID(ctx context.Context, id int64) (*repo.TransferDetail, error) {
	transfers := r.data.query.InventoryTransfer
	transfer, err := transfers.WithContext(ctx).Where(transfers.ID.Eq(id)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierrors.ErrInventoryTransferNotFound
		}
		return nil, err
	}
	return loadTransferDetail(ctx, r.data.query, transfer)
}

func (r *inventoryRepo) DispatchTransfer(ctx context.Context, id int64) (*repo.TransferDetail, error) {
	return r.changeTransfer(ctx, id, biz.TransferReserved, biz.TransferInTransit, func(tx *query.Query, detail *repo.TransferDetail) error {
		warehouseID := detail.Transfer.FromWarehouseID
		db := tx.Inventory.WithContext(ctx).UnderlyingDB()
		movements := make([]*model.InventoryMovement, 0, len(detail.Items))
		for _, item := range detail.Items {
			result := db.Exec(`
				UPDATE inventories SET on_hand_qty = on_hand_qty - ?, reserved_qty = reserved_qty - ?
				WHERE warehouse_id = ? AND product_id = ?
			`, item.Quantity, item.Quantity, warehouseID, item.ProductID)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return errors.New("reserved inventory row not found")
			}
			movements = append(movements, transferMovement(warehouseID, item, "transfer_dispatch", -item.Quantity))
		}
		return tx.InventoryMovement.WithContext(ctx).Create(movements...)
	})
}

func (r *inventoryRepo) ReceiveTransfer(ctx context.Context, id int64) (*repo.TransferDetail, error) {
	return r.changeTransfer(ctx, id, biz.TransferInTransit, biz.TransferReceived, func(tx *query.Query, detail *repo.TransferDetail) error {
		warehouseID := detail.Transfer.ToWarehouseID
		movements := make([]*model.InventoryMovement, 0, len(detail.Items))
		for _, item := range detail.Items {
			if err := addInventoryStock(ctx, tx, warehouseID, item.ProductID, item.Quantity); err != nil {
				return err
			}
			movements = append(movements, transferMovement(warehouseID, item, "transfer_receive", item.Quantity))
		}
		return tx.InventoryMovement.WithContext(ctx).Create(movements...)
	})
}

func (r *inventoryRepo) CancelTransfer(ctx context.Context, id int64) (*repo.TransferDetail, error) {
	return r.changeTransfer(ctx, id, biz.TransferReserved, biz.TransferCancelled, func(tx *query.Query, detail *repo.TransferDetail) error {
		db := tx.Inventory.WithContext(ctx).UnderlyingDB()
		for _, item := range detail.Items {
			result := db.Exec(`
				UPDATE inventories SET reserved_qty = reserved_qty - ?
				WHERE warehouse_id = ? AND product_id = ?
			`, item.Quantity, detail.Transfer.FromWarehouseID, item.ProductID)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return errors.New("reserved inventory row not found")
			}
		}
		return nil
	})
}

func (r *inventoryRepo) changeTransfer(ctx context.Context, id int64, from, to string, apply func(*query.Query, *repo.TransferDetail) error) (*repo.TransferDetail, error) {
	var detail *repo.TransferDetail
	err := query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		transfers := tx.InventoryTransfer
		transfer, err := transfers.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where(transfers.ID.Eq(id)).First()
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apierrors.ErrInventoryTransferNotFound
			}
			return err
		}

		// 已收货的调拨也已经完成出库，出库重试直接返回当前状态。
		completed := transfer.Status == to || (to == biz.TransferInTransit && transfer.Status == biz.TransferReceived)
		if !completed && transfer.Status != from {
			return apierrors.ErrInventoryTransferState
		}
		detail, err = loadTransferDetail(ctx, tx, transfer)
		if err != nil {
			return err
		}
		if completed {
			return nil
		}

		if err := apply(tx, detail); err != nil {
			return err
		}
		now := time.Now().Truncate(time.Second)
		_, err = transfers.WithContext(ctx).Where(transfers.ID.Eq(id)).
			UpdateColumnSimple(transfers.Status.Value(to), transfers.UpdatedAt.Value(now))
		if err != nil {
			return err
		}
		transfer.Status = to
		transfer.UpdatedAt = now
		return nil
	})
	if err != nil {
		return nil, err
	}

	return detail, nil
}

func loadTransferDetail(ctx context.Context, q *query.Query, transfer *model.InventoryTransfer) (*repo.TransferDetail, error) {
	details := q.InventoryTransferDetail
	items, err := details.WithContext(ctx).Where(details.TransferID.Eq(transfer.ID)).Order(details.ProductID.Asc()).Find()
	if err != nil {
		return nil, err
	}
	return &repo.TransferDetail{Transfer: transfer, Items: items}, nil
}

func addInventoryStock(ctx context.Context, tx *query.Query, warehouseID, productID, quantity int64) error {
	return tx.Inventory.WithContext(ctx).UnderlyingDB().Exec(`
		INSERT INTO inventories (warehouse_id, product_id, on_hand_qty) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE on_hand_qty = on_hand_qty + ?
	`, warehouseID, productID, quantity, quantity).Error
}

func (r *inventoryRepo) DeductForSale(ctx context.Context, warehouseID, productID, quantity, salesOrderDetailID int64, shippedAt time.Time) error {
	tx, err := requireTransaction(ctx)
	if err != nil {
		return err
	}
	db := tx.Inventory.WithContext(ctx).UnderlyingDB()
	result := db.Exec(`
		UPDATE inventories SET on_hand_qty = on_hand_qty - ?
		WHERE warehouse_id = ? AND product_id = ? AND on_hand_qty - reserved_qty >= ?
	`, quantity, warehouseID, productID, quantity)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apierrors.ErrInsufficientStock
	}

	return tx.InventoryMovement.WithContext(ctx).Create(&model.InventoryMovement{
		WarehouseID:        warehouseID,
		ProductID:          productID,
		SalesOrderDetailID: &salesOrderDetailID,
		Action:             "sales_ship",
		QuantityDelta:      -quantity,
		CreatedAt:          shippedAt,
	})
}

func (r *inventoryRepo) ReceiveForPurchase(ctx context.Context, warehouseID, productID, quantity, purchaseOrderDetailID int64, receivedAt time.Time) error {
	tx, err := requireTransaction(ctx)
	if err != nil {
		return err
	}
	if err := addInventoryStock(ctx, tx, warehouseID, productID, quantity); err != nil {
		return err
	}

	return tx.InventoryMovement.WithContext(ctx).Create(&model.InventoryMovement{
		WarehouseID:           warehouseID,
		ProductID:             productID,
		PurchaseOrderDetailID: &purchaseOrderDetailID,
		Action:                "purchase_receive",
		QuantityDelta:         quantity,
		CreatedAt:             receivedAt,
	})
}

func transferMovement(warehouseID int64, item *model.InventoryTransferDetail, action string, delta int64) *model.InventoryMovement {
	return &model.InventoryMovement{
		WarehouseID:    warehouseID,
		ProductID:      item.ProductID,
		TransferItemID: &item.ID,
		Action:         action,
		QuantityDelta:  delta,
		CreatedAt:      time.Now().Truncate(time.Second),
	}
}
