#!/usr/bin/env bash
# Runs the browser tests: real phones' browsers against the Go server and next dev. Arguments go to Playwright,
# for example --project=android. The first run needs the browsers: npx playwright install chromium webkit
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root/frontend"
npx playwright test "$@"
