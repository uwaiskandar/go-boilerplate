GOHOSTOS:=$(shell go env GOHOSTOS)
GOPATH:=$(shell go env GOPATH)
VERSION=$(shell git describe --tags --always 2>/dev/null || echo "v1.0.0")

API_PROTO_FILES=$(shell find api -name *.proto 2>/dev/null)
INTERNAL_PROTO_FILES=$(shell find internal -name *.proto 2>/dev/null)

.PHONY: init
# Install required code generation tools
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-errors/v2@latest
	go install github.com/google/wire/cmd/wire@latest

.PHONY: config
# Generate internal/conf protobuf files
config:
	protoc --proto_path=./internal \
	       --proto_path=./third_party \
 	       --go_out=paths=source_relative:./internal \
	       $(INTERNAL_PROTO_FILES)

.PHONY: api
# Generate api protobuf, gRPC, and Kratos error files
api:
	protoc --proto_path=./api \
	       --proto_path=./third_party \
 	       --go_out=paths=source_relative:./api \
 	       --go-grpc_out=paths=source_relative:./api \
	       --go-errors_out=paths=source_relative:./api \
	       $(API_PROTO_FILES)

.PHONY: generate
# Run Wire dependency injection generation
generate:
	go generate ./...
	wire gen ./cmd/server

.PHONY: all
# Regenerate config, api, and wire files
all: config api generate

.PHONY: build
# Build server binary
build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/server ./cmd/server

.PHONY: run
# Run server locally
run:
	go run ./cmd/server -conf ./configs

.PHONY: test
# Run unit tests
test:
	go test -v ./...

.PHONY: test-integration
# Run MongoDB integration tests (requires running MongoDB)
test-integration:
	go test -v -tags=integration ./internal/data/...

.PHONY: docker-up
# Build and start service + MongoDB
docker-up:
	docker compose up --build -d

.PHONY: docker-down
# Stop containers
docker-down:
	docker compose down
