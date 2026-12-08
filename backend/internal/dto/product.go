package dto

import "supplypilot/internal/data/model"

type ProductIDRequest struct {
	ID int64 `uri:"id" binding:"gt=0"`
}

type CreateProductRequest struct {
	SKUCode  string   `json:"sku_code" binding:"required"`
	Name     string   `json:"name" binding:"required"`
	Category string   `json:"category" binding:"required"`
	Unit     string   `json:"unit" binding:"required"`
	UnitCost *float64 `json:"unit_cost" binding:"omitempty,gte=0"`
}

type UpdateProductRequest struct {
	Name     *string  `json:"name,omitempty"`
	Category *string  `json:"category,omitempty"`
	Unit     *string  `json:"unit,omitempty"`
	UnitCost *float64 `json:"unit_cost,omitempty" binding:"omitempty,gte=0"`
	Status   *int32   `json:"status,omitempty" binding:"omitempty,oneof=1 2"`
}

type ListProductsRequest struct {
	Cursor   int64 `form:"cursor" json:"cursor" binding:"gte=0"`
	PageSize *int  `form:"page_size" json:"page_size" binding:"omitempty,min=1,max=100"`
}

type ListProductsResponse struct {
	Items      []*model.Product `json:"items"`
	NextCursor string           `json:"next_cursor"`
	HasMore    bool             `json:"has_more"`
}
