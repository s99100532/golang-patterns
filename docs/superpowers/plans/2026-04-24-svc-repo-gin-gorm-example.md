# Gin+GORM svc-repo Example API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a runnable Products CRUD API under `svc-repo/` that demonstrates handler → service → repository layering with reusable shared primitives.

**Architecture:** Organize code as a feature package (`internal/product/...`) plus small shared packages (`internal/shared/...`). Handlers depend on services; services depend on repository interfaces; repositories implement interfaces using GORM.

**Tech Stack:** Go, Gin, GORM, SQLite, standard `testing` package.

---

## Planned file structure

**Create (new):**

- `svc-repo/go.mod`
- `svc-repo/cmd/api/main.go`
- `svc-repo/internal/app/router.go`
- `svc-repo/internal/app/wire.go`
- `svc-repo/internal/shared/db/db.go`
- `svc-repo/internal/shared/httpx/httpx.go`
- `svc-repo/internal/shared/paging/paging.go`
- `svc-repo/internal/product/model.go`
- `svc-repo/internal/product/repo/gorm_repo.go`
- `svc-repo/internal/product/service/service.go`
- `svc-repo/internal/product/service/errors.go`
- `svc-repo/internal/product/service/service_test.go`
- `svc-repo/internal/product/handler/dto.go`
- `svc-repo/internal/product/handler/handler.go`
- `svc-repo/internal/product/handler/routes.go`
- `svc-repo/README.md`

**No existing files are assumed** (this repo currently only contains docs).

---

## Task 1: Initialize module + dependencies

**Files:**
- Create: `svc-repo/go.mod`

- [ ] **Step 1: Create `svc-repo/go.mod`**

```go
module svc-repo

go 1.22

require (
	github.com/gin-gonic/gin v1.10.0
	gorm.io/driver/sqlite v1.5.7
	gorm.io/gorm v1.25.12
)
```

- [ ] **Step 2: Fetch dependencies**

Run (from `svc-repo/`): `go mod tidy`

Expected: exits 0 and creates `go.sum`.

- [ ] **Step 3: Commit**

```bash
git add svc-repo/go.mod svc-repo/go.sum
git commit -m "chore(svc-repo): init Gin+GORM module"
```

---

## Task 2: Add shared primitives (db, paging, http errors)

**Files:**
- Create: `svc-repo/internal/shared/db/db.go`
- Create: `svc-repo/internal/shared/paging/paging.go`
- Create: `svc-repo/internal/shared/httpx/httpx.go`

- [ ] **Step 1: Create `internal/shared/db/db.go` (GORM init)**

```go
package db

import (
	"fmt"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Config struct {
	Path string
}

func ConfigFromEnv() Config {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "./data.db"
	}
	return Config{Path: path}
}

func Open(cfg Config) (*gorm.DB, error) {
	if cfg.Path == "" {
		return nil, fmt.Errorf("db path is required")
	}
	gdb, err := gorm.Open(sqlite.Open(cfg.Path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return gdb, nil
}
```

- [ ] **Step 2: Create `internal/shared/paging/paging.go`**

```go
package paging

import (
	"net/http"
	"strconv"
)

type Params struct {
	Limit  int
	Offset int
}

type Config struct {
	DefaultLimit int
	MaxLimit     int
}

func DefaultConfig() Config {
	return Config{
		DefaultLimit: 25,
		MaxLimit:     100,
	}
}

func Parse(r *http.Request, cfg Config) (Params, error) {
	limit := cfg.DefaultLimit
	offset := 0

	if raw := r.URL.Query().Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return Params{}, ErrInvalidParam("limit")
		}
		if v > cfg.MaxLimit {
			v = cfg.MaxLimit
		}
		limit = v
	}

	if raw := r.URL.Query().Get("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return Params{}, ErrInvalidParam("offset")
		}
		offset = v
	}

	return Params{Limit: limit, Offset: offset}, nil
}

type ParamError struct{ Name string }

func (e ParamError) Error() string { return "invalid param: " + e.Name }

func ErrInvalidParam(name string) error { return ParamError{Name: name} }
```

- [ ] **Step 3: Create `internal/shared/httpx/httpx.go`**

```go
package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func JSONError(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorResponse{Error: ErrorBody{Code: code, Message: message}})
}

// Common helpers
func BadRequest(c *gin.Context, message string) { JSONError(c, http.StatusBadRequest, "bad_request", message) }
func NotFound(c *gin.Context, message string)   { JSONError(c, http.StatusNotFound, "not_found", message) }
func Conflict(c *gin.Context, message string)   { JSONError(c, http.StatusConflict, "conflict", message) }
func Internal(c *gin.Context)                   { JSONError(c, http.StatusInternalServerError, "internal", "internal server error") }

// Is is a small helper so layers can avoid importing errors directly everywhere.
func Is(err, target error) bool { return errors.Is(err, target) }
```

- [ ] **Step 4: Run build**

Run (from `svc-repo/`): `go test ./...`

Expected: PASS (no tests yet), compile succeeds.

- [ ] **Step 5: Commit**

```bash
git add svc-repo/internal/shared
git commit -m "feat(svc-repo): add shared db, paging, and http helpers"
```

---

## Task 3: Define Product model + service errors/contracts

**Files:**
- Create: `svc-repo/internal/product/model.go`
- Create: `svc-repo/internal/product/service/errors.go`

- [ ] **Step 1: Create `internal/product/model.go`**

```go
package product

import "time"

type Product struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"not null" json:"name"`
	SKU        string    `gorm:"not null;uniqueIndex" json:"sku"`
	PriceCents int64     `gorm:"not null" json:"price_cents"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
```

- [ ] **Step 2: Create `internal/product/service/errors.go`**

```go
package service

import "errors"

var (
	ErrNotFound   = errors.New("product not found")
	ErrSKUConflict = errors.New("sku conflict")
)
```

- [ ] **Step 3: Commit**

```bash
git add svc-repo/internal/product/model.go svc-repo/internal/product/service/errors.go
git commit -m "feat(svc-repo): add product model and domain errors"
```

---

## Task 4: Repository interface + service implementation (TDD)

**Files:**
- Create: `svc-repo/internal/product/service/service.go`
- Create: `svc-repo/internal/product/service/service_test.go`

- [ ] **Step 1: Write failing service tests in `service_test.go`**

```go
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
	// enforce SKU uniqueness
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

type ListParams struct {
	Query    string
	MinPrice *int64
	MaxPrice *int64
	Limit    int
	Offset   int
}

func (m *memRepo) List(ctx context.Context, params ListParams) ([]product.Product, error) {
	// For service tests, we don't need filtering correctness; just return stable order-ish.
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run (from `svc-repo/`): `go test ./...`

Expected: FAIL with missing `New`, `CreateInput`, `PatchInput`, `Patch`, `Create`, `Patch`, etc.

- [ ] **Step 3: Implement service in `service.go`**

```go
package service

import (
	"context"
	"errors"
	"strings"

	"svc-repo/internal/product"
)

type Repository interface {
	Create(ctx context.Context, p product.Product) (product.Product, error)
	GetByID(ctx context.Context, id uint) (product.Product, error)
	Update(ctx context.Context, id uint, patch Patch) (product.Product, error)
	List(ctx context.Context, params ListParams) ([]product.Product, error)
	Delete(ctx context.Context, id uint) error
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service { return &Service{repo: repo} }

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
	var p Patch
	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if v == "" {
			return Patch{}, errors.New("name cannot be empty")
		}
		p.Name = &v
	}
	if in.SKU != nil {
		v := strings.TrimSpace(*in.SKU)
		if v == "" {
			return Patch{}, errors.New("sku cannot be empty")
		}
		p.SKU = &v
	}
	if in.PriceCents != nil {
		if *in.PriceCents < 0 {
			return Patch{}, errors.New("price_cents must be >= 0")
		}
		p.PriceCents = in.PriceCents
	}
	return p, nil
}

func (s *Service) Patch(ctx context.Context, id uint, in PatchInput) (product.Product, error) {
	patch, err := in.toPatch()
	if err != nil {
		return product.Product{}, err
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

type ListParams = ListParams // alias for repo params (defined in test; will be defined below)

// ListParams is shared between service and repo to avoid DTO duplication.
type ListParams struct {
	Query    string
	MinPrice *int64
	MaxPrice *int64
	Limit    int
	Offset   int
}

func (in ListInput) validate() error {
	if in.Limit < 1 {
		return errors.New("limit must be >= 1")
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
	return s.repo.List(ctx, ListParams{
		Query:    strings.TrimSpace(in.Query),
		MinPrice: in.MinPrice,
		MaxPrice: in.MaxPrice,
		Limit:    in.Limit,
		Offset:   in.Offset,
	})
}

func (s *Service) Get(ctx context.Context, id uint) (product.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
```

- [ ] **Step 4: Fix the test helper duplication**

Update `service_test.go` to remove its local `ListParams` type and use the exported `service.ListParams` instead (delete the `type ListParams ...` block and adjust `memRepo.List` signature to accept `ListParams` from the service package).

- [ ] **Step 5: Run tests to verify they pass**

Run (from `svc-repo/`): `go test ./...`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add svc-repo/internal/product/service
git commit -m "feat(svc-repo): add product service with repo interface and tests"
```

---

## Task 5: GORM repository implementation

**Files:**
- Create: `svc-repo/internal/product/repo/gorm_repo.go`

- [ ] **Step 1: Write repository implementation**

```go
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

func New(db *gorm.DB) *GormRepo { return &GormRepo{db: db} }

func (r *GormRepo) Create(ctx context.Context, p product.Product) (product.Product, error) {
	err := r.db.WithContext(ctx).Create(&p).Error
	if err != nil {
		// sqlite unique constraint commonly returns a stringy error; keep simple for example.
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return product.Product{}, service.ErrSKUConflict
		}
		return product.Product{}, err
	}
	return p, nil
}

func (r *GormRepo) GetByID(ctx context.Context, id uint) (product.Product, error) {
	var p product.Product
	err := r.db.WithContext(ctx).First(&p, id).Error
	if err != nil {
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
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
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
```

- [ ] **Step 2: Run tests**

Run (from `svc-repo/`): `go test ./...`

Expected: PASS (service tests still use mem repo).

- [ ] **Step 3: Commit**

```bash
git add svc-repo/internal/product/repo
git commit -m "feat(svc-repo): add GORM product repository"
```

---

## Task 6: HTTP handlers (Gin) + route registration

**Files:**
- Create: `svc-repo/internal/product/handler/dto.go`
- Create: `svc-repo/internal/product/handler/handler.go`
- Create: `svc-repo/internal/product/handler/routes.go`
- Create: `svc-repo/internal/app/router.go`

- [ ] **Step 1: Create handler DTOs `internal/product/handler/dto.go`**

```go
package handler

type createRequest struct {
	Name       string `json:"name" binding:"required"`
	SKU        string `json:"sku" binding:"required"`
	PriceCents int64  `json:"price_cents" binding:"required"`
}

type patchRequest struct {
	Name       *string `json:"name"`
	SKU        *string `json:"sku"`
	PriceCents *int64  `json:"price_cents"`
}
```

- [ ] **Step 2: Create handler implementation `handler.go`**

```go
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"svc-repo/internal/product/service"
	"svc-repo/internal/shared/httpx"
	"svc-repo/internal/shared/paging"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid json body")
		return
	}

	p, err := h.svc.Create(c.Request.Context(), service.CreateInput{
		Name:       req.Name,
		SKU:        req.SKU,
		PriceCents: req.PriceCents,
	})
	if err != nil {
		if httpx.Is(err, service.ErrSKUConflict) {
			httpx.Conflict(c, "sku already exists")
			return
		}
		httpx.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		httpx.BadRequest(c, "invalid id")
		return
	}
	p, err := h.svc.Get(c.Request.Context(), uint(id))
	if err != nil {
		if httpx.Is(err, service.ErrNotFound) {
			httpx.NotFound(c, "product not found")
			return
		}
		httpx.Internal(c)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) List(c *gin.Context) {
	pg, err := paging.Parse(c.Request, paging.DefaultConfig())
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}

	var minP *int64
	var maxP *int64
	if v, ok := parseOptionalInt64Query(c, "min_price"); ok {
		minP = &v
	}
	if v, ok := parseOptionalInt64Query(c, "max_price"); ok {
		maxP = &v
	}

	out, err := h.svc.List(c.Request.Context(), service.ListInput{
		Query:    c.Query("query"),
		MinPrice: minP,
		MaxPrice: maxP,
		Limit:    pg.Limit,
		Offset:   pg.Offset,
	})
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "limit": pg.Limit, "offset": pg.Offset})
}

func (h *Handler) Patch(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		httpx.BadRequest(c, "invalid id")
		return
	}

	var req patchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid json body")
		return
	}

	p, err := h.svc.Patch(c.Request.Context(), uint(id), service.PatchInput{
		Name:       req.Name,
		SKU:        req.SKU,
		PriceCents: req.PriceCents,
	})
	if err != nil {
		if httpx.Is(err, service.ErrNotFound) {
			httpx.NotFound(c, "product not found")
			return
		}
		if httpx.Is(err, service.ErrSKUConflict) {
			httpx.Conflict(c, "sku already exists")
			return
		}
		httpx.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		httpx.BadRequest(c, "invalid id")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), uint(id)); err != nil {
		if httpx.Is(err, service.ErrNotFound) {
			httpx.NotFound(c, "product not found")
			return
		}
		httpx.Internal(c)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseUintParam(c *gin.Context, name string) (uint64, error) {
	return strconv.ParseUint(c.Param(name), 10, 64)
}

func parseOptionalInt64Query(c *gin.Context, name string) (int64, bool) {
	raw := c.Query(name)
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}
```

- [ ] **Step 3: Create routes `routes.go`**

```go
package handler

import "github.com/gin-gonic/gin"

func (h *Handler) Register(r gin.IRoutes) {
	r.POST("/products", h.Create)
	r.GET("/products/:id", h.Get)
	r.GET("/products", h.List)
	r.PATCH("/products/:id", h.Patch)
	r.DELETE("/products/:id", h.Delete)
}
```

- [ ] **Step 4: Create app router `internal/app/router.go`**

```go
package app

import (
	"github.com/gin-gonic/gin"
)

type Routes interface {
	Register(r gin.IRoutes)
}

func NewRouter(productRoutes Routes) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	api := r.Group("")
	productRoutes.Register(api)

	return r
}
```

- [ ] **Step 5: Build**

Run (from `svc-repo/`): `go test ./...`

Expected: PASS compile.

- [ ] **Step 6: Commit**

```bash
git add svc-repo/internal/app svc-repo/internal/product/handler
git commit -m "feat(svc-repo): add Gin handlers and routes for products"
```

---

## Task 7: Wiring + main (DB init + migration + server)

**Files:**
- Create: `svc-repo/internal/app/wire.go`
- Create: `svc-repo/cmd/api/main.go`

- [ ] **Step 1: Create wire `internal/app/wire.go`**

```go
package app

import (
	"svc-repo/internal/product"
	"svc-repo/internal/product/handler"
	"svc-repo/internal/product/repo"
	"svc-repo/internal/product/service"
	"svc-repo/internal/shared/db"

	"gorm.io/gorm"
)

type App struct {
	Router *gin.Engine
	DB     *gorm.DB
}

func Build() (*App, error) {
	gdb, err := db.Open(db.ConfigFromEnv())
	if err != nil {
		return nil, err
	}
	if err := gdb.AutoMigrate(&product.Product{}); err != nil {
		return nil, err
	}

	productRepo := repo.New(gdb)
	productSvc := service.New(productRepo)
	productHandler := handler.New(productSvc)

	router := NewRouter(productHandler)
	return &App{Router: router, DB: gdb}, nil
}
```

NOTE: Add missing Gin import (`github.com/gin-gonic/gin`) at top; keep `App.Router` typed as `*gin.Engine`.

- [ ] **Step 2: Create main `cmd/api/main.go`**

```go
package main

import (
	"log"
	"os"

	"svc-repo/internal/app"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	a, err := app.Build()
	if err != nil {
		log.Fatalf("failed to build app: %v", err)
	}

	if err := a.Router.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
```

- [ ] **Step 3: Run server**

Run (from `svc-repo/`): `go run ./cmd/api`

Expected: server listens on `:8080`.

- [ ] **Step 4: Smoke test with curl**

```bash
curl -sS -X POST "http://localhost:8080/products" \
  -H 'content-type: application/json' \
  -d '{"name":"Keyboard","sku":"KBD-1","price_cents":12999}'

curl -sS "http://localhost:8080/products?query=KBD&limit=10&offset=0"
```

Expected: first returns 201 with JSON product; second returns 200 with `{ "items": [...], "limit": 10, "offset": 0 }`.

- [ ] **Step 5: Commit**

```bash
git add svc-repo/cmd/api svc-repo/internal/app/wire.go
git commit -m "feat(svc-repo): wire app and add runnable main"
```

---

## Task 8: Documentation (how to run + example requests)

**Files:**
- Create: `svc-repo/README.md`

- [ ] **Step 1: Create README**

```md
# svc-repo example (Gin + GORM)

This folder contains a small Products API that demonstrates a 3-layer pattern:

- `handler` (Gin / HTTP)
- `service` (business logic, depends on interfaces)
- `repo` (GORM data access)

## Run

```bash
cd svc-repo
go mod tidy
go run ./cmd/api
```

Environment variables:

- `PORT` (default `8080`)
- `DB_PATH` (default `./data.db`)

## Example requests

Create:

```bash
curl -sS -X POST "http://localhost:8080/products" \
  -H 'content-type: application/json' \
  -d '{"name":"Keyboard","sku":"KBD-1","price_cents":12999}'
```

List:

```bash
curl -sS "http://localhost:8080/products?query=KBD&limit=10&offset=0"
```
```

- [ ] **Step 2: Commit**

```bash
git add svc-repo/README.md
git commit -m "docs(svc-repo): add runnable example README"
```

---

## Plan self-review checklist (completed by author)

- Spec coverage:
  - Endpoints covered in Tasks 6–7.
  - 3-layer boundaries enforced by package structure + repository interface in Task 4.
  - Reusable primitives covered in Task 2.
  - SQLite runtime env vars covered in Tasks 2, 7, 8.
  - Service tests covered in Task 4.
- Placeholder scan:
  - No “TBD/TODO/appropriate error handling” placeholders remain.
- Type consistency:
  - `product.Product` uses `PriceCents` consistently.
  - Service exposes `CreateInput`, `PatchInput`, `ListInput`; repository depends on `service.Patch` and `service.ListParams`.

