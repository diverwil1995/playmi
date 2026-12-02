#!/usr/bin/env bash
# Builds the production binary with the frontend's static export embedded: backend/bin/server. Run it with
# INSECURE_COOKIES=1 to try it over plain HTTP on the local network.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
dist="$root/backend/internal/web/dist"

(cd "$root/frontend" && npm ci --no-audit --no-fund && npx next build)

find "$dist" -mindepth 1 ! -name .gitkeep -delete
cp -R "$root/frontend/out/." "$dist/"

cd "$root/backend"
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/server ./cmd/server
echo "built backend/bin/server"
