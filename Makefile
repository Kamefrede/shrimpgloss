GO ?= go
GOLANGCI_LINT ?= golangci-lint

NATIVE_EXAMPLE ?= ./examples/renderer
COMPONENTS_EXAMPLE ?= ./examples/components
GAMEKIT_EXAMPLE ?= ./examples/gamekit
WASM_OUT ?= ./bin/renderer.wasm
COMPONENTS_WASM_OUT ?= ./bin/components.wasm
GAMEKIT_WASM_OUT ?= ./bin/gamekit.wasm

.PHONY: all deps fmt lint build example-native example-wasm example-components-native example-components-wasm example-gamekit-native example-gamekit-wasm clean

all: fmt lint build example-wasm

deps:
	$(GO) mod tidy
	$(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

fmt:
	$(GOLANGCI_LINT) fmt

lint:
	$(GOLANGCI_LINT) run ./...

build:
	$(GO) build ./...

example-native:
	$(GO) run $(NATIVE_EXAMPLE)

example-wasm:
	mkdir -p ./bin
	GOOS=js GOARCH=wasm $(GO) build -o $(WASM_OUT) $(NATIVE_EXAMPLE)

example-components-native:
	$(GO) run $(COMPONENTS_EXAMPLE)

example-components-wasm:
	mkdir -p ./bin
	GOOS=js GOARCH=wasm $(GO) build -o $(COMPONENTS_WASM_OUT) $(COMPONENTS_EXAMPLE)

example-gamekit-native:
	$(GO) run $(GAMEKIT_EXAMPLE)

example-gamekit-wasm:
	mkdir -p ./bin
	GOOS=js GOARCH=wasm $(GO) build -o $(GAMEKIT_WASM_OUT) $(GAMEKIT_EXAMPLE)

clean:
	rm -rf ./bin
