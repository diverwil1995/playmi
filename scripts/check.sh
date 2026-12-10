#!/usr/bin/env bash
# Runs every check that CI runs except the browser tests (scripts/e2e.sh). Run it and the doc-sync skill before
# asking for a commit. CI runs it too, with CI=true, which skips the checks that only make sense on a laptop.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root/backend"

# Each tool has its own modfile so that its dependencies cannot clash with ours or with each other.
tool() {
  local name="$1"
  shift
  go tool -modfile="tools/$name.mod" "$name" "$@"
}

step() { printf '\n== %s\n' "$1"; }

if [ "${CI:-}" != "true" ]; then
  step "the pre-commit hook is enabled"
  if [ "$(git config core.hooksPath || true)" != ".githooks" ]; then
    echo "The pre-commit hook that blocks secrets is off; from the repository root run: git config core.hooksPath .githooks"
    exit 1
  fi
fi

step "GitHub Actions are pinned to a commit SHA"
if grep -rnE '^\s*-?\s*uses:' "$root/.github" | grep -vE 'uses:\s*[^@]+@[0-9a-f]{40}(\s|$)'; then
  echo "Pin each action to a full commit SHA and name the release in a comment, e.g. @<sha> # v1.2.3"
  exit 1
fi

step "CI's Playwright image matches @playwright/test"
image="$(grep -oE 'mcr\.microsoft\.com/playwright:v[0-9.]+' "$root/.github/workflows/ci.yml" | sed 's/.*:v//')"
package="$(grep -oE '"@playwright/test": "[0-9.]+"' "$root/frontend/package.json" | grep -oE '[0-9]+\.[0-9.]+')"
if [ "$image" != "$package" ]; then
  echo "ci.yml uses the Playwright $image image but frontend/package.json pins $package; change the image tag and digest"
  exit 1
fi

step "every sub-feature in the verify skill's feature map has a browser test"
"$root/scripts/check-features.sh"

step "go mod tidy"
go mod tidy -diff

step "generated code matches api/openapi.yaml"
generated="$(mktemp)"
trap 'rm -f "$generated"' EXIT
tool oapi-codegen -config api/oapi-codegen.yaml -o "$generated" api/openapi.yaml
if ! diff -q "$generated" internal/httpapi/openapi.gen.go >/dev/null; then
  echo "internal/httpapi/openapi.gen.go is out of date; run go generate ./internal/httpapi"
  exit 1
fi

step "golangci-lint (includes gofumpt and go vet)"
tool golangci-lint run ./...

step "go test -race -shuffle=on"
go test -race -shuffle=on ./...

step "govulncheck"
tool govulncheck ./...

step "frontend: npm ci"
(cd "$root/frontend" && npm ci --no-audit --no-fund --loglevel=error)

step "frontend: API types match api/openapi.yaml"
api_types="$(mktemp)"
trap 'rm -f "$generated" "$api_types"' EXIT
(cd "$root/frontend" && npx openapi-typescript ../backend/api/openapi.yaml -o "$api_types" --silent)
if ! diff -q "$api_types" "$root/frontend/lib/api.gen.ts" >/dev/null; then
  echo "frontend/lib/api.gen.ts is out of date; run npm run api-types in frontend"
  exit 1
fi

step "frontend: oxlint"
(cd "$root/frontend" && npm run --silent lint)

step "frontend: typecheck and static build"
(cd "$root/frontend" && npx tsc --noEmit && npx next build >/dev/null)

step "frontend: npm audit"
(cd "$root/frontend" && npm audit --audit-level=moderate)

step "gitleaks (commit history and uncommitted changes)"
tool gitleaks git --no-banner --redact --log-level warn "$root"
tool gitleaks git --no-banner --redact --log-level warn --staged "$root"
tool gitleaks git --no-banner --redact --log-level warn --pre-commit "$root"

printf '\nAll checks passed.\n'
