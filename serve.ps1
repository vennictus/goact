param(
    [int]$Port = 8080
)

$ErrorActionPreference = "Stop"
$env:GOTELEMETRY = "off"
$env:GOCACHE = Join-Path $PSScriptRoot ".gocache"
$env:GOMODCACHE = Join-Path $PSScriptRoot ".gomodcache"
New-Item -ItemType Directory -Force $env:GOCACHE, $env:GOMODCACHE | Out-Null

$goroot = go env GOROOT
$wasmExecLib = Join-Path $goroot "lib\wasm\wasm_exec.js"
$wasmExecMisc = Join-Path $goroot "misc\wasm\wasm_exec.js"

if (Test-Path $wasmExecLib) {
    Copy-Item $wasmExecLib ".\web\wasm_exec.js" -Force
} elseif (Test-Path $wasmExecMisc) {
    Copy-Item $wasmExecMisc ".\web\wasm_exec.js" -Force
} else {
    throw "wasm_exec.js not found in GOROOT (checked lib\wasm and misc\wasm)."
}

$env:GOOS = "js"
$env:GOARCH = "wasm"
try {
    go build -o ".\web\app.wasm" ".\cmd\demo\"
} finally {
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
}

go run .\cmd\server\ -port $Port -dir web
