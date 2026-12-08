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

const defaultPageSize = 20

type ProductUsecase struct {
	products repo.ProductRepo
}

func NewProductUsecase(products repo.ProductRepo) *ProductUsecase {
	return &ProductUsecase{products: products}
}

func (uc *ProductUsecase) Create(ctx context.Context, req dto.CreateProductRequest) (*model.Product, error) {
	product := &model.Product{
		SkuCode:  req.SKUCode,
		Name:     req.Name,
		Category: req.Category,
		Unit:     req.Unit,
	}
	if req.UnitCost != nil {
		product.UnitCost = *req.UnitCost
	}
	return uc.products.Create(ctx, product)
}

func (uc *ProductUsecase) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	return uc.products.GetByID(ctx, id)
}

func (uc *ProductUsecase) List(ctx context.Context, req dto.ListProductsRequest) (*dto.ListProductsResponse, error) {
	limit := defaultPageSize
	if req.PageSize != nil {
		limit = *req.PageSize
	}

	items, hasMore, err := uc.products.List(ctx, req.Cursor, limit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*model.Product{}
	}

	response := &dto.ListProductsResponse{Items: items, HasMore: hasMore}
	if hasMore {
		response.NextCursor = strconv.FormatInt(items[len(items)-1].ID, 10)
	}
	return response, nil
}

func (uc *ProductUsecase) Update(ctx context.Context, id int64, req dto.UpdateProductRequest) error {
	changes := make(map[string]any, 5)
	if req.Name != nil {
		changes["name"] = *req.Name
	}
	if req.Category != nil {
		changes["category"] = *req.Category
	}
	if req.Unit != nil {
		changes["unit"] = *req.Unit
	}
	if req.UnitCost != nil {
		changes["unit_cost"] = *req.UnitCost
	}
	if req.Status != nil {
		changes["status"] = *req.Status
	}
	if len(changes) == 0 {
		return fmt.Errorf("%w: at least one editable field is required", apierrors.ErrInvalidProductInput)
	}

	return uc.products.Update(ctx, id, changes)
}

func (uc *ProductUsecase) Delete(ctx context.Context, id int64) error {
	return uc.products.Delete(ctx, id)
}
