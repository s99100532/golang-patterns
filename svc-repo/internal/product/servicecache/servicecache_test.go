package servicecache

import (
	"context"
	"errors"
	"testing"
	"time"

	"svc-repo/internal/product"
	"svc-repo/internal/product/service"
)

type memCache struct {
	items map[string]string

	getErr error
	setErr error
	delErr error
}

func newMemCache() *memCache {
	return &memCache{items: map[string]string{}}
}

func (m *memCache) Get(ctx context.Context, key string) (string, error) {
	if m.getErr != nil {
		return "", m.getErr
	}
	return m.items[key], nil
}

func (m *memCache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	if m.setErr != nil {
		return m.setErr
	}
	m.items[key] = value
	return nil
}

func (m *memCache) Del(ctx context.Context, key string) error {
	if m.delErr != nil {
		return m.delErr
	}
	delete(m.items, key)
	return nil
}

type fakeSvc struct {
	getCalls   int
	patchCalls int
	delCalls   int

	getFn   func(ctx context.Context, id uint) (product.Product, error)
	patchFn func(ctx context.Context, id uint, in service.PatchInput) (product.Product, error)
	delFn   func(ctx context.Context, id uint) error
}

func (f *fakeSvc) Create(ctx context.Context, in service.CreateInput) (product.Product, error) {
	return product.Product{}, errors.New("not used")
}

func (f *fakeSvc) Get(ctx context.Context, id uint) (product.Product, error) {
	f.getCalls++
	return f.getFn(ctx, id)
}

func (f *fakeSvc) List(ctx context.Context, in service.ListInput) ([]product.Product, error) {
	return nil, errors.New("not used")
}

func (f *fakeSvc) Patch(ctx context.Context, id uint, in service.PatchInput) (product.Product, error) {
	f.patchCalls++
	return f.patchFn(ctx, id, in)
}

func (f *fakeSvc) Delete(ctx context.Context, id uint) error {
	f.delCalls++
	return f.delFn(ctx, id)
}

func TestGetCacheHitSkipsUnderlyingService(t *testing.T) {
	ctx := context.Background()
	cache := newMemCache()
	cfg := Config{ProductGetTTL: 30 * time.Second}

	// Preload cache entry
	cache.items[productIDKey(1)] = `{"id":1,"name":"A","sku":"S1","price_cents":10}`

	underlying := &fakeSvc{
		getFn: func(ctx context.Context, id uint) (product.Product, error) {
			t.Fatalf("underlying Get should not be called on cache hit")
			return product.Product{}, nil
		},
	}

	svc := New(underlying, cache, cfg)
	got, err := svc.Get(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got.ID != 1 || got.SKU != "S1" {
		t.Fatalf("unexpected product: %+v", got)
	}
	if underlying.getCalls != 0 {
		t.Fatalf("expected 0 underlying calls, got %d", underlying.getCalls)
	}
}

func TestGetCacheMissPopulatesCache(t *testing.T) {
	ctx := context.Background()
	cache := newMemCache()
	cfg := Config{ProductGetTTL: 30 * time.Second}

	underlying := &fakeSvc{
		getFn: func(ctx context.Context, id uint) (product.Product, error) {
			return product.Product{ID: id, Name: "A", SKU: "S1", PriceCents: 10}, nil
		},
	}

	svc := New(underlying, cache, cfg)
	got, err := svc.Get(ctx, 2)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got.ID != 2 {
		t.Fatalf("unexpected product: %+v", got)
	}
	if underlying.getCalls != 1 {
		t.Fatalf("expected 1 underlying call, got %d", underlying.getCalls)
	}
	if cache.items[productIDKey(2)] == "" {
		t.Fatalf("expected cache to be populated")
	}
}

func TestGetCacheErrorFallsBackToUnderlying(t *testing.T) {
	ctx := context.Background()
	cache := newMemCache()
	cache.getErr = errors.New("redis down")

	underlying := &fakeSvc{
		getFn: func(ctx context.Context, id uint) (product.Product, error) {
			return product.Product{ID: id, Name: "A", SKU: "S1", PriceCents: 10}, nil
		},
	}

	svc := New(underlying, cache, Config{ProductGetTTL: 30 * time.Second})
	_, err := svc.Get(ctx, 3)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if underlying.getCalls != 1 {
		t.Fatalf("expected underlying called, got %d", underlying.getCalls)
	}
}

func TestPatchInvalidatesCacheBestEffort(t *testing.T) {
	ctx := context.Background()
	cache := newMemCache()
	cache.items[productIDKey(1)] = `{"id":1,"name":"A","sku":"S1","price_cents":10}`
	cache.delErr = errors.New("redis down")

	underlying := &fakeSvc{
		patchFn: func(ctx context.Context, id uint, in service.PatchInput) (product.Product, error) {
			return product.Product{ID: id, Name: "B", SKU: "S1", PriceCents: 10}, nil
		},
	}

	svc := New(underlying, cache, Config{ProductGetTTL: 30 * time.Second})
	_, err := svc.Patch(ctx, 1, service.PatchInput{})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// Even if DEL fails, request should succeed and cache should remain (best-effort).
	if cache.items[productIDKey(1)] == "" {
		t.Fatalf("expected cache entry to still exist due to forced DEL error")
	}
}

func TestDeleteInvalidatesCacheOnSuccess(t *testing.T) {
	ctx := context.Background()
	cache := newMemCache()
	cache.items[productIDKey(1)] = `{"id":1,"name":"A","sku":"S1","price_cents":10}`

	underlying := &fakeSvc{
		delFn: func(ctx context.Context, id uint) error {
			return nil
		},
	}

	svc := New(underlying, cache, Config{ProductGetTTL: 30 * time.Second})
	if err := svc.Delete(ctx, 1); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if cache.items[productIDKey(1)] != "" {
		t.Fatalf("expected cache entry to be deleted")
	}
}

