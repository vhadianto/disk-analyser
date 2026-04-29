BINARY      := disk-analyser
PKG         := .
BIN_DIR     := bin
INSTALL_DIR ?= /usr/local/bin

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: all build install uninstall test vet fmt run clean tidy release-snapshot release help

all: build

## build: compile the binary into ./bin
build:
	@mkdir -p $(BIN_DIR)
	go build $(LDFLAGS) -o $(BIN_DIR)/$(BINARY) $(PKG)

## install: install binary to $(INSTALL_DIR) (default /usr/local/bin)
install: build
	install -m 0755 $(BIN_DIR)/$(BINARY) $(INSTALL_DIR)/$(BINARY)
	@echo "installed $(INSTALL_DIR)/$(BINARY)"

## uninstall: remove installed binary
uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY)

## test: run all tests
test:
	go test -race -count=1 ./...

## vet: run go vet
vet:
	go vet ./...

## fmt: format all source files
fmt:
	gofmt -s -w .

## tidy: tidy go.mod / go.sum
tidy:
	go mod tidy

## run: build and run against $HOME (override with ARGS=...)
run: build
	./$(BIN_DIR)/$(BINARY) $(or $(ARGS),$$HOME)

## release-snapshot: build a local snapshot release with goreleaser (no publish)
release-snapshot:
	goreleaser release --snapshot --clean

## release: cut a real release (requires a git tag and GITHUB_TOKEN)
release:
	goreleaser release --clean

## clean: remove build artifacts
clean:
	rm -rf $(BIN_DIR) dist

## help: show available targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
