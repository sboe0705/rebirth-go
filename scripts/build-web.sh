#!/usr/bin/env bash
# Builds the browser version (WebAssembly) into bin/web/; serve that folder over HTTP.
# In the browser the game always uses random maps.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p bin/web
GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o bin/web/rebirth.wasm ./cmd/rebirth
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/index.html bin/web/
echo "-> bin/web/"
