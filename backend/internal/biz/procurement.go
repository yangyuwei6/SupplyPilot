package biz

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/data/model"
	"supplypilot/internal/dto"
	"supplypilot/internal/repo"
)

const (
	PurchaseOrderPending   = "pending"
	purchaseOrderReceived  = "received"
	purchaseOrderCancelled = "cancelled"
)

type ProcurementUsecase struct {
	procurement repo.ProcurementRepo
	inventory   repo.PurchaseStockRepo
	inTx        func(context.Context, func(context.Context) error) error
}

func NewProcurementUsecase(procurement repo.ProcurementRepo, inventory repo.PurchaseStockRepo, inTx func(context.Context, func(context.Context) error) error) *ProcurementUsecase {
	return &ProcurementUsecase{procurement: procurement, inventory: inventory, inTx: inTx}
}

func (uc *ProcurementUsecase) CreateOrder(ctx context.Context, req dto.CreatePurchaseOrderRequest) (*dto.PurchaseOrderResponse, error) {
	items := make([]*model.PurchaseOrderDetail, 0, len(req.Items))
	seen := make(map[int64]struct{}, len(req.Items))
	for _, item := range req.Items {
		if _, exists := seen[item.ProductID]; exists {
			return nil, fmt.Errorf("%w: product %d occurs more than once", apierrors.ErrInvalidProcurementInput, item.ProductID)
		}
		seen[item.ProductID] = struct{}{}
		unitPrice := *item.UnitPrice
		if math.Round(unitPrice*100)/100 != unitPrice {
			return nil, fmt.Errorf("%w: unit_price must have at most two decimal places", apierrors.ErrInvalidProcurementInput)
		}
		items = append(items, &model.PurchaseOrderDetail{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: unitPrice,
		})
	}

	order, details, err := uc.procurement.CreateOrder(ctx, &model.PurchaseOrder{
		OrderNo:      req.OrderNo,
		WarehouseID:  req.WarehouseID,
		SupplierName: req.SupplierName,
		Status:       PurchaseOrderPending,
		ExpectedAt:   req.ExpectedAt.Truncate(time.Second),
	}, items)
	if err != nil {
		return nil, err
	}
	return &dto.PurchaseOrderResponse{PurchaseOrder: order, Items: details}, nil
}

func (uc *ProcurementUsecase) ListOrders(ctx context.Context, req dto.ListPurchaseOrdersRequest) (*dto.ListPurchaseOrdersResponse, error) {
	limit := defaultPageSize
	if req.PageSize != nil {
		limit = *req.PageSize
	}
	orders, items, hasMore, err := uc.procurement.ListOrders(ctx, req.Cursor, limit, req.WarehouseID, req.Status)
	if err != nil {
		return nil, err
	}

	itemsByOrder := make(map[int64][]*model.PurchaseOrderDetail, len(orders))
	for _, item := range items {
		itemsByOrder[item.OrderID] = append(itemsByOrder[item.OrderID], item)
	}

	response := &dto.ListPurchaseOrdersResponse{Items: make([]dto.PurchaseOrderResponse, 0, len(orders)), HasMore: hasMore}
	for _, order := range orders {
		response.Items = append(response.Items, dto.PurchaseOrderResponse{PurchaseOrder: order, Items: itemsByOrder[order.ID]})
	}
	if hasMore {
		response.NextCursor = strconv.FormatInt(orders[len(orders)-1].ID, 10)
	}
	return response, nil
}

func (uc *ProcurementUsecase) GetOrderByID(ctx context.Context, id int64) (*dto.PurchaseOrderResponse, error) {
	order, items, err := uc.procurement.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &dto.PurchaseOrderResponse{PurchaseOrder: order, Items: items}, nil
}

func (uc *ProcurementUsecase) UpdateOrder(ctx context.Context, id int64, req dto.UpdatePurchaseOrderRequest) (*dto.PurchaseOrderResponse, error) {
	updated, err := uc.procurement.Update(ctx, id, map[string]any{"expected_at": req.ExpectedAt.Truncate(time.Second)})
	if err != nil {
		return nil, err
	}

	order, err := uc.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !updated && order.Status != PurchaseOrderPending {
		return nil, apierrors.ErrPurchaseOrderState
	}
	return order, nil
}

func (uc *ProcurementUsecase) ReceivePurchaseOrder(ctx context.Context, id int64) (*dto.PurchaseOrderResponse, error) {
	var order *dto.PurchaseOrderResponse
	err := uc.inTx(ctx, func(txCtx context.Context) error {
		receivedAt := time.Now().Truncate(time.Second)
		// 只有成功将待收货订单改为已收货的请求才增加库存。
		updated, err := uc.procurement.Update(txCtx, id, map[string]any{
			"status":      purchaseOrderReceived,
			"received_at": receivedAt,
		})
		if err != nil {
			return err
		}

		order, err = uc.GetOrderByID(txCtx, id)
		if err != nil {
			return err
		}
		if order.Status != purchaseOrderReceived {
			return apierrors.ErrPurchaseOrderState
		}
		if !updated {
			return nil
		}

		// 明细按商品 ID 升序，和销售出库、调拨采用相同的库存锁顺序。
		for _, item := range order.Items {
			if err := uc.inventory.ReceiveForPurchase(txCtx, order.WarehouseID, item.ProductID, item.Quantity, item.ID, receivedAt); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (uc *ProcurementUsecase) CancelOrder(ctx context.Context, id int64) (*dto.PurchaseOrderResponse, error) {
	if _, err := uc.procurement.Update(ctx, id, map[string]any{"status": purchaseOrderCancelled}); err != nil {
		return nil, err
	}

	order, err := uc.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order.Status != purchaseOrderCancelled {
		return nil, apierrors.ErrPurchaseOrderState
	}
	return order, nil
}
