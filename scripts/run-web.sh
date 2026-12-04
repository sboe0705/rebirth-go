#!/usr/bin/env bash
# Builds the browser version and serves it locally for testing.
# Usage: ./scripts/run-web.sh [port]   (default 8080), then open http://localhost:<port>/
set -euo pipefail
cd "$(dirname "$0")/.."
port="${1:-8080}"
./scripts/build-web.sh
echo "Serving on http://localhost:${port}/ (Ctrl+C to stop)"
exec python3 -m http.server "$port" --bind 127.0.0.1 -d bin/web
