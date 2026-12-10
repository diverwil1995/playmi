---
name: maintain-verify
description: Check that playmi's verify skill and feature map (.claude/skills/verify/) still match the app. Reads the source for each feature to find drift, runs every browser test, sorts problems into wrong map, missing harness or broken app, and leaves fixes uncommitted for the maintainer. Run only when the maintainer types /maintain-verify.
disable-model-invocation: true
---

# Maintain the verify skill and the feature map

Every change to the app can leave the feature map out of date. This is the upkeep routine for
`.claude/skills/verify/`. The unit is a feature, not every sentence: each feature file is checked against the
source and each feature is driven in a browser.

It runs only when the maintainer asks, because it costs Claude usage. Good moments: after several screens have
changed, or before pushing a batch of changes.

## Outcome (report exactly one)

- **clean**: every feature was checked against the source and driven; nothing needs changing
- **changed**: verified fixes are left in the working tree (no branch, no commit) for the maintainer to decide on
- **blocked**: the run could not finish or a fix cannot be made safely. Say where it stopped

## What may change

Only verification files: `.claude/skills/verify/` (SKILL.md, features/) and `frontend/e2e/`.
**Never the product code**: when the map describes behavior the app no longer has, decide whether the map is out
of date (fix the map) or the app regressed (report it; never bend the map to match).

## Steps

1. **Index**: read `features/README.md` and compare it with the feature files next to it; fix missing, extra or
   broken links. `scripts/check-features.sh` already checks that every sub-feature ID has a browser test, so do
   not redo that.

2. **Source**: for each feature file, find the screens it describes (`frontend/app/`, `frontend/games/<name>/`,
   `frontend/lib/`, and `backend/internal/game/<name>` or `backend/internal/room` where the rules decide what is
   shown) and answer "how does this feature work now". Mark where the map may be out of date, with file
   locations. Read-only subagents, one per feature file, may do this in parallel; this step neither drives the
   app nor edits files.

3. **Missing features**: list what players can see that changed since the map last changed:
   ```bash
   since=$(git log -1 --format=%cI -- .claude/skills/verify/features)
   git log --since="$since" --format='%h %s' -- frontend/app frontend/games frontend/lib frontend/messages backend/internal/game backend/api/openapi.yaml
   ```
   A new screen, button or flow counts as missing from the map only with a concrete source location.

4. **Drive**: run the tests even when the source looks right: `scripts/e2e.sh --project=android` (every test).
   The iphone project runs only in CI for now (`docs/todo.md`, To verify); say so in the report. Three rules:
   - On anything odd in the environment (a server that does not start, unexplained errors), rerun once before
     drawing a conclusion; never conclude from an unhealthy run
   - Keep the evidence (screenshots and traces in `frontend/test-results/`) and give their paths in the report
   - An entry in the map that no test reaches (for example a second button for the same feature): write a test
     that drives it once, then delete it or add it to the spec for good

5. **Sort** each problem, using the failure's screenshot and error context:
   - **Wrong map**: the description or a test id does not match the screen. Fix the map (and its spec)
   - **Missing harness**: the app works but the test cannot drive it (timing, a new kind of dialog). Fix
     `frontend/e2e/`, run it again, and as the verify skill requires, break the feature on purpose to see the
     test fail
   - **Broken app**: the behavior is wrong. Record it for the report; it is not part of this run's fixes

6. **Finish**: when changed, reread every edited file, run `scripts/check-features.sh`, `npm run typecheck` (in
   `frontend/`) and `scripts/e2e.sh --project=android` until all pass, then stop. The report gives the evidence
   for each fix (which check, which screenshot). If the maintainer asks for a commit, follow the root `CLAUDE.md`
   (`scripts/check.sh` and doc-sync first). When clean or blocked, report the coverage as it was.

Notes from the run (features covered, entries that could not be reached, confirmed drift) go in the scratchpad,
not in a commit.

## Report

```
## maintain-verify: <clean / changed / blocked>

### Coverage
- Checked against the source: <feature files>
- Driven: scripts/e2e.sh --project=android, <N> passed / <M> failed; iphone not run locally
- Not reached: <entry and the missing precondition> (or "none")

### Fixes (changed only)
1. <file>: <what was out of date> -> <what it says now> (evidence: <check or screenshot>)

### App problems (not fixed in this run)
- <what happens, how to reproduce, evidence>
```
