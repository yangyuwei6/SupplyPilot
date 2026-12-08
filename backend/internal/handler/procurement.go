package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"supplypilot/internal/biz"
	"supplypilot/internal/dto"
)

type ProcurementHandler struct {
	procurement *biz.ProcurementUsecase
}

func NewProcurementHandler(procurement *biz.ProcurementUsecase) *ProcurementHandler {
	return &ProcurementHandler{procurement: procurement}
}

func (h *ProcurementHandler) CreateOrder(c *gin.Context) {
	var req dto.CreatePurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.procurement.CreateOrder(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *ProcurementHandler) ListOrders(c *gin.Context) {
	var req dto.ListPurchaseOrdersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page, err := h.procurement.ListOrders(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *ProcurementHandler) GetOrderByID(c *gin.Context) {
	var path dto.PurchaseOrderIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid purchase order ID"})
		return
	}

	order, err := h.procurement.GetOrderByID(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *ProcurementHandler) UpdateOrder(c *gin.Context) {
	var path dto.PurchaseOrderIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid purchase order ID"})
		return
	}
	var req dto.UpdatePurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.procurement.UpdateOrder(c.Request.Context(), path.ID, req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *ProcurementHandler) ReceivePurchaseOrder(c *gin.Context) {
	var path dto.PurchaseOrderIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid purchase order ID"})
		return
	}

	order, err := h.procurement.ReceivePurchaseOrder(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *ProcurementHandler) CancelOrder(c *gin.Context) {
	var path dto.PurchaseOrderIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid purchase order ID"})
		return
	}

	order, err := h.procurement.CancelOrder(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}
