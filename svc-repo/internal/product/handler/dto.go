package handler

import (
	"errors"
	"strings"
	"time"

	"svc-repo/internal/product"
)

type createProductRequest struct {
	Name       string `json:"name"`
	SKU        string `json:"sku"`
	PriceCents int64  `json:"price_cents"`
}

func (r createProductRequest) validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(r.SKU) == "" {
		return errors.New("sku is required")
	}
	if r.PriceCents < 0 {
		return errors.New("price_cents must be >= 0")
	}
	return nil
}

type patchProductRequest struct {
	Name       *string `json:"name"`
	SKU        *string `json:"sku"`
	PriceCents *int64  `json:"price_cents"`
}

func (r patchProductRequest) validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.SKU != nil && strings.TrimSpace(*r.SKU) == "" {
		return errors.New("sku cannot be empty")
	}
	if r.PriceCents != nil && *r.PriceCents < 0 {
		return errors.New("price_cents must be >= 0")
	}
	if r.Name == nil && r.SKU == nil && r.PriceCents == nil {
		return errors.New("patch must set at least one field")
	}
	return nil
}

type productResponse struct {
	ID         uint      `json:"id"`
	Name       string    `json:"name"`
	SKU        string    `json:"sku"`
	PriceCents int64     `json:"price_cents"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func newProductResponse(p product.Product) productResponse {
	return productResponse{
		ID:         p.ID,
		Name:       p.Name,
		SKU:        p.SKU,
		PriceCents: p.PriceCents,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}

func newProductResponses(products []product.Product) []productResponse {
	out := make([]productResponse, 0, len(products))
	for _, p := range products {
		out = append(out, newProductResponse(p))
	}
	return out
}
