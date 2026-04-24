package service

import (
	"context"
	"errors"
	"strings"

	"svc-repo/internal/product"
	"svc-repo/internal/shared/paging"
)

type Repository interface {
	Create(ctx context.Context, p product.Product) (product.Product, error)
	GetByID(ctx context.Context, id uint) (product.Product, error)
	GetBySKU(ctx context.Context, sku string) (product.Product, error)
	Update(ctx context.Context, id uint, patch Patch) (product.Product, error)
	List(ctx context.Context, params ListParams) ([]product.Product, error)
	Delete(ctx context.Context, id uint) error
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	Name       string
	SKU        string
	PriceCents int64
}

func (in CreateInput) validate() error {
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(in.SKU) == "" {
		return errors.New("sku is required")
	}
	if in.PriceCents < 0 {
		return errors.New("price_cents must be >= 0")
	}
	return nil
}

func (s *Service) Create(ctx context.Context, in CreateInput) (product.Product, error) {
	if err := in.validate(); err != nil {
		return product.Product{}, err
	}

	if _, err := s.repo.GetBySKU(ctx, strings.TrimSpace(in.SKU)); err == nil {
		return product.Product{}, ErrSKUConflict
	} else if !errors.Is(err, ErrNotFound) {
		return product.Product{}, err
	}

	return s.repo.Create(ctx, product.Product{
		Name:       strings.TrimSpace(in.Name),
		SKU:        strings.TrimSpace(in.SKU),
		PriceCents: in.PriceCents,
	})
}

type PatchInput struct {
	Name       *string
	SKU        *string
	PriceCents *int64
}

type Patch struct {
	Name       *string
	SKU        *string
	PriceCents *int64
}

func (in PatchInput) toPatch() (Patch, error) {
	var patch Patch

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return Patch{}, errors.New("name cannot be empty")
		}
		patch.Name = &name
	}

	if in.SKU != nil {
		sku := strings.TrimSpace(*in.SKU)
		if sku == "" {
			return Patch{}, errors.New("sku cannot be empty")
		}
		patch.SKU = &sku
	}

	if in.PriceCents != nil {
		if *in.PriceCents < 0 {
			return Patch{}, errors.New("price_cents must be >= 0")
		}
		patch.PriceCents = in.PriceCents
	}

	if patch.Name == nil && patch.SKU == nil && patch.PriceCents == nil {
		return Patch{}, errors.New("patch must set at least one field")
	}

	return patch, nil
}

func (s *Service) Patch(ctx context.Context, id uint, in PatchInput) (product.Product, error) {
	patch, err := in.toPatch()
	if err != nil {
		return product.Product{}, err
	}

	if patch.SKU != nil {
		existing, err := s.repo.GetBySKU(ctx, *patch.SKU)
		if err == nil && existing.ID != id {
			return product.Product{}, ErrSKUConflict
		}
		if err != nil && !errors.Is(err, ErrNotFound) {
			return product.Product{}, err
		}
	}

	return s.repo.Update(ctx, id, patch)
}

type ListInput struct {
	Query    string
	MinPrice *int64
	MaxPrice *int64
	Limit    int
	Offset   int
}

type ListParams struct {
	Query    string
	MinPrice *int64
	MaxPrice *int64
	Limit    int
	Offset   int
}

func (in ListInput) validate() error {
	if in.Limit < 0 {
		return errors.New("limit must be >= 0")
	}
	if in.Offset < 0 {
		return errors.New("offset must be >= 0")
	}
	if in.MinPrice != nil && *in.MinPrice < 0 {
		return errors.New("min_price must be >= 0")
	}
	if in.MaxPrice != nil && *in.MaxPrice < 0 {
		return errors.New("max_price must be >= 0")
	}
	if in.MinPrice != nil && in.MaxPrice != nil && *in.MinPrice > *in.MaxPrice {
		return errors.New("min_price must be <= max_price")
	}
	return nil
}

func (s *Service) List(ctx context.Context, in ListInput) ([]product.Product, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}

	cfg := paging.DefaultConfig()
	limit := in.Limit
	if limit == 0 {
		limit = cfg.DefaultLimit
	} else if limit > cfg.MaxLimit {
		limit = cfg.MaxLimit
	}

	return s.repo.List(ctx, ListParams{
		Query:    strings.TrimSpace(in.Query),
		MinPrice: in.MinPrice,
		MaxPrice: in.MaxPrice,
		Limit:    limit,
		Offset:   in.Offset,
	})
}

func (s *Service) Get(ctx context.Context, id uint) (product.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
