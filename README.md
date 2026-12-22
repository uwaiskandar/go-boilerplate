# Go Microservice Boilerplate (Go-Kratos + gRPC + MongoDB)

Production-ready Go microservice boilerplate built with **Go-Kratos v2**, **gRPC**, **Google Wire** (compile-time DI), and **MongoDB Go Driver v2**.

## Architecture

```text
Client (gRPC)
  -> internal/server   (Kratos gRPC server, recovery, tracing, metadata, logging, validate)
  -> internal/service  (Protobuf <-> domain translation)
  -> internal/biz      (Domain entities, repository interface, usecases)
  -> internal/data     (MongoDB repository implementation & BSON mapping)
  -> MongoDB
```

## Directory Layout

- `api/item/v1/` — Protobuf service contracts (`item.proto`) and typed Kratos errors (`error_reason.proto`).
- `cmd/server/` — Application entrypoint (`main.go`) and Wire DI injector (`wire.go`).
- `configs/config.yaml` — Runtime configuration (overridable via `APP_*` environment variables).
- `internal/conf/` — Protobuf-typed configuration schema (`conf.proto`).
- `internal/biz/` — Core business logic (`ItemUsecase`) and `ItemRepo` interface.
- `internal/data/` — MongoDB client lifecycle, startup ping, unique indexes, and CRUD repository.
- `internal/server/` — Kratos gRPC server setup (health check + reflection registered automatically).
- `internal/service/` — gRPC handler implementing `v1.ItemServiceServer`.
- `third_party/` — Place external `.proto` includes here (e.g., `errors/errors.proto` from Kratos).

## Prerequisites

1. **Go 1.22+** (update from Go 1.20 if not yet upgraded).
2. **`protoc`** (or `buf`) installed and on your `PATH`.
3. **Docker** (optional, for local MongoDB and containerized runs).

## Quick Start

### 1. Install codegen tools

```bash
make init
```

Or on Windows PowerShell:

```powershell
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
go install github.com/go-kratos/kratos/cmd/protoc-gen-go-errors/v2@latest
go install github.com/google/wire/cmd/wire@latest
```

### 2. Add `third_party/errors/errors.proto`

Copy `errors/errors.proto` from `github.com/go-kratos/kratos/v2` into `third_party/errors/errors.proto` (or run `kratos new` once to grab Kratos' standard `third_party/` folder).

### 3. Generate protobuf, errors, and Wire code

```bash
make all
go mod tidy
```

### 4. Start MongoDB & run the service

```bash
docker compose up -d mongodb
make run
```

Or run both the service and MongoDB together:

```bash
make docker-up
```

### 5. Test with `grpcurl`

Server reflection and `grpc.health.v1` are enabled by default in `configs/config.yaml`:

```bash
# Health check
grpcurl -plaintext localhost:9000 grpc.health.v1.Health/Check

# List services
grpcurl -plaintext localhost:9000 list

# Create an item
grpcurl -plaintext -d '{"sku":"SKU-001","name":"Keyboard","description":"Mechanical","price":99.5}' \
  localhost:9000 item.v1.ItemService/CreateItem

# List items
grpcurl -plaintext -d '{"page":1,"page_size":10}' \
  localhost:9000 item.v1.ItemService/ListItems
```

## Running Tests

```bash
# Unit tests (biz + service)
make test

# MongoDB integration tests (requires running MongoDB)
make test-integration
```

## Renaming the Module

Replace `go-boilerplate` with your own module path (e.g., `github.com/your-org/your-service`) in:
- `go.mod`
- `*.proto` `go_package` options
- Go import paths across `cmd/` and `internal/`

Then re-run `make all && go mod tidy`.
