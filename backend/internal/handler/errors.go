package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"supplypilot/internal/apierrors"
)

func writeAPIError(c *gin.Context, err error) {
	if errors.Is(err, apierrors.ErrInvalidProductInput) || errors.Is(err, apierrors.ErrInvalidWarehouseInput) ||
		errors.Is(err, apierrors.ErrInvalidInventoryInput) || errors.Is(err, apierrors.ErrInvalidSalesInput) ||
		errors.Is(err, apierrors.ErrInvalidProcurementInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrProductNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": apierrors.ErrProductNotFound.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrProductSKUConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": apierrors.ErrProductSKUConflict.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrWarehouseNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": apierrors.ErrWarehouseNotFound.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrWarehouseCodeConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": apierrors.ErrWarehouseCodeConflict.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrInventoryTransferNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": apierrors.ErrInventoryTransferNotFound.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrSalesOrderNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": apierrors.ErrSalesOrderNotFound.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrPurchaseOrderNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": apierrors.ErrPurchaseOrderNotFound.Error()})
		return
	}
	if errors.Is(err, apierrors.ErrInsufficientStock) || errors.Is(err, apierrors.ErrInventoryRequestConflict) ||
		errors.Is(err, apierrors.ErrInventoryTransferState) || errors.Is(err, apierrors.ErrProductInUse) ||
		errors.Is(err, apierrors.ErrSalesOrderNoConflict) || errors.Is(err, apierrors.ErrSalesOrderState) ||
		errors.Is(err, apierrors.ErrPurchaseOrderNoConflict) || errors.Is(err, apierrors.ErrPurchaseOrderState) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
