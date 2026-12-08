package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"supplypilot/internal/biz"
	"supplypilot/internal/dto"
)

type WarehouseHandler struct {
	warehouses *biz.WarehouseUsecase
}

func NewWarehouseHandler(warehouses *biz.WarehouseUsecase) *WarehouseHandler {
	return &WarehouseHandler{warehouses: warehouses}
}

func (h *WarehouseHandler) Create(c *gin.Context) {
	var req dto.CreateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	warehouse, err := h.warehouses.Create(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusCreated, warehouse)
}

func (h *WarehouseHandler) GetByID(c *gin.Context) {
	var path dto.WarehouseIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid warehouse ID"})
		return
	}

	warehouse, err := h.warehouses.GetByID(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, warehouse)
}

func (h *WarehouseHandler) List(c *gin.Context) {
	var req dto.ListWarehousesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page, err := h.warehouses.List(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *WarehouseHandler) Update(c *gin.Context) {
	var path dto.WarehouseIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid warehouse ID"})
		return
	}

	var req dto.UpdateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.warehouses.Update(c.Request.Context(), path.ID, req); err != nil {
		writeAPIError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
