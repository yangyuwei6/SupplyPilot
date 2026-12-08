package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"supplypilot/internal/biz"
	"supplypilot/internal/dto"
)

type InventoryHandler struct {
	inventory *biz.InventoryUsecase
}

func NewInventoryHandler(inventory *biz.InventoryUsecase) *InventoryHandler {
	return &InventoryHandler{inventory: inventory}
}

func (h *InventoryHandler) ListStocks(c *gin.Context) {
	var req dto.ListStocksRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page, err := h.inventory.ListStocks(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *InventoryHandler) ReceiveOpeningStock(c *gin.Context) {
	var req dto.ReceiveOpeningStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	movement, created, err := h.inventory.ReceiveOpeningStock(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, movement)
}

func (h *InventoryHandler) CreateTransfer(c *gin.Context) {
	var req dto.CreateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	transfer, err := h.inventory.CreateTransfer(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}

func (h *InventoryHandler) ListTransfers(c *gin.Context) {
	var req dto.ListTransfersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page, err := h.inventory.ListTransfers(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *InventoryHandler) GetTransferByID(c *gin.Context) {
	var path dto.TransferIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transfer ID"})
		return
	}

	transfer, err := h.inventory.GetTransferByID(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}

func (h *InventoryHandler) DispatchTransfer(c *gin.Context) {
	var path dto.TransferIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transfer ID"})
		return
	}

	transfer, err := h.inventory.DispatchTransfer(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}

func (h *InventoryHandler) ReceiveTransfer(c *gin.Context) {
	var path dto.TransferIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transfer ID"})
		return
	}

	transfer, err := h.inventory.ReceiveTransfer(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}

func (h *InventoryHandler) CancelTransfer(c *gin.Context) {
	var path dto.TransferIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transfer ID"})
		return
	}

	transfer, err := h.inventory.CancelTransfer(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}
