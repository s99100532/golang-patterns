package service

import (
	"context"
	"errors"
	"testing"

	"smi/internal/product"
	"smi/internal/shared/paging"
)

type memRepo struct {
	byID           map[uint]product.Product
	next           uint
	lastListParams ListParams
}

func newMemRepo() *memRepo {
	return &memRepo{byID: map[uint]product.Product{}, next: 1}
}

func (m *memRepo) Create(ctx context.Context, p product.Product) (product.Product, error) {
	p.ID = m.next
	m.next++
	m.byID[p.ID] = p
	return p, nil
}

func (m *memRepo) GetByID(ctx context.Context, id uint) (product.Product, error) {
	p, ok := m.byID[id]
	if !ok {
		return product.Product{}, ErrNotFound
	}
	return p, nil
}

func (m *memRepo) GetBySKU(ctx context.Context, sku string) (product.Product, error) {
	for _, p := range m.byID {
		if p.SKU == sku {
			return p, nil
		}
	}
	return product.Product{}, ErrNotFound
}

func (m *memRepo) Update(ctx context.Context, id uint, patch Patch) (product.Product, error) {
	p, ok := m.byID[id]
	if !ok {
		return product.Product{}, ErrNotFound
	}
	if patch.Name != nil {
		p.Name = *patch.Name
	}
	if patch.SKU != nil {
		p.SKU = *patch.SKU
	}
	if patch.PriceCents != nil {
		p.PriceCents = *patch.PriceCents
	}
	m.byID[id] = p
	return p, nil
}

func (m *memRepo) List(ctx context.Context, params ListParams) ([]product.Product, error) {
	m.lastListParams = params
	out := make([]product.Product, 0, len(m.byID))
	for _, p := range m.byID {
		out = append(out, p)
	}
	return out, nil
}

func (m *memRepo) Delete(ctx context.Context, id uint) error {
	if _, ok := m.byID[id]; !ok {
		return ErrNotFound
	}
	delete(m.byID, id)
	return nil
}

func newTestService() (*Service, *memRepo) {
	repo := newMemRepo()
	return New(repo, repo, repo, repo, repo, repo), repo
}

func TestCreateRejectsNegativePrice(t *testing.T) {
	svc, _ := newTestService()
	_, err := svc.Create(context.Background(), CreateInput{Name: "N", SKU: "S1", PriceCents: -1})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestCreateEnforcesSKUUniqueness(t *testing.T) {
	svc, _ := newTestService()
	_, err := svc.Create(context.Background(), CreateInput{Name: "A", SKU: "SKU1", PriceCents: 100})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	_, err = svc.Create(context.Background(), CreateInput{Name: "B", SKU: "SKU1", PriceCents: 200})
	if err == nil {
		t.Fatalf("expected conflict")
	}
	if !errors.Is(err, ErrSKUConflict) {
		t.Fatalf("expected sku conflict, got %v", err)
	}
}

func TestPatchAllowsPartialUpdate(t *testing.T) {
	svc, _ := newTestService()
	created, _ := svc.Create(context.Background(), CreateInput{Name: "A", SKU: "SKU1", PriceCents: 100})

	newName := "B"
	updated, err := svc.Patch(context.Background(), created.ID, PatchInput{Name: &newName})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if updated.Name != "B" || updated.SKU != "SKU1" || updated.PriceCents != 100 {
		t.Fatalf("unexpected updated: %+v", updated)
	}
}

func TestPatchRejectsAllNilFields(t *testing.T) {
	svc, _ := newTestService()
	created, err := svc.Create(context.Background(), CreateInput{Name: "A", SKU: "SKU1", PriceCents: 100})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, err = svc.Patch(context.Background(), created.ID, PatchInput{})
	if err == nil {
		t.Fatalf("expected error when all patch fields are nil")
	}
}

func TestPatchEnforcesSKUUniqueness(t *testing.T) {
	svc, _ := newTestService()
	_, err := svc.Create(context.Background(), CreateInput{Name: "A", SKU: "SKU1", PriceCents: 100})
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	created, err := svc.Create(context.Background(), CreateInput{Name: "B", SKU: "SKU2", PriceCents: 200})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	dup := "SKU1"
	_, err = svc.Patch(context.Background(), created.ID, PatchInput{SKU: &dup})
	if !errors.Is(err, ErrSKUConflict) {
		t.Fatalf("expected sku conflict, got %v", err)
	}
}

func TestListAppliesDefaultLimitWhenUnset(t *testing.T) {
	svc, repo := newTestService()

	_, err := svc.List(context.Background(), ListInput{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if repo.lastListParams.Limit != paging.DefaultConfig().DefaultLimit {
		t.Fatalf("expected default limit %d, got %d", paging.DefaultConfig().DefaultLimit, repo.lastListParams.Limit)
	}
	if repo.lastListParams.Offset != 0 {
		t.Fatalf("expected offset 0, got %d", repo.lastListParams.Offset)
	}
}

func TestListClampsLimitToMax(t *testing.T) {
	svc, repo := newTestService()

	_, err := svc.List(context.Background(), ListInput{Limit: paging.DefaultConfig().MaxLimit + 1})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if repo.lastListParams.Limit != paging.DefaultConfig().MaxLimit {
		t.Fatalf("expected max-clamped limit %d, got %d", paging.DefaultConfig().MaxLimit, repo.lastListParams.Limit)
	}
}

