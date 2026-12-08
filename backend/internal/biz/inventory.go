package biz

import (
	"context"
	"fmt"
	"strconv"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/data/model"
	"supplypilot/internal/dto"
	"supplypilot/internal/repo"
)

const (
	TransferReserved  = "reserved"
	TransferInTransit = "in_transit"
	TransferReceived  = "received"
	TransferCancelled = "cancelled"
)

type InventoryUsecase struct {
	inventory repo.InventoryRepo
}

func NewInventoryUsecase(inventory repo.InventoryRepo) *InventoryUsecase {
	return &InventoryUsecase{inventory: inventory}
}

func (uc *InventoryUsecase) ListStocks(ctx context.Context, req dto.ListStocksRequest) (*dto.ListStocksResponse, error) {
	limit := defaultPageSize
	if req.PageSize != nil {
		limit = *req.PageSize
	}

	stocks, hasMore, err := uc.inventory.ListStocks(ctx, req.Cursor, limit, req.WarehouseID, req.ProductID)
	if err != nil {
		return nil, err
	}

	response := &dto.ListStocksResponse{
		Items:   make([]dto.InventoryStockResponse, 0, len(stocks)),
		HasMore: hasMore,
	}
	for _, stock := range stocks {
		response.Items = append(response.Items, dto.InventoryStockResponse{
			Inventory:    stock,
			AvailableQty: stock.OnHandQty - stock.ReservedQty,
		})
	}
	if hasMore {
		response.NextCursor = strconv.FormatInt(stocks[len(stocks)-1].ID, 10)
	}
	return response, nil
}

func (uc *InventoryUsecase) ReceiveOpeningStock(ctx context.Context, req dto.ReceiveOpeningStockRequest) (*model.InventoryMovement, bool, error) {
	return uc.inventory.ReceiveOpeningStock(ctx, req.RequestID, req.WarehouseID, req.ProductID, req.Quantity)
}

func (uc *InventoryUsecase) CreateTransfer(ctx context.Context, req dto.CreateTransferRequest) (*dto.InventoryTransferResponse, error) {
	if req.FromWarehouseID == req.ToWarehouseID {
		return nil, fmt.Errorf("%w: source and destination warehouses must differ", apierrors.ErrInvalidInventoryInput)
	}

	items := make([]repo.TransferItemInput, 0, len(req.Items))
	seen := make(map[int64]struct{}, len(req.Items))
	for _, item := range req.Items {
		if _, exists := seen[item.ProductID]; exists {
			return nil, fmt.Errorf("%w: product %d occurs more than once", apierrors.ErrInvalidInventoryInput, item.ProductID)
		}
		seen[item.ProductID] = struct{}{}
		items = append(items, repo.TransferItemInput{ProductID: item.ProductID, Quantity: item.Quantity})
	}

	detail, err := uc.inventory.CreateTransfer(ctx, repo.CreateTransferInput{
		RequestID:       req.RequestID,
		FromWarehouseID: req.FromWarehouseID,
		ToWarehouseID:   req.ToWarehouseID,
		Items:           items,
	})
	if err != nil {
		return nil, err
	}

	response := transferResponse(detail)
	return &response, nil
}

func (uc *InventoryUsecase) ListTransfers(ctx context.Context, req dto.ListTransfersRequest) (*dto.ListTransfersResponse, error) {
	limit := defaultPageSize
	if req.PageSize != nil {
		limit = *req.PageSize
	}

	transfers, hasMore, err := uc.inventory.ListTransfers(ctx, req.Cursor, limit, req.Status)
	if err != nil {
		return nil, err
	}

	response := &dto.ListTransfersResponse{
		Items:   make([]dto.InventoryTransferResponse, 0, len(transfers)),
		HasMore: hasMore,
	}
	for _, detail := range transfers {
		response.Items = append(response.Items, transferResponse(detail))
	}
	if hasMore {
		response.NextCursor = strconv.FormatInt(transfers[len(transfers)-1].Transfer.ID, 10)
	}
	return response, nil
}

func (uc *InventoryUsecase) GetTransferByID(ctx context.Context, id int64) (*dto.InventoryTransferResponse, error) {
	detail, err := uc.inventory.GetTransferByID(ctx, id)
	if err != nil {
		return nil, err
	}
	response := transferResponse(detail)
	return &response, nil
}

func (uc *InventoryUsecase) DispatchTransfer(ctx context.Context, id int64) (*dto.InventoryTransferResponse, error) {
	detail, err := uc.inventory.DispatchTransfer(ctx, id)
	if err != nil {
		return nil, err
	}
	response := transferResponse(detail)
	return &response, nil
}

func (uc *InventoryUsecase) ReceiveTransfer(ctx context.Context, id int64) (*dto.InventoryTransferResponse, error) {
	detail, err := uc.inventory.ReceiveTransfer(ctx, id)
	if err != nil {
		return nil, err
	}
	response := transferResponse(detail)
	return &response, nil
}

func (uc *InventoryUsecase) CancelTransfer(ctx context.Context, id int64) (*dto.InventoryTransferResponse, error) {
	detail, err := uc.inventory.CancelTransfer(ctx, id)
	if err != nil {
		return nil, err
	}
	response := transferResponse(detail)
	return &response, nil
}

func transferResponse(detail *repo.TransferDetail) dto.InventoryTransferResponse {
	return dto.InventoryTransferResponse{InventoryTransfer: detail.Transfer, Items: detail.Items}
}
