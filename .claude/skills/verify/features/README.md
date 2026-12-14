# playmi feature map

The maintained reference for what players can see and how to drive it. Read this index first, then use the
feature file as the steps. When the maintainer describes a problem by what is on screen, find the feature and
its test ids here. Why a rule exists is in the root `CLAUDE.md` decisions (cited as "decision N"); game rules are
in the rulebooks under `docs/games/` (decision 8), which this map cites and never restates.

## Common ground

- The environment is the one `scripts/e2e.sh` starts: `http://localhost:18080`, rooms in memory, nothing shared
  between runs (see `../SKILL.md`)
- Every phone is a new browser context with no cookie and no saved profile, so it starts at the join form
- Room codes are random; read them from the URL or `room-code`, never assume one

## Conventions

- Elements by test id (`getByTestId("start")`); text through `t("key")` from `frontend/messages/*.json`
- The owner is the phone that created the room; owner-only controls are absent, not disabled, on other phones
- Buttons that end something (leave, remove, close) take two taps: the first only arms them

## Evidence and gaps

- Each test is tagged with the sub-feature IDs it drives
- Screenshot before and after the action under test, not only the final screen
- An action that changes the room is checked from another phone too, or by reloading
- A path that cannot be reached: report what was tried and what was missing; another entry point passing does
  not count for this one
- A sub-feature without a browser test ends its line with `Not driven: <reason>.` and says where it is covered
  instead, if anywhere. `scripts/check-features.sh` fails when such a line has a test tagged with it, so remove
  the marker when adding the test

## Feature file format

An H1 title and a paragraph of what players see, then four H2 sections in order:

1. `Sub-features`: one line per ID, `- <ID> <description>`
2. `How to get to it (player's view)`: every entry point
3. `Driving it`: `Preconditions:` first, then "action -> test id -> visible result"
4. `Gotchas`: traps that make a check meaningless or slow

Write the player's path, stable test ids, the state needed and the visible result; no component names.

## Features

| Feature file | Sub-features | Spec |
|---|---|---|
| [room.md](room.md) | R1 to R15: create, join by QR or code, profile, lobby, reconnect, leave, remove, close, match end, spectators, owner handover | `room.spec.ts` (R1, R2, R6 in `quiz.spec.ts`) |
| [site.md](site.md) | S1 to S3: language, changelog, privacy | `site.spec.ts` |
| [quiz.md](quiz.md) | Q1 to Q5: answer, reload, reveal, next question, final ranking | `quiz.spec.ts` |
| [flag-memory.md](flag-memory.md) | F1 to F8: settings, preload and memorise, pick, submit, reveal, rounds and end, rules, done reading | `flag-memory.spec.ts` |
| [deja-poke.md](deja-poke.md) | D1 to D11: settings, pairing, memorise, pick, submit, reveal, hands and end, rules, reveal reason, done reading, card faces | `deja-poke.spec.ts` |
| [quack-cluck.md](quack-cluck.md) | C1 to C9: settings, answer, draft, submitted, reveal, done reading, end, rules, too many players | `quack-cluck.spec.ts` |

A new game adds a feature file here and a `<game>.spec.ts`, with a letter of its own for its IDs.
