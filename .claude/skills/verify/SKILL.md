---
name: verify
description: Drive playmi in phone-sized browsers with the Playwright tests in frontend/e2e and collect screenshots that show a change works. Use after changing anything players can see and before reporting it done; when the maintainer describes a problem by what is on screen, find the feature and its test ids in features/ first.
---

# Verify playmi

`frontend/e2e/` drives the real stack (the Go server proxying to `next dev`) with Playwright, two or more phones
per test, each its own browser context. What each feature does, how to reach it and what to check is in
[features/](features/README.md); read that index first.

## Launch

```bash
scripts/e2e.sh --project=android                     # every test (about a minute after the first start)
scripts/e2e.sh --project=android --grep @Q3          # the tests of one sub-feature
scripts/e2e.sh --project=android quiz.spec.ts        # one spec file
```

Nothing needs to run first: `frontend/playwright.config.ts` starts `next dev` on 13000 and the Go server on 18080
and stops them afterwards. A dev setup on 3000 and 8080 does not interfere. The first run needs the browsers:
`cd frontend && npx playwright install chromium webkit`.

The iphone project (WebKit) does not run on macOS 14 (`docs/todo.md`, To verify): there, pass
`--project=android` and say so when reporting. Newer macOS runs both projects.

## Drive

- Specs are `frontend/e2e/<feature>.spec.ts`, one per feature file; shared phone helpers are in `e2e/phones.ts`
  (`test`, `newPhone`, `createRoom`, `joinByQR`, `twoPhonesInARoom`, `threePhonesInARoom`, `fillProfile`,
  `expectFitsScreen`)
- Every test carries the sub-feature IDs it drives as Playwright tags (`{ tag: ["@F3", "@F4"] }`).
  `scripts/check-features.sh` (part of `scripts/check.sh`) fails when an ID in features/ has no test, or a tag
  names no ID
- Find elements by `getByTestId`; compare text through `t()` and `translate()` from `lib/i18n`, never a literal
  string, because the interface has two languages (decision 11). The test ids are in the feature files
- A game needs two phones in the room before the owner can start, Quack & Cluck three; `twoPhonesInARoom` gives
  Alice (owner) and Bob, `threePhonesInARoom` adds Carol
- Exploring something once: write a test, run it, delete it. Do not leave exploration in `e2e/`

## Evidence

- Explicit screenshots (`info.outputPath(...)`) land in `frontend/test-results/<test>-<project>/` and stay there
  until the next run. Take them before and after the action being verified, not only at the end
- For a full record of a run, add `--trace on`, then `npx playwright show-trace <test-results/.../trace.zip>`;
  failures keep a trace anyway
- A new or changed test must be seen to fail: break the feature on purpose, run the test, see it FAIL, restore
  the feature and see it PASS
- A failing test is never loosened to pass: if the map is wrong, fix the map; if the app is broken, report it
- Report the command, the result per test, and the paths of the key screenshots. Say "not verified" for what the
  browsers cannot show: real iPhone Safari, a room of 50 phones, a phone that locks and wakes, real Wi-Fi drops

## Helpers

| Command | Purpose |
|---|---|
| `scripts/e2e.sh [playwright args]` | Run the browser tests |
| `scripts/check-features.sh` | Every sub-feature ID has a test and every tag has an ID |
| `npx playwright test --list --grep @R7` (in `frontend/`) | Which tests drive one sub-feature |
