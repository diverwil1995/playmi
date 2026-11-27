#!/usr/bin/env bash
# Runs every check that CI runs. Run it before asking for a commit.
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

step "GitHub Actions are pinned to a commit SHA"
if grep -rnE '^\s*-?\s*uses:' "$root/.github" | grep -vE 'uses:\s*[^@]+@[0-9a-f]{40}(\s|$)'; then
  echo "Pin each action to a full commit SHA and name the release in a comment, e.g. @<sha> # v1.2.3"
  exit 1
fi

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

step "gitleaks (commit history and uncommitted changes)"
tool gitleaks git --no-banner --redact --log-level warn "$root"
tool gitleaks git --no-banner --redact --log-level warn --staged "$root"
tool gitleaks git --no-banner --redact --log-level warn --pre-commit "$root"

printf '\nAll checks passed.\n'
