.PHONY: build serve clean copy-wasm-exec

copy-wasm-exec:
	@if [ -f "$$(go env GOROOT)/lib/wasm/wasm_exec.js" ]; then \
		cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/; \
	else \
		cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" web/; \
	fi

build: copy-wasm-exec
	GOOS=js GOARCH=wasm go build -o web/app.wasm ./cmd/demo/

serve: build
	go run ./cmd/server -port 8080 -dir web

clean:
	rm -f web/app.wasm
