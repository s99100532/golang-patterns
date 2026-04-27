package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"smi/internal/product"
	"smi/internal/product/service"
)

type stubCreate struct {
	f func(context.Context, service.CreateInput) (product.Product, error)
}

func (s stubCreate) Create(ctx context.Context, in service.CreateInput) (product.Product, error) {
	return s.f(ctx, in)
}

type stubGet struct {
	f func(context.Context, uint) (product.Product, error)
}

func (s stubGet) Get(ctx context.Context, id uint) (product.Product, error) {
	return s.f(ctx, id)
}

type stubList struct {
	f func(context.Context, service.ListInput) ([]product.Product, error)
}

func (s stubList) List(ctx context.Context, in service.ListInput) ([]product.Product, error) {
	return s.f(ctx, in)
}

type stubPatch struct {
	f func(context.Context, uint, service.PatchInput) (product.Product, error)
}

func (s stubPatch) Patch(ctx context.Context, id uint, in service.PatchInput) (product.Product, error) {
	return s.f(ctx, id, in)
}

type stubDelete struct {
	f func(context.Context, uint) error
}

func (s stubDelete) Delete(ctx context.Context, id uint) error {
	return s.f(ctx, id)
}

func newTestRouter(t *testing.T, h *Handler) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	RegisterRoutes(r, h)
	return r
}

func TestCreateReturnsCreatedProduct(t *testing.T) {
	h := New(
		stubCreate{f: func(_ context.Context, in service.CreateInput) (product.Product, error) {
			if in.Name != "Alpha" || in.SKU != "SKU-1" || in.PriceCents != 100 {
				t.Fatalf("unexpected create input: %+v", in)
			}
			return product.Product{ID: 1, Name: in.Name, SKU: in.SKU, PriceCents: in.PriceCents}, nil
		}},
		stubGet{f: func(context.Context, uint) (product.Product, error) { panic("unexpected get") }},
		stubList{f: func(context.Context, service.ListInput) ([]product.Product, error) { panic("unexpected list") }},
		stubPatch{f: func(context.Context, uint, service.PatchInput) (product.Product, error) { panic("unexpected patch") }},
		stubDelete{f: func(context.Context, uint) error { panic("unexpected delete") }},
	)
	router := newTestRouter(t, h)

	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(`{"name":"Alpha","sku":"SKU-1","price_cents":100}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"id":1`) ||
		!strings.Contains(rec.Body.String(), `"name":"Alpha"`) ||
		!strings.Contains(rec.Body.String(), `"sku":"SKU-1"`) ||
		!strings.Contains(rec.Body.String(), `"price_cents":100`) {
		t.Fatalf("unexpected response body: %s", rec.Body.String())
	}
}

func TestGetRejectsInvalidID(t *testing.T) {
	h := New(
		stubCreate{f: func(context.Context, service.CreateInput) (product.Product, error) { panic("unexpected create") }},
		stubGet{f: func(context.Context, uint) (product.Product, error) { panic("unexpected get") }},
		stubList{f: func(context.Context, service.ListInput) ([]product.Product, error) { panic("unexpected list") }},
		stubPatch{f: func(context.Context, uint, service.PatchInput) (product.Product, error) { panic("unexpected patch") }},
		stubDelete{f: func(context.Context, uint) error { panic("unexpected delete") }},
	)
	router := newTestRouter(t, h)

	req := httptest.NewRequest(http.MethodGet, "/products/not-a-number", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"bad_request"`) {
		t.Fatalf("unexpected response body: %s", rec.Body.String())
	}
}

func TestGetMapsNotFound(t *testing.T) {
	h := New(
		stubCreate{f: func(context.Context, service.CreateInput) (product.Product, error) { panic("unexpected create") }},
		stubGet{f: func(_ context.Context, id uint) (product.Product, error) {
			if id != 42 {
				t.Fatalf("unexpected id: %d", id)
			}
			return product.Product{}, service.ErrNotFound
		}},
		stubList{f: func(context.Context, service.ListInput) ([]product.Product, error) { panic("unexpected list") }},
		stubPatch{f: func(context.Context, uint, service.PatchInput) (product.Product, error) { panic("unexpected patch") }},
		stubDelete{f: func(context.Context, uint) error { panic("unexpected delete") }},
	)
	router := newTestRouter(t, h)

	req := httptest.NewRequest(http.MethodGet, "/products/42", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"not_found"`) {
		t.Fatalf("unexpected response body: %s", rec.Body.String())
	}
}

func TestListParsesFiltersAndPaging(t *testing.T) {
	h := New(
		stubCreate{f: func(context.Context, service.CreateInput) (product.Product, error) { panic("unexpected create") }},
		stubGet{f: func(context.Context, uint) (product.Product, error) { panic("unexpected get") }},
		stubList{f: func(_ context.Context, in service.ListInput) ([]product.Product, error) {
			if in.Query != "SKU" || in.Limit != 5 || in.Offset != 3 {
				t.Fatalf("unexpected list input: %+v", in)
			}
			if in.MinPrice == nil || *in.MinPrice != 100 {
				t.Fatalf("unexpected min price: %+v", in.MinPrice)
			}
			if in.MaxPrice == nil || *in.MaxPrice != 500 {
				t.Fatalf("unexpected max price: %+v", in.MaxPrice)
			}
			return []product.Product{{ID: 7, Name: "Alpha", SKU: "SKU-7", PriceCents: 300}}, nil
		}},
		stubPatch{f: func(context.Context, uint, service.PatchInput) (product.Product, error) { panic("unexpected patch") }},
		stubDelete{f: func(context.Context, uint) error { panic("unexpected delete") }},
	)
	router := newTestRouter(t, h)

	req := httptest.NewRequest(http.MethodGet, "/products?query=SKU&min_price=100&max_price=500&limit=5&offset=3", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"id":7`) || !strings.Contains(rec.Body.String(), `"sku":"SKU-7"`) {
		t.Fatalf("unexpected response body: %s", rec.Body.String())
	}
}

func TestListLeavesPagingUnsetWhenAbsent(t *testing.T) {
	h := New(
		stubCreate{f: func(context.Context, service.CreateInput) (product.Product, error) { panic("unexpected create") }},
		stubGet{f: func(context.Context, uint) (product.Product, error) { panic("unexpected get") }},
		stubList{f: func(_ context.Context, in service.ListInput) ([]product.Product, error) {
			if in.Limit != 0 || in.Offset != 0 {
				t.Fatalf("expected unset paging, got %+v", in)
			}
			return nil, nil
		}},
		stubPatch{f: func(context.Context, uint, service.PatchInput) (product.Product, error) { panic("unexpected patch") }},
		stubDelete{f: func(context.Context, uint) error { panic("unexpected delete") }},
	)
	router := newTestRouter(t, h)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestPatchMapsConflict(t *testing.T) {
	h := New(
		stubCreate{f: func(context.Context, service.CreateInput) (product.Product, error) { panic("unexpected create") }},
		stubGet{f: func(context.Context, uint) (product.Product, error) { panic("unexpected get") }},
		stubList{f: func(context.Context, service.ListInput) ([]product.Product, error) { panic("unexpected list") }},
		stubPatch{f: func(_ context.Context, id uint, in service.PatchInput) (product.Product, error) {
			if id != 3 {
				t.Fatalf("unexpected id: %d", id)
			}
			if in.Name == nil || *in.Name != "Renamed" {
				t.Fatalf("unexpected patch input: %+v", in)
			}
			return product.Product{}, service.ErrSKUConflict
		}},
		stubDelete{f: func(context.Context, uint) error { panic("unexpected delete") }},
	)
	router := newTestRouter(t, h)

	req := httptest.NewRequest(http.MethodPatch, "/products/3", strings.NewReader(`{"name":"Renamed"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"conflict"`) {
		t.Fatalf("unexpected response body: %s", rec.Body.String())
	}
}

func TestDeleteReturnsNoContent(t *testing.T) {
	h := New(
		stubCreate{f: func(context.Context, service.CreateInput) (product.Product, error) { panic("unexpected create") }},
		stubGet{f: func(context.Context, uint) (product.Product, error) { panic("unexpected get") }},
		stubList{f: func(context.Context, service.ListInput) ([]product.Product, error) { panic("unexpected list") }},
		stubPatch{f: func(context.Context, uint, service.PatchInput) (product.Product, error) { panic("unexpected patch") }},
		stubDelete{f: func(_ context.Context, id uint) error {
			if id != 9 {
				t.Fatalf("unexpected id: %d", id)
			}
			return nil
		}},
	)
	router := newTestRouter(t, h)

	req := httptest.NewRequest(http.MethodDelete, "/products/9", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty response body, got %q", rec.Body.String())
	}
}

