package biz

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/data/model"
	"supplypilot/internal/dto"
	"supplypilot/internal/repo"
)

const (
	SalesOrderPending   = "pending"
	SalesOrderShipped   = "shipped"
	SalesOrderCancelled = "cancelled"
)

type SalesUsecase struct {
	sales     repo.SalesRepo
	inventory repo.SalesStockRepo
	inTx      func(context.Context, func(context.Context) error) error
}

func NewSalesUsecase(sales repo.SalesRepo, inventory repo.SalesStockRepo, inTx func(context.Context, func(context.Context) error) error) *SalesUsecase {
	return &SalesUsecase{sales: sales, inventory: inventory, inTx: inTx}
}

func (uc *SalesUsecase) CreateOrder(ctx context.Context, req dto.CreateSalesOrderRequest) (*dto.SalesOrderResponse, error) {
	items := make([]*model.SalesOrderDetail, 0, len(req.Items))
	seen := make(map[int64]struct{}, len(req.Items))
	for _, item := range req.Items {
		if _, exists := seen[item.ProductID]; exists {
			return nil, fmt.Errorf("%w: product %d occurs more than once", apierrors.ErrInvalidSalesInput, item.ProductID)
		}
		seen[item.ProductID] = struct{}{}
		items = append(items, &model.SalesOrderDetail{ProductID: item.ProductID, Quantity: item.Quantity})
	}

	order, details, err := uc.sales.CreateOrder(ctx, &model.SalesOrder{
		OrderNo:     req.OrderNo,
		WarehouseID: req.WarehouseID,
	}, items)
	if err != nil {
		return nil, err
	}
	return &dto.SalesOrderResponse{SalesOrder: order, Items: details}, nil
}

func (uc *SalesUsecase) ListOrders(ctx context.Context, req dto.ListSalesOrdersRequest) (*dto.ListSalesOrdersResponse, error) {
	limit := defaultPageSize
	if req.PageSize != nil {
		limit = *req.PageSize
	}

	orders, items, hasMore, err := uc.sales.ListOrders(ctx, req.Cursor, limit, req.WarehouseID, req.Status)
	if err != nil {
		return nil, err
	}
	itemsByOrder := make(map[int64][]*model.SalesOrderDetail, len(orders))
	for _, item := range items {
		itemsByOrder[item.OrderID] = append(itemsByOrder[item.OrderID], item)
	}

	response := &dto.ListSalesOrdersResponse{Items: make([]dto.SalesOrderResponse, 0, len(orders)), HasMore: hasMore}
	for _, order := range orders {
		response.Items = append(response.Items, dto.SalesOrderResponse{SalesOrder: order, Items: itemsByOrder[order.ID]})
	}
	if hasMore {
		response.NextCursor = strconv.FormatInt(orders[len(orders)-1].ID, 10)
	}
	return response, nil
}

func (uc *SalesUsecase) GetOrderByID(ctx context.Context, id int64) (*dto.SalesOrderResponse, error) {
	order, items, err := uc.sales.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &dto.SalesOrderResponse{SalesOrder: order, Items: items}, nil
}

func (uc *SalesUsecase) ShipOrder(ctx context.Context, id int64) (*dto.SalesOrderResponse, error) {
	var response *dto.SalesOrderResponse
	err := uc.inTx(ctx, func(txCtx context.Context) error {
		order, err := uc.sales.GetOrderForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		shipped := order.Status == SalesOrderShipped
		if !shipped && order.Status != SalesOrderPending {
			return apierrors.ErrSalesOrderState
		}

		items, err := uc.sales.GetOrderItems(txCtx, id)
		if err != nil {
			return err
		}
		response = &dto.SalesOrderResponse{SalesOrder: order, Items: items}
		if shipped {
			return nil
		}

		shippedAt := time.Now().Truncate(time.Second)
		// 明细按商品 ID 升序，和调拨采用相同的库存锁顺序。
		for _, item := range items {
			if err := uc.inventory.DeductForSale(txCtx, order.WarehouseID, item.ProductID, item.Quantity, item.ID, shippedAt); err != nil {
				return err
			}
		}
		if err := uc.sales.MarkOrderShipped(txCtx, id, shippedAt); err != nil {
			return err
		}
		order.Status = SalesOrderShipped
		order.ShippedAt = &shippedAt
		return nil
	})
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (uc *SalesUsecase) CancelOrder(ctx context.Context, id int64) (*dto.SalesOrderResponse, error) {
	order, items, err := uc.sales.CancelOrder(ctx, id)
	if err != nil {
		return nil, err
	}
	return &dto.SalesOrderResponse{SalesOrder: order, Items: items}, nil
}

func (uc *SalesUsecase) SummarizeSales(ctx context.Context, req dto.SummarizeSalesRequest) ([]repo.SalesSummaryItem, error) {
	if !req.From.Before(req.To) {
		return nil, fmt.Errorf("%w: from must be before to", apierrors.ErrInvalidSalesInput)
	}
	return uc.sales.SummarizeSales(ctx, req.From, req.To, req.WarehouseID, req.ProductID)
}
