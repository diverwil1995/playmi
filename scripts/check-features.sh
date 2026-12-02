#!/usr/bin/env bash
# Checks that the feature map in .claude/skills/verify/features/ and the browser tests agree: every sub-feature ID
# is driven by a test tagged with it, unless its line says "Not driven:", and every tag names an ID in the map.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
features="$root/.claude/skills/verify/features"
specs="$root/frontend/e2e"

# The lines of each file's Sub-features section, which look like "- Q3 Reveal: ...".
subfeatures="$(awk '/^## /{in_section = ($0 == "## Sub-features")} in_section && /^- [A-Z][0-9]+ /' "$features"/*.md)"
ids="$(awk '{print $2}' <<<"$subfeatures" | sort)"
undriven="$(grep -E 'Not driven:' <<<"$subfeatures" | awk '{print $2}' | sort || true)"
tags="$(grep -hoE '"@[A-Z][0-9]+"' "$specs"/*.spec.ts | tr -d '"@' | sort -u)"

failed=0
for id in $(uniq -d <<<"$ids"); do
  echo "$id is listed twice in $features; give each sub-feature its own ID"
  failed=1
done
for id in $(comm -23 <(sort -u <<<"$ids") <(sort -u <<<"$undriven") | comm -23 - <(echo "$tags")); do
  echo "$id has no test: tag the tests that drive it with \"@$id\", or end its line with \"Not driven: <reason>.\""
  failed=1
done
for id in $(comm -12 <(echo "$undriven") <(echo "$tags")); do
  echo "$id is marked Not driven but a test is tagged with it; remove the marker from its line"
  failed=1
done
for id in $(comm -13 <(sort -u <<<"$ids") <(echo "$tags")); do
  echo "@$id is not a sub-feature in $features; add it there or fix the tag"
  failed=1
done
exit "$failed"
