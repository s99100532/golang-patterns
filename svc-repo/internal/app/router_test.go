package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	producthandler "svc-repo/internal/product/handler"
	"svc-repo/internal/product"
	"svc-repo/internal/product/service"
)

type routerStubService struct{}

func (routerStubService) Create(context.Context, service.CreateInput) (product.Product, error) {
	panic("unexpected create")
}

func (routerStubService) Get(_ context.Context, id uint) (product.Product, error) {
	return product.Product{ID: id, Name: "Alpha", SKU: "SKU-1", PriceCents: 100}, nil
}

func (routerStubService) List(context.Context, service.ListInput) ([]product.Product, error) {
	panic("unexpected list")
}

func (routerStubService) Patch(context.Context, uint, service.PatchInput) (product.Product, error) {
	panic("unexpected patch")
}

func (routerStubService) Delete(context.Context, uint) error {
	panic("unexpected delete")
}

func TestNewRouterRegistersProductRoutes(t *testing.T) {
	router := NewRouter(producthandler.New(routerStubService{}))

	req := httptest.NewRequest(http.MethodGet, "/products/5", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}
