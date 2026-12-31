GO ?= go
PROTOC_VERSION := 36.2
PROTOC_GEN_GO_VERSION := 1.36.12
PROTOC_GEN_GO_GRPC_VERSION := 1.6.2
GATEWAY_VERSION := 2.32.0
export PATH := $(CURDIR)/.tools/bin:$(PATH)
.PHONY: tools tools-check generate build test test-integration verify db-up migrate-up run
tools:
	GOBIN=$(CURDIR)/.tools/bin $(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@v$(PROTOC_GEN_GO_VERSION)
	GOBIN=$(CURDIR)/.tools/bin $(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v$(PROTOC_GEN_GO_GRPC_VERSION)
	GOBIN=$(CURDIR)/.tools/bin $(GO) install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v$(GATEWAY_VERSION)
	GOBIN=$(CURDIR)/.tools/bin $(GO) install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v$(GATEWAY_VERSION)
tools-check:
	test "$$(protoc --version)" = 'libprotoc $(PROTOC_VERSION)'
	test "$$(protoc-gen-go --version)" = 'protoc-gen-go v$(PROTOC_GEN_GO_VERSION)'
	protoc-gen-go-grpc --version | grep -Fx 'protoc-gen-go-grpc $(PROTOC_GEN_GO_GRPC_VERSION)'
	$(GO) version -m .tools/bin/protoc-gen-grpc-gateway | grep -F 'v$(GATEWAY_VERSION)'
	$(GO) version -m .tools/bin/protoc-gen-openapiv2 | grep -F 'v$(GATEWAY_VERSION)'
generate: tools-check
	sh scripts/generate.sh
build:
	$(GO) build ./...
test:
	$(GO) test ./...
test-integration:
	test -n "$$SCHOOL_TEST_DSN"
	$(GO) test -count=1 -v ./tests/integration
verify:
	$(GO) mod verify
	$(GO) vet ./...
	$(GO) test -race ./...
db-up:
	docker compose -f deploy/local/compose.yaml up -d --wait
migrate-up:
	$(GO) run ./backend/cmd/migrate
run:
	$(GO) run ./backend/cmd/server
