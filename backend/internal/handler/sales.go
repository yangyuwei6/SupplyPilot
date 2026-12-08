package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"supplypilot/internal/biz"
	"supplypilot/internal/dto"
)

type SalesHandler struct {
	sales *biz.SalesUsecase
}

func NewSalesHandler(sales *biz.SalesUsecase) *SalesHandler {
	return &SalesHandler{sales: sales}
}

func (h *SalesHandler) CreateOrder(c *gin.Context) {
	var req dto.CreateSalesOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.sales.CreateOrder(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *SalesHandler) ListOrders(c *gin.Context) {
	var req dto.ListSalesOrdersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page, err := h.sales.ListOrders(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *SalesHandler) GetOrderByID(c *gin.Context) {
	var path dto.SalesOrderIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sales order ID"})
		return
	}

	order, err := h.sales.GetOrderByID(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *SalesHandler) ShipOrder(c *gin.Context) {
	var path dto.SalesOrderIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sales order ID"})
		return
	}

	order, err := h.sales.ShipOrder(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *SalesHandler) CancelOrder(c *gin.Context) {
	var path dto.SalesOrderIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sales order ID"})
		return
	}

	order, err := h.sales.CancelOrder(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *SalesHandler) SummarizeSales(c *gin.Context) {
	var req dto.SummarizeSalesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	items, err := h.sales.SummarizeSales(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}
