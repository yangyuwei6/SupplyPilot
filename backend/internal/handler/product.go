package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"supplypilot/internal/biz"
	"supplypilot/internal/dto"
)

type ProductHandler struct {
	products *biz.ProductUsecase
}

func NewProductHandler(products *biz.ProductUsecase) *ProductHandler {
	return &ProductHandler{products: products}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.products.Create(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	var path dto.ProductIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product ID"})
		return
	}

	product, err := h.products.GetByID(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) List(c *gin.Context) {
	var req dto.ListProductsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page, err := h.products.List(c.Request.Context(), req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *ProductHandler) Update(c *gin.Context) {
	var path dto.ProductIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product ID"})
		return
	}

	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.products.Update(c.Request.Context(), path.ID, req)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	var path dto.ProductIDRequest
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product ID"})
		return
	}
	err := h.products.Delete(c.Request.Context(), path.ID)
	if err != nil {
		writeAPIError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
