.PHONY: all
all: prepare

.PHONY: prepare
prepare:
	go mod tidy
	cd frontends/wasm && make prepare
	cd frontends/terminal && make prepare
	cd frontends/glfw && make prepare
