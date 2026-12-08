PREFIX?=$(shell pwd)
NAME := pomerium-cli
PKG := github.com/pomerium/cli

BUILDDIR := ${PREFIX}/dist
BINDIR := ${PREFIX}/bin

# Keep cgo disabled on Linux, to avoid the cgo version of the Go standard
# library 'net' package. On macOS and Windows we need cgo for the system cert
# store integrations, but as of Go 1.20 the 'net' package does not use cgo on
# macOS, and the 'net' package never used cgo on Windows (see
# https://go.dev/doc/go1.20#cgo).
ifeq ($(shell uname),Linux)
	export CGO_ENABLED=0
endif

GO ?= "go"
GOTAGS = -tags embed_pomerium
GO_LDFLAGS=-ldflags "-s -w"

.PHONY: all
all: clean lint test build

.PHONY: test
test: ## test everything
	go test $(GOTAGS) ./...

.PHONY: lint
lint:
	@echo "==> $@"
	$(GO) run ./pkg/tools/get-tools.go && \
	./bin/golangci-lint run --fix --timeout=20m ./...

.PHONY: tidy
tidy: ## run go mod tidy
	go mod tidy -compat=1.19

.PHONY: tools
tools: generate

.PHONY: generate
generate:
	@echo "==> $@"
	go run github.com/bufbuild/buf/cmd/buf@v1.51.0 generate

.PHONY: clean
clean: ## Cleanup any build binaries or packages.
	@echo "==> $@"
	$(RM) -r $(BINDIR)
	$(RM) -r $(BUILDDIR)

.PHONY: build
build: ## Build everything.
	@echo "==> $@"
	@go build $(GOTAGS) $(GO_LDFLAGS) -o $(BINDIR)/$(NAME) ./cmd/"$(NAME)"

.PHONY: snapshot
snapshot: ## Create release snapshot
	goreleaser release --snapshot --clean


.PHONY: help
help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
