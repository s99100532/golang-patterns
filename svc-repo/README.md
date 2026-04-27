# svc-repo — Gin + GORM example (3-layer pattern)

Runnable HTTP API for a small **Products** domain. It demonstrates clear boundaries between transport, business logic, and persistence so you can add another resource by copying the feature layout (`internal/<feature>/handler`, `service`, `repo`) and shared helpers under `internal/shared/`.

## Layers

1. **HTTP (handlers)** — `internal/product/handler/`  
   Parses and validates JSON and query parameters, maps results and errors to HTTP status codes using shared helpers in `internal/shared/httpx/`.

2. **Service** — `internal/product/service/`  
   Encodes business rules (required fields, SKU uniqueness expectations, list defaults, partial updates). Depends only on a **repository interface** defined in this package, not on GORM or Gin.

3. **Repository** — `internal/product/repo/`  
   GORM implementation of that interface: queries, filters, pagination. No HTTP types.

Shared pieces used across features: database open/migrate (`internal/shared/db/`), pagination parsing (`internal/shared/paging/`), and stable JSON error responses (`internal/shared/httpx/`). Wiring lives in `internal/app/`.

## Run locally

```bash
cd svc-repo
go mod tidy
go run ./cmd/api
```

The server listens on the configured port (see below). SQLite is used by default; the database file is created next to the process working directory unless you override the path.

## Environment variables

| Variable  | Default     | Description                                      |
| --------- | ----------- | ------------------------------------------------ |
| `PORT`    | `8080`      | TCP port the API binds to (`:PORT`).             |
| `DB_PATH` | `./data.db` | SQLite file path passed to GORM.                 |
| `REDIS_ADDR` | *(empty)* | If set, enables Redis cache for `GET /products/:id` (format `host:port`). |
| `REDIS_PASSWORD` | *(empty)* | Optional Redis password. |
| `REDIS_DB` | `0` | Redis database number. |
| `PRODUCT_GET_TTL` | `30s` | TTL for cached `GET /products/:id` responses. |

Examples:

```bash
PORT=3000 DB_PATH=/tmp/products.db go run ./cmd/api
```

## API quick check with curl

Assume default `PORT=8080`. Replace `1` with a real `id` from a create response where needed.

**Create a product**

```bash
curl -sS -X POST http://localhost:8080/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Widget","sku":"WIDGET-1","price_cents":999}'
```

**Get by id**

```bash
curl -sS http://localhost:8080/products/1
```

**List with filters and pagination**

```bash
curl -sS 'http://localhost:8080/products?query=widget&min_price=0&max_price=5000&limit=10&offset=0'
```

**Partial update**

```bash
curl -sS -X PATCH http://localhost:8080/products/1 \
  -H 'Content-Type: application/json' \
  -d '{"price_cents":1299}'
```

**Delete**

```bash
curl -sS -X DELETE http://localhost:8080/products/1
```

## Tests

```bash
go test ./...
```

Service tests use an in-memory fake repository. Repository tests use SQLite with a database file under a temporary directory created by `testing.T.TempDir()` (isolated per test, cleaned up automatically).
