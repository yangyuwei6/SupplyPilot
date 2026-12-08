package data

import (
	"context"
	"errors"
	"math"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"supplypilot/internal/apierrors"
	"supplypilot/internal/data/model"
	"supplypilot/internal/data/query"
	"supplypilot/internal/repo"
)

type productRepo struct {
	data *Data
}

func NewProductRepo(data *Data) repo.ProductRepo {
	return &productRepo{data: data}
}

// Create 创建商品并读回数据库生成的字段。
func (r *productRepo) Create(ctx context.Context, product *model.Product) (*model.Product, error) {
	var created *model.Product
	err := query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		products := tx.Product.WithContext(ctx)
		if err := products.Create(product); err != nil {
			return err
		}

		stored, err := products.Where(tx.Product.ID.Eq(product.ID)).First()
		if err != nil {
			return err
		}
		created = stored
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apierrors.ErrProductSKUConflict
		}
		return nil, err
	}

	return created, nil
}

// GetByID 根据 ID 查询商品。
func (r *productRepo) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	products := r.data.query.Product
	product, err := products.WithContext(ctx).Where(products.ID.Eq(id)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierrors.ErrProductNotFound
		}
		return nil, err
	}

	return product, nil
}

// GetBySKUCode 根据 SKU 编码查询商品。
func (r *productRepo) GetBySKUCode(ctx context.Context, skuCode string) (*model.Product, error) {
	products := r.data.query.Product
	product, err := products.WithContext(ctx).Where(products.SkuCode.Eq(skuCode)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierrors.ErrProductNotFound
		}
		return nil, err
	}

	return product, nil
}

// List 按 ID 升序查询游标之后的商品。
func (r *productRepo) List(ctx context.Context, cursor int64, limit int) ([]*model.Product, bool, error) {
	if limit < 1 || limit == math.MaxInt {
		return nil, false, errors.New("product page size out of range")
	}

	product := r.data.query.Product
	items, err := product.WithContext(ctx).
		Where(product.ID.Gt(cursor)).
		Order(product.ID.Asc()).
		Limit(limit + 1).
		Find()
	if err != nil {
		return nil, false, err
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return items, hasMore, nil
}

// Update 按 ID 保存请求提供的商品字段。
func (r *productRepo) Update(ctx context.Context, id int64, changes map[string]any) error {
	if len(changes) == 0 {
		return errors.New("no product fields to update")
	}

	p := r.data.query.Product
	result, err := p.WithContext(ctx).Where(p.ID.Eq(id)).Updates(changes)
	if err != nil {
		return err
	}
	if result.RowsAffected > 0 {
		return nil
	}

	count, err := p.WithContext(ctx).Where(p.ID.Eq(id)).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return apierrors.ErrProductNotFound
	}

	return nil
}

// Delete 按 ID 删除没有库存、销售或采购引用的商品。
func (r *productRepo) Delete(ctx context.Context, id int64) error {
	return query.Use(r.data.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		products := tx.Product
		product := products.WithContext(ctx).Where(products.ID.Eq(id))
		if _, err := product.Select(products.ID).Clauses(clause.Locking{Strength: "UPDATE"}).First(); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apierrors.ErrProductNotFound
			}
			return err
		}

		var referenced bool
		err := product.UnderlyingDB().Raw(`
			SELECT EXISTS (SELECT 1 FROM inventories WHERE product_id = ?)
				OR EXISTS (SELECT 1 FROM inventory_transfer_details WHERE product_id = ?)
				OR EXISTS (SELECT 1 FROM inventory_movements WHERE product_id = ?)
				OR EXISTS (SELECT 1 FROM sales_order_details WHERE product_id = ?)
				OR EXISTS (SELECT 1 FROM purchase_order_details WHERE product_id = ?)
		`, id, id, id, id, id).Scan(&referenced).Error
		if err != nil {
			return err
		}
		if referenced {
			return apierrors.ErrProductInUse
		}

		if _, err := product.Delete(); err != nil {
			return err
		}
		return nil
	})
}

func lockProducts(ctx context.Context, tx *query.Query, ids ...int64) error {
	products := tx.Product
	items, err := products.WithContext(ctx).Select(products.ID).Where(products.ID.In(ids...)).
		Order(products.ID.Asc()).Clauses(clause.Locking{Strength: "SHARE"}).Find()
	if err != nil {
		return err
	}
	if len(items) != len(ids) {
		return apierrors.ErrProductNotFound
	}
	return nil
}
