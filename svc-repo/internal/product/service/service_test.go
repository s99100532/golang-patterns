package service

import (
	"context"
	"testing"

	"svc-repo/internal/product"
)

type memRepo struct {
	byID map[uint]product.Product
	next uint
}

func newMemRepo() *memRepo {
	return &memRepo{byID: map[uint]product.Product{}, next: 1}
}

func (m *memRepo) Create(ctx context.Context, p product.Product) (product.Product, error) {
	for _, existing := range m.byID {
		if existing.SKU == p.SKU {
			return product.Product{}, ErrSKUConflict
		}
	}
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

func (m *memRepo) Update(ctx context.Context, id uint, patch Patch) (product.Product, error) {
	p, ok := m.byID[id]
	if !ok {
		return product.Product{}, ErrNotFound
	}
	if patch.Name != nil {
		p.Name = *patch.Name
	}
	if patch.SKU != nil {
		for _, existing := range m.byID {
			if existing.SKU == *patch.SKU && existing.ID != id {
				return product.Product{}, ErrSKUConflict
			}
		}
		p.SKU = *patch.SKU
	}
	if patch.PriceCents != nil {
		p.PriceCents = *patch.PriceCents
	}
	m.byID[id] = p
	return p, nil
}

func (m *memRepo) List(ctx context.Context, params ListParams) ([]product.Product, error) {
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

func TestCreateRejectsNegativePrice(t *testing.T) {
	svc := New(newMemRepo())
	_, err := svc.Create(context.Background(), CreateInput{Name: "N", SKU: "S1", PriceCents: -1})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestCreateEnforcesSKUUniqueness(t *testing.T) {
	svc := New(newMemRepo())
	_, err := svc.Create(context.Background(), CreateInput{Name: "A", SKU: "SKU1", PriceCents: 100})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	_, err = svc.Create(context.Background(), CreateInput{Name: "B", SKU: "SKU1", PriceCents: 200})
	if err == nil {
		t.Fatalf("expected conflict")
	}
}

func TestPatchAllowsPartialUpdate(t *testing.T) {
	svc := New(newMemRepo())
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
	svc := New(newMemRepo())
	created, err := svc.Create(context.Background(), CreateInput{Name: "A", SKU: "SKU1", PriceCents: 100})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, err = svc.Patch(context.Background(), created.ID, PatchInput{})
	if err == nil {
		t.Fatalf("expected error when all patch fields are nil")
	}
}
