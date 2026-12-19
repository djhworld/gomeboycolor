gbc-wasm: prepare 
	GOARCH=wasm GOOS=js go build -ldflags "-X main.BUILD_DATE=`date -u +%Y-%m-%dT%H:%M:%S`" -o static/gomeboycolor/wasm/gbc.wasm .
	cp "`go env GOROOT`/lib/wasm/wasm_exec.js" static/gomeboycolor/js/wasm_exec.js

server: gbc-wasm
	go install gomeboycolor-wasm-server.go


prepare:
	go mod tidy
