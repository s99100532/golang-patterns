# smi — Gin + GORM example (3-layer pattern + single-method interfaces)

Runnable HTTP API for a small **Products** domain. This mirrors `svc-repo/` behavior and directory layout, but demonstrates the **single-method interfaces (SMI)** pattern at the service↔repo and handler↔service boundaries.

## Run locally

```bash
cd smi
go mod tidy
go run ./cmd/api
```

## Environment variables

| Variable  | Default     | Description                          |
| --------- | ----------- | ------------------------------------ |
| `PORT`    | `8080`      | TCP port the API binds to (`:PORT`). |
| `DB_PATH` | `./data.db` | SQLite file path passed to GORM.     |

Optional Redis caching for `GET /products/:id` (matches `svc-repo`):

| Variable           | Default  | Description                         |
| ------------------ | -------- | ----------------------------------- |
| `REDIS_ADDR`       | (unset)  | Redis address; if set enables cache |
| `REDIS_PASSWORD`   | (unset)  | Redis password                      |
| `REDIS_DB`         | `0`      | Redis DB index                      |
| `PRODUCT_GET_TTL`  | `30s`    | TTL for cached product-get          |

## Tests

```bash
go test ./...
```

