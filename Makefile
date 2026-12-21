BUILD_DIR := $(CURDIR)/dist
GOEXE := $(shell go env GOEXE)

.PHONY: all build terminal glfw wasm prepare
all: build

build: terminal glfw wasm

terminal:
	mkdir -p "$(BUILD_DIR)"
	cd frontends/terminal && go build -mod=readonly -o "$(BUILD_DIR)/gomeboycolor-terminal$(GOEXE)" .

glfw:
	mkdir -p "$(BUILD_DIR)"
	cd frontends/glfw && go build -mod=readonly -o "$(BUILD_DIR)/gomeboycolor-glfw$(GOEXE)" .

wasm:
	$(MAKE) -C frontends/wasm server

prepare:
	go mod tidy
	$(MAKE) -C frontends/wasm prepare
	$(MAKE) -C frontends/terminal prepare
	$(MAKE) -C frontends/glfw prepare
