BUILD_DIR := ../../dist
WEB_DIR := $(BUILD_DIR)/web
WEB_SOURCE := static/gomeboycolor
GOEXE := $(shell go env GOEXE)

.PHONY: all prepare gbc-wasm server
all: gbc-wasm

gbc-wasm:
	mkdir -p "$(WEB_DIR)/css" "$(WEB_DIR)/js" "$(WEB_DIR)/wasm"
	GOARCH=wasm GOOS=js go build -mod=readonly -ldflags "-X main.BUILD_DATE=$$(date -u +%Y-%m-%dT%H:%M:%S)" -o "$(WEB_DIR)/wasm/gbc.wasm" .
	@build_id=$$(go tool buildid "$(WEB_DIR)/wasm/gbc.wasm") && test -n "$$build_id" && \
	sed "s|__WASM_BUILD_ID__|$$build_id|g" "$(WEB_SOURCE)/index.html" > "$(WEB_DIR)/index.html"
	cp "$(WEB_SOURCE)"/css/*.css "$(WEB_DIR)/css/"
	cp $(filter-out $(WEB_SOURCE)/js/wasm_exec.js,$(wildcard $(WEB_SOURCE)/js/*.js)) "$(WEB_DIR)/js/"
	install -m 644 "$$(go env GOROOT)/lib/wasm/wasm_exec.js" "$(WEB_DIR)/js/wasm_exec.js"

server: gbc-wasm
	@stage=$$(mktemp -d "$(BUILD_DIR)/.wasm-server.XXXXXX") && \
	trap 'rm -rf "$$stage"' EXIT && \
	mkdir "$$stage/static" && \
	cp -R "$(WEB_DIR)" "$$stage/static/gomeboycolor" && \
	cp gomeboycolor-wasm-server.go "$$stage/" && \
	(cd "$$stage" && go build -mod=readonly -o "gomeboycolor-wasm-server$(GOEXE)" gomeboycolor-wasm-server.go) && \
	mv "$$stage/gomeboycolor-wasm-server$(GOEXE)" "$(BUILD_DIR)/"

prepare:
	go mod tidy
