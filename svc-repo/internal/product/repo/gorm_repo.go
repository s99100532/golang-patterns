package repo

import (
	"context"
	"errors"
	"strings"

	"svc-repo/internal/product"
	"svc-repo/internal/product/service"

	"gorm.io/gorm"
)

type GormRepo struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepo {
	return &GormRepo{db: db}
}

func (r *GormRepo) Create(ctx context.Context, p product.Product) (product.Product, error) {
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		if isUniqueViolation(err) {
			return product.Product{}, service.ErrSKUConflict
		}
		return product.Product{}, err
	}
	return p, nil
}

func (r *GormRepo) GetByID(ctx context.Context, id uint) (product.Product, error) {
	var p product.Product
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return product.Product{}, service.ErrNotFound
		}
		return product.Product{}, err
	}
	return p, nil
}

func (r *GormRepo) GetBySKU(ctx context.Context, sku string) (product.Product, error) {
	var p product.Product
	if err := r.db.WithContext(ctx).Where("sku = ?", sku).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return product.Product{}, service.ErrNotFound
		}
		return product.Product{}, err
	}
	return p, nil
}

func (r *GormRepo) Update(ctx context.Context, id uint, patch service.Patch) (product.Product, error) {
	var p product.Product
	tx := r.db.WithContext(ctx)

	if err := tx.First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return product.Product{}, service.ErrNotFound
		}
		return product.Product{}, err
	}

	updates := map[string]any{}
	if patch.Name != nil {
		updates["name"] = *patch.Name
	}
	if patch.SKU != nil {
		updates["sku"] = *patch.SKU
	}
	if patch.PriceCents != nil {
		updates["price_cents"] = *patch.PriceCents
	}

	if len(updates) == 0 {
		return p, nil
	}

	if err := tx.Model(&p).Updates(updates).Error; err != nil {
		if isUniqueViolation(err) {
			return product.Product{}, service.ErrSKUConflict
		}
		return product.Product{}, err
	}

	if err := tx.First(&p, id).Error; err != nil {
		return product.Product{}, err
	}
	return p, nil
}

func (r *GormRepo) List(ctx context.Context, params service.ListParams) ([]product.Product, error) {
	var out []product.Product
	tx := r.db.WithContext(ctx).Model(&product.Product{})

	if q := strings.TrimSpace(params.Query); q != "" {
		like := "%" + q + "%"
		tx = tx.Where("name LIKE ? OR sku LIKE ?", like, like)
	}
	if params.MinPrice != nil {
		tx = tx.Where("price_cents >= ?", *params.MinPrice)
	}
	if params.MaxPrice != nil {
		tx = tx.Where("price_cents <= ?", *params.MaxPrice)
	}

	tx = tx.Order("id asc").Limit(params.Limit).Offset(params.Offset)
	if err := tx.Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *GormRepo) Delete(ctx context.Context, id uint) error {
	tx := r.db.WithContext(ctx).Delete(&product.Product{}, id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "unique")
}
