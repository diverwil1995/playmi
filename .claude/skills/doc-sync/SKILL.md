---
name: doc-sync
description: Before asking for a commit, check whether the changes make CLAUDE.md, the rulebooks, docs/todo.md, code comments, the changelog, the privacy policy or the verify feature map wrong or incomplete, and propose the edits for the maintainer to approve. Run it with scripts/check.sh before every commit request, and when the maintainer types /doc-sync. Takes an optional git range (HEAD~1, abc123..def456).
---

# doc-sync

Documents follow the code, but only what is worth recording: write less rather than copy what the code already says.
Report to the maintainer in the language they use; everything written to files is in English (CLAUDE.md, Conventions).

## 1. Range

- Without an argument: what is not committed yet (`git diff HEAD`, untracked files). doc-sync runs before each
  commit, so earlier commits were checked when they were made
- With one, use it as the git range, to check commits that were made without doc-sync; a single commit such as
  `HEAD~1` means `HEAD~1..HEAD`
- Nothing in range: say there is nothing to check and stop

Read `git diff --stat` for the range (and `git log --format='%h %s' <range>` when it has commits), then the diffs
that matter. A range that only
touches `*.md` still gets step 3 (do the documents contradict each other, do the sections they cite still exist);
the other steps may be skipped.

## 2. Documents to check

Use the Documents table in the root `CLAUDE.md` (section 6) and its Layout (section 3); do not keep another map here.
Usually:

- Room, realtime or HTTP behaviour, or a new product rule -> `CLAUDE.md` (Product rules, Decisions, Architecture)
- `backend/internal/game/<name>` or `frontend/games/<name>` -> `docs/games/<name>.md`
- Anything players see -> `.claude/skills/verify/features/` (the feature map)
- Tools, scripts, CI, commands -> `CLAUDE.md` Development
- Work finished or left open -> `docs/todo.md`; a roadmap step done -> also `Status:` at the top of `CLAUDE.md`

## 3. Check each document

Read only the parts that the change touches, and decide:

1. **Now wrong**: a behaviour, rule, command or path that no longer matches the code -> fix it
2. **Removed**: the code is gone but the document still describes it -> delete it; documents shrink too
3. **Worth adding**: by the filter below
4. **Stale references**: for every renamed or removed file, function, test id, sub-feature ID or heading,
   `git grep` the old name and fix what still points at it

### What is worth writing

Write:
- The why that the code cannot show: the reason for a decision, what is deliberately not done
- Links across files or layers: changing A means changing B
- Product rules, appended to the Decisions in `CLAUDE.md` with the next number; never renumber
- Game rules, in the rulebook only (decision 8), with their status (Decided, Default, Open)
- Traps that cost time, and open work (`docs/todo.md`, never TODO comments)

Do not write:
- Lists of files, functions, endpoints, tests or pages, or counts of them (`openapi.yaml` and the code are the truth)
- What was done and when: git log and the changelog hold that
- Verification records such as "passed in Playwright"

Explanation that concerns one file goes in a comment in that file, not in a document.

## 4. Code comments

- In the files the change touches: does the file's opening comment, or the comment of a changed function or type,
  contradict the new behaviour? Comments explain why and never justify a workaround (CLAUDE.md, Conventions)
- Generated files (`openapi.gen.go`, `api.gen.ts`) are never edited; change `api/openapi.yaml` and regenerate
- `frontend/lib/views.ts` and `frontend/games/<name>/views.ts` mirror the Go view structs by hand: a changed view
  struct needs the same change there

## 5. What players see

Give a verdict on each of these every time, with a reason when nothing needs to change:

1. **Changelog** (`frontend/messages/changelog.*.json`): did players gain or lose anything they notice? If so, a new
   version at the top of both files, or new items in the unreleased top version, with the same items in both
   languages. Leave out CI, tests, refactoring and documents
2. **Privacy policy** (`frontend/messages/privacy.*.json`): did what is kept, where, for how long, or who handles it
   change (cookies, logs, storage, hosting, third parties)? If so, both files and their `updated` date
3. **Rulebooks** (`docs/games/`): does a game behave differently from its rulebook? The rulebook changes first; a
   game change that contradicts a Decided rule goes back to the maintainer instead
4. **Feature map** (`.claude/skills/verify/features/`): did an entry point, test id, visible result or sub-feature
   change? Fix the map and the tags with it, and suggest running the verify skill; doc-sync does not run the
   browser tests itself

`backend/internal/archtest` already fails when the two changelogs or the two privacy policies differ in versions,
dates, sections or item counts, and `scripts/check-features.sh` when the map and the test tags disagree; do not
re-check those by hand, but do check that the wording says the same in both languages.

## 6. Report

```
## doc-sync: <uncommitted changes, or the range>

### To change
1. <file>: <what is wrong or missing> -> <proposed edit> (belongs with <commit or "uncommitted">)

### What players see
- Changelog: add <version and items> / no change, because ...
- Privacy policy: change ... / no change, because ...
- Rulebooks: change ... / no change, because ...
- Feature map: change ... / no change, because ...

### Checked, no change
- <document or item>: <one-line reason>
```

Report even when nothing needs to change, so the maintainer sees what was checked.

## 7. Apply

Only after the maintainer approves; they may approve part of it. Each edit goes with the change that caused it,
not into a separate documentation commit:

| The causing change is | Do |
|---|---|
| Not committed yet (the usual case) | Make the edit; it goes into the same commit when the maintainer asks for one |
| Committed, not pushed (a range was given) | `git commit --fixup=<sha>` for each causing commit, then the command below |
| Already pushed | Never rewrite pushed history (the repository is public and CI has run on it): one `docs:` commit |

The rebase that folds the fixups in runs without an editor:
`git -c sequence.editor=: rebase -i --autosquash origin/main`.

An edit that belongs to no code change (a document that was already wrong) also gets its own `docs:` commit.
Commit only when the maintainer has asked for commits (CLAUDE.md, Conventions); otherwise leave the edits
uncommitted and say which commit each belongs with. After a rebase, run `scripts/check.sh` again.
