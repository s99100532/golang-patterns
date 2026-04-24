package repo

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"svc-repo/internal/product"
	"svc-repo/internal/product/service"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newTestRepo(t *testing.T) *GormRepo {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "products.db")
	gdb, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := gdb.AutoMigrate(&product.Product{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	return New(gdb)
}

func TestGormRepoCreateGetUpdateDelete(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	created, err := repo.Create(ctx, product.Product{Name: "Alpha", SKU: "SKU-1", PriceCents: 100})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected created ID")
	}

	gotBySKU, err := repo.GetBySKU(ctx, "SKU-1")
	if err != nil {
		t.Fatalf("get by sku: %v", err)
	}
	if gotBySKU.ID != created.ID {
		t.Fatalf("expected sku lookup to return created product, got %+v", gotBySKU)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Alpha" || got.SKU != "SKU-1" || got.PriceCents != 100 {
		t.Fatalf("unexpected product: %+v", got)
	}

	name := "Beta"
	price := int64(250)
	updated, err := repo.Update(ctx, created.ID, service.Patch{
		Name:       &name,
		PriceCents: &price,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "Beta" || updated.SKU != "SKU-1" || updated.PriceCents != 250 {
		t.Fatalf("unexpected updated product: %+v", updated)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	_, err = repo.GetByID(ctx, created.ID)
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected not found after delete, got: %v", err)
	}
}

func TestGormRepoMapsNotFound(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	_, err := repo.GetByID(ctx, 999)
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected get not found, got: %v", err)
	}

	_, err = repo.GetBySKU(ctx, "missing")
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected get by sku not found, got: %v", err)
	}

	name := "Beta"
	_, err = repo.Update(ctx, 999, service.Patch{Name: &name})
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected update not found, got: %v", err)
	}

	err = repo.Delete(ctx, 999)
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected delete not found, got: %v", err)
	}
}

func TestGormRepoMapsUniqueConstraint(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	first, err := repo.Create(ctx, product.Product{Name: "Alpha", SKU: "SKU-1", PriceCents: 100})
	if err != nil {
		t.Fatalf("create first: %v", err)
	}

	_, err = repo.Create(ctx, product.Product{Name: "Beta", SKU: "SKU-1", PriceCents: 200})
	if !errors.Is(err, service.ErrSKUConflict) {
		t.Fatalf("expected create conflict, got: %v", err)
	}

	second, err := repo.Create(ctx, product.Product{Name: "Gamma", SKU: "SKU-2", PriceCents: 300})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	sku := first.SKU
	_, err = repo.Update(ctx, second.ID, service.Patch{SKU: &sku})
	if !errors.Is(err, service.ErrSKUConflict) {
		t.Fatalf("expected update conflict, got: %v", err)
	}
}

func TestGormRepoListAppliesFiltersAndPagination(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	seed := []product.Product{
		{Name: "Alpha", SKU: "SKU-1", PriceCents: 100},
		{Name: "Beta", SKU: "BETA-2", PriceCents: 200},
		{Name: "Gamma", SKU: "SKU-3", PriceCents: 300},
		{Name: "Alphabet Soup", SKU: "SKU-4", PriceCents: 400},
	}
	for _, p := range seed {
		if _, err := repo.Create(ctx, p); err != nil {
			t.Fatalf("seed create: %v", err)
		}
	}

	minPrice := int64(150)
	maxPrice := int64(450)
	got, err := repo.List(ctx, service.ListParams{
		Query:    "Alp",
		MinPrice: &minPrice,
		MaxPrice: &maxPrice,
		Limit:    1,
		Offset:   0,
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 product, got %d", len(got))
	}
	if got[0].Name != "Alphabet Soup" {
		t.Fatalf("expected Alphabet Soup, got %+v", got[0])
	}

	got, err = repo.List(ctx, service.ListParams{
		Query:  "SKU",
		Limit:  2,
		Offset: 1,
	})
	if err != nil {
		t.Fatalf("list with offset: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 products, got %d", len(got))
	}
	if got[0].SKU != "SKU-3" || got[1].SKU != "SKU-4" {
		t.Fatalf("unexpected paged products: %+v", got)
	}
}
