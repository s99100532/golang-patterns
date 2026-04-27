package servicecache

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"svc-repo/internal/product"
	"svc-repo/internal/product/service"
)

type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Del(ctx context.Context, key string) error
}

type Service interface {
	Create(ctx context.Context, in service.CreateInput) (product.Product, error)
	Get(ctx context.Context, id uint) (product.Product, error)
	List(ctx context.Context, in service.ListInput) ([]product.Product, error)
	Patch(ctx context.Context, id uint, in service.PatchInput) (product.Product, error)
	Delete(ctx context.Context, id uint) error
}

type Config struct {
	ProductGetTTL time.Duration
}

func ConfigFromEnv() Config {
	ttl := 30 * time.Second
	if raw := strings.TrimSpace(os.Getenv("PRODUCT_GET_TTL")); raw != "" {
		if v, err := time.ParseDuration(raw); err == nil && v > 0 {
			ttl = v
		}
	}
	return Config{ProductGetTTL: ttl}
}

type CachedService struct {
	next  Service
	cache Cache
	cfg   Config
}

func New(next Service, cache Cache, cfg Config) *CachedService {
	return &CachedService{next: next, cache: cache, cfg: cfg}
}

func (s *CachedService) Create(ctx context.Context, in service.CreateInput) (product.Product, error) {
	return s.next.Create(ctx, in)
}

func (s *CachedService) Get(ctx context.Context, id uint) (product.Product, error) {
	key := productIDKey(id)

	if raw, err := s.cache.Get(ctx, key); err == nil && raw != "" {
		var p product.Product
		if jsonErr := json.Unmarshal([]byte(raw), &p); jsonErr == nil {
			return p, nil
		}
	}

	p, err := s.next.Get(ctx, id)
	if err != nil {
		return product.Product{}, err
	}

	if b, err := json.Marshal(p); err == nil {
		_ = s.cache.Set(ctx, key, string(b), s.cfg.ProductGetTTL)
	}

	return p, nil
}

func (s *CachedService) List(ctx context.Context, in service.ListInput) ([]product.Product, error) {
	return s.next.List(ctx, in)
}

func (s *CachedService) Patch(ctx context.Context, id uint, in service.PatchInput) (product.Product, error) {
	p, err := s.next.Patch(ctx, id, in)
	if err != nil {
		return product.Product{}, err
	}
	_ = s.cache.Del(ctx, productIDKey(id))
	return p, nil
}

func (s *CachedService) Delete(ctx context.Context, id uint) error {
	if err := s.next.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.cache.Del(ctx, productIDKey(id))
	return nil
}

func productIDKey(id uint) string {
	return fmt.Sprintf("products:v1:id:%d", id)
}

