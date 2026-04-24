## Goal

Create a runnable example API under `svc-repo/` using Gin + GORM that demonstrates the “svc-repo” 3-layer pattern with explicit reusability boundaries:

- HTTP layer (handlers/controllers)
- Service layer (business logic)
- Repository layer (data access)

The example should be easy to extend to new resources without copy/paste and should remain testable by depending on interfaces at the service boundary.

## Non-goals

- Production-grade authn/authz, observability, OpenAPI generation
- Complex domain modeling or DDD ceremonies
- Multi-database support beyond what GORM already provides

## Example domain: Products

### Product model

- `id` (uint/uint64 primary key)
- `name` (string, required)
- `sku` (string, required, unique)
- `price_cents` (int64, required, >= 0)
- `created_at`, `updated_at`

### Endpoints

- `POST /products`
  - Create a product.
- `GET /products/:id`
  - Fetch a product by id.
- `GET /products`
  - List products with filters:
    - `query` (matches name or sku, substring)
    - `min_price`, `max_price` (in cents)
    - `limit`, `offset` (pagination)
- `PATCH /products/:id`
  - Partial update (any subset of name/sku/price).
- `DELETE /products/:id`
  - Delete by id.

### Error semantics (HTTP)

- 400: invalid request payload / query params
- 404: product not found
- 409: SKU conflict (unique constraint)
- 500: unexpected errors

All error responses are returned in a shared, stable JSON shape.

## Architecture: “feature package” + shared primitives (recommended)

### Directory layout (under `svc-repo/`)

- `cmd/api/`
  - `main.go` (wire everything, start Gin)
- `internal/product/`
  - `handler/` (Gin handlers + DTOs)
  - `service/` (business logic)
  - `repo/` (GORM implementation)
  - `model.go` (GORM model for products)
- `internal/shared/`
  - `db/` (GORM init, migrations helpers)
  - `httpx/` (error shape + mapping helpers)
  - `paging/` (limit/offset parsing + defaults)
- `internal/app/`
  - `router.go` (route registration)
  - `wire.go` (construct dependencies)

### Layer boundaries

- **Handlers**:
  - Own request/response DTOs
  - Validate payloads and query params
  - Translate service errors into HTTP responses via `shared/httpx`
- **Services**:
  - Depend on repository interfaces (not GORM)
  - Contain business rules:
    - SKU must be unique
    - Default paging values
    - Partial update semantics
  - Optionally own transactions (if/when needed)
- **Repositories**:
  - Implement interfaces using GORM
  - No HTTP concerns, no Gin types
  - Queries for list/search/filters/pagination

### Reusability strategy

- Keep “shared” utilities small and stable:
  - Pagination parsing usable by any handler
  - HTTP error mapping usable by any handler
  - DB init usable by any service/repo
- Keep service layer reusable by:
  - Defining `ProductRepository` interface in `internal/product/service`
  - Providing a GORM-backed implementation in `internal/product/repo`
  - Providing an in-memory fake for tests (in `internal/product/service` tests)

## Persistence/runtime

- Use SQLite by default for zero-dependency local runs.
- Provide env-based configuration for DB path and server port:
  - `DB_PATH` (default `./data.db`)
  - `PORT` (default `8080`)
- On startup:
  - Initialize GORM
  - Auto-migrate product model

## Testing

- Service tests:
  - Use an in-memory repository fake (table-driven tests)
  - Validate SKU conflict behavior and partial update semantics
- Repository tests (optional for this example):
  - Lightweight integration test using SQLite in-memory mode

## Success criteria

- `go run ./cmd/api` starts a working API under `svc-repo/`
- Clear, readable 3-layer boundaries
- Adding a second resource would be straightforward by following the same feature package structure

