## Goal

Add a Redis-backed cache to the `svc-repo/` example that demonstrates **reusable caching** in the existing 3-layer pattern.

The first slice is intentionally narrow: cache **only** `GET /products/:id`.

## Non-goals

- Caching list endpoints (`GET /products`) or search results
- Complex cache stampede protection or distributed locks
- Redis cluster/sentinel configuration examples
- Observability integrations beyond minimal logging (if any)

## Scope

### Cached operation

- **Service method**: product service `Get(ctx, id)` result
- **HTTP endpoint**: `GET /products/:id`

### Invalidation

Invalidate the cache entry on successful write operations that can affect reads:

- `PATCH /products/:id` → delete the cached `id`
- `DELETE /products/:id` → delete the cached `id`

(`POST /products` does not require invalidation because it creates a new id; the cache is populated on first read.)

### Failure policy

Redis is treated as an optimization:

- If Redis is unavailable or errors occur, fall back to the underlying service/DB and continue serving the request.
- Cache errors must **not** change HTTP semantics (do not turn a 200 into a 500).

## Architecture (recommended)

### Placement: service-layer decorator

Implement caching as a **service decorator** that wraps the existing product service interface.

Why:

- Preserves a reusable boundary: any caller (HTTP or non-HTTP) benefits.
- Avoids importing Gin/HTTP types into the caching code.
- Keeps repository focused on persistence (GORM) only.

### Packages

- `svc-repo/internal/shared/redisx`
  - Redis client initialization from env (and a small interface/adapter if needed)
- `svc-repo/internal/product/servicecache`
  - Product service decorator that adds caching for `Get` and invalidation for `Patch`/`Delete`

### Wiring

In `svc-repo/internal/app/wire.go`:

- If `REDIS_ADDR` is empty → do not enable caching.
- If `REDIS_ADDR` is set → create redis client and wrap product service with the cache decorator before passing it to the handler.

## Cache contract

### Key format

- `products:v1:id:<id>`

Notes:

- Version prefix (`v1`) allows changing serialization/shape without collisions.
- Use decimal id (same as path param).

### Value format

- JSON-encoded `product.Product` as returned by the service/repo layer.

### TTL

- Env var: `PRODUCT_GET_TTL` (duration string, e.g. `30s`, `2m`)
- Default: `30s`

### Read path (Get)

1. Compute cache key.
2. Attempt Redis `GET`.
3. If hit:
   - Unmarshal JSON → return product
4. If miss or error:
   - Call underlying `svc.Get(ctx, id)`
   - On success: marshal JSON and `SET` with TTL (best-effort)
   - Return result (regardless of cache write success)

### Write path (Patch/Delete)

1. Call underlying `svc.Patch/Delete`.
2. If success:
   - Best-effort `DEL` cache key for the id
3. Return underlying result

## Configuration

Environment variables:

- `REDIS_ADDR` (host:port). If empty, caching is disabled.
- `REDIS_PASSWORD` (optional)
- `REDIS_DB` (int, default `0`)
- `PRODUCT_GET_TTL` (duration string, default `30s`)

## Testing

- Unit tests for the cache decorator using a fake cache client:
  - cache hit returns without calling underlying service
  - cache miss calls underlying service then populates cache
  - redis failures fall back to underlying service
  - Patch/Delete invalidate after success

## Success criteria

- With Redis disabled (no `REDIS_ADDR`), behavior is unchanged and tests pass.
- With Redis enabled, `GET /products/:id` uses cache on repeated requests, and writes invalidate the cached id.

