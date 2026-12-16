# playmi

A mobile party game platform for friends: scan a QR code, join a room, and play quiz, memory and other mini games together.

Status: initial skeleton.

Rulebook statuses: **Decided** is settled; **Default** is the value to build with and will be tuned after playtesting;
**Open** is undecided, so do not implement it as if it were settled.

---

## 1. Product rules

| Topic | Rule |
|---|---|
| Setting | Friends in the same place, one phone each; no big screen required |
| Players | Up to 50 per room; each game defines its own minimum |
| Concurrent games | One at a time in the MVP (a config value, not hard-coded) |
| Identity | No login; players enter a nickname (1 to 12 characters, unique within the room ignoring case) and can return as the same player after a disconnect |
| Games | Every game is an independent module; quiz first, then flag memory, Deja Poke and Quack & Cluck |
| Originality | Common mechanics are fine; never reuse an existing game's name, artwork or music |

### Terms

- **Owner**: the person who opens the room; picks the game, starts it, returns everyone to the lobby after a
  match, removes players and closes the room. Every room has one
- **Moderator**: an in-game role that sets questions or runs the game and does not compete. Only some games have one
- **Player**: a competitor. The owner can be a player when not acting as moderator

### Decisions

Other documents refer to these numbers. Append new ones; never renumber.

1. **Server authority**: timing, scoring and elimination happen only on the backend; phones display state and send actions
2. **Everyone receives only what they may see**: answers are not sent before the reveal
3. **Countdowns start only after everyone has loaded the assets**, with a maximum wait
4. **Eliminated players stay in the room as spectators**
5. **The MVP accepts that a deploy or crash ends the running game**
6. **Each game decides whether it needs a moderator**: if it does, the owner moderates and does not compete; if not, the
   system runs the game and the owner may play. Rule of thumb: whoever knows the answers in advance cannot compete
7. **No connection limits per IP**: 50 phones at a party may share one Wi-Fi and appear as a single IP
8. Game rules live in `docs/games/`; a rulebook is the single source of truth for its game
9. **The owner disconnecting does not stop the game**. In a game with a moderator, the room waits 60 seconds, then the
   player who joined earliest becomes the owner and moderator
10. **Joining after a game has started is allowed as a spectator**; the newcomer competes from the next game
11. **Code is in English; user-facing text is not hard-coded**. UI strings live in translation files and questions in
   content files, and only those two may contain other languages. The interface is entirely in one language at a
   time, never mixed: Traditional Chinese by default, or English when the phone chooses it in the footer. Every
   string exists in both; content may lag behind (quiz questions are Chinese only for now)
12. **The owner role is handed over in every game**, with or without a moderator. Once the owner has been offline for
   60 seconds (Default), the online member who joined earliest, spectators included, becomes the owner and keeps the
   role when the previous owner returns. The countdown starts when the owner goes offline, even during a match. With
   nobody online there is no handover; the first member to come back takes the role if the countdown has run out.
   Decision 9 still covers handing over the moderator role
13. **Leaving is final**: a member who leaves or is removed by the owner is taken out of the room at once. The
   nickname is free again and the token stops working; in a match they count as offline and their points stay on
   the leaderboard. An owner who leaves hands the role over at once instead of after decision 12's countdown

---

## 2. Architecture

```
Mobile browser
   | HTTPS (create / join room), WebSocket (in game)
Fly.io: single Go binary with the Next.js static export embedded
   | not connected in the MVP
PostgreSQL (question sets, results, event log)
```

- Creating and joining a room use HTTP; everything in game uses WebSocket
- **One goroutine per room**: only that goroutine changes room state; others send it events through a channel
- **Games are pure logic**: no network, database or system clock. Time and randomness are passed in, so games can be
  replayed and tested. `backend/internal/archtest` checks the layering
- **Push full views, not deltas**: after a reconnect, the latest view restores the screen
- **Coalesce updates**: 50 players each triggering a broadcast is 2,500 messages, so updates such as the answered count
  are sent at most once per short interval; leaderboards contain the top few plus the viewer
- Rooms live in memory, so production runs exactly one always-on machine
- MVP content is embedded in the binary

### Game modules

A game declares its ID and its minimum and maximum player counts (online members at the start, spectators
included; the room refuses to start outside them), checks the settings the owner chose (`Configure`, which fills in
defaults), and starts a match from the roster, the current time, a random seed, those settings and this room's last
finished match of the same game (so a deck of prompts can carry over; the room keeps it without reading it). The room
offers every registered game in its lobby: the owner selects one and its settings there with a `setup` message,
everyone sees the choice, and the room keeps the settings without reading them. A match state never changes once
created and provides:

- `Apply(event, now)`: returns the next state
- `View(viewer)`: what one viewer (player or spectator) sees
- `Deadline()`: when the room should wake the game next, if ever. The room sends the remaining time with each view,
  so `View` does not take `now`
- `Finished()`: whether the match is over, so the room knows a new one may start

Events are `Action` (a message from a player), `TimeUp` (a deadline may have passed; the game compares `now` with its
own deadline) and `Presence` (a player went online or offline). Presence lets a game decide who "everyone" is, for
example when ending a question early or waiting for assets.

Preparing assets (decision 3) is a phase inside the game, not in the room: the view lists what to preload, a `loaded`
action reports it, and the maximum wait is a deadline.

Moderators are not in the interface yet: no MVP game needs one, and whether quiz needs one depends on who supplies the
questions, so it will be part of the match setup when custom questions arrive.

The interface is settled while building quiz and checked again with flag memory. Avoid abstractions nothing uses yet.

### Stack

| Part | Choice | Status |
|---|---|---|
| Backend | Go, chi, OpenAPI with oapi-codegen, WebSocket (coder/websocket) | In place |
| Frontend | Next.js static export, React, Tailwind CSS, Playwright; shadcn/ui when a component needs it | In place; embedded in the binary by `scripts/build.sh` |
| Database | PostgreSQL, pgx, sqlc, goose | Planned, after the MVP |
| Hosting | Fly.io, GitHub Actions | One Fly.io machine (`fly.toml`, `Dockerfile`); CI deploys every push to main |

---

## 3. Layout

```
backend/
  cmd/server/             server entry point
  cmd/bot/                simulated players for load tests
  api/                    openapi.yaml (HTTP routes and types); WebSocket message schema (planned)
  internal/httpapi/       routes, create and join, the player cookie
  internal/realtime/      WebSocket upgrade, read and write loops, heartbeat, close codes
  internal/room/          room goroutine, players, owner, timers, coalescing; no networking
  internal/game/          game interface, shared scoring and elimination
    quiz/  flagmemory/  dejapoke/  quackcluck/
  internal/content/       embedded questions and flag data
  internal/web/           the frontend's static export embedded in the binary, compressed once at startup
  internal/archtest/      layering and repository rule checks
frontend/                 Next.js app: app/ pages, games/<name>/, lib/, messages/ (all UI text), e2e/
.claude/skills/verify/    how to verify a change in the browsers; features/ maps what players see to tests
.claude/skills/doc-sync/  before a commit: which documents, comments and player-facing texts the change affects
.claude/skills/maintain-verify/  on request: checks the feature map against the app and the browser tests
.claude/skills/mascot-assets/  turning the maintainer's Gemini mascot pictures into served files
docs/
  games/                  rulebooks
  todo.md                 open questions and roadmap
```

Dependencies point one way: `httpapi -> realtime -> room -> game`, and `httpapi` also uses `room` to create and join
rooms. `httpapi` alone handles the cookie and passes the token on. `room` hands each connection a session (a view
outbox, a replaced signal, send and close) and never sees the WebSocket, so a ping timeout reaches it as an ordinary
close. Views leave `room` as structs; the write loop in `realtime` encodes them.
Adding a game touches only its rulebook, `backend/internal/game/<name>`, `frontend/games/<name>`, one registration
line in `cmd/server`, one in `frontend/games/registry.tsx`, and its feature file and spec
(`.claude/skills/verify/features/<name>.md`, `frontend/e2e/<name>.spec.ts`).

---

## 4. Development

```bash
cd frontend && npm ci && npm run dev                                  # next dev on :3000
cd backend && FRONTEND_DEV_URL=http://localhost:3000 INSECURE_COOKIES=1 go run ./cmd/server
```

Open http://localhost:8080, or http://<this machine's LAN address>:8080 on a phone on the same Wi-Fi. The Go
server answers the API and the WebSocket and proxies every other path to `next dev`, so pages, cookies and the
WebSocket origin check behave as in production. `INSECURE_COOKIES=1` is needed because the local network is plain
HTTP. Without `FRONTEND_DEV_URL` the server serves the pages embedded by `scripts/build.sh` (which writes
`backend/bin/server`), or only the API when built without them.

```bash
cd backend && go test -race ./...
cd backend && go generate ./internal/httpapi     # after editing api/openapi.yaml
cd frontend && npm run api-types                 # after editing api/openapi.yaml
scripts/e2e.sh --project=android                 # browser tests; first run: npx playwright install chromium webkit
```

`backend/api/openapi.yaml` is the single definition of the HTTP API; `internal/httpapi/openapi.gen.go` and
`frontend/lib/api.gen.ts` are generated from it and never edited by hand. WebSocket views have no schema yet:
`frontend/lib/views.ts` and `frontend/games/<name>/views.ts` mirror the Go structs by hand.

Each browser test is tagged with the sub-feature IDs it drives (`{ tag: "@Q3" }`); `scripts/e2e.sh --grep @Q3`
runs one. The IDs are defined in `.claude/skills/verify/features/`.

`scripts/check.sh` runs everything CI runs except the browser tests: the pre-commit hook enabled (skipped in CI),
pinned actions, CI's Playwright image matching `@playwright/test`, the feature map matching the browser tests' tags,
`go mod tidy`, generated code up to date, golangci-lint (gofumpt and vet included), tests with the race detector in
random order, govulncheck, the frontend's oxlint, typecheck, static build and npm audit, and gitleaks. Run it and
the doc-sync skill before asking for a commit; doc-sync's edits go into the commit that caused them. CI also runs
`scripts/e2e.sh`. Each Go tool is pinned in its own modfile under `backend/tools/`; run one directly with
`go tool -modfile=tools/<name>.mod <name>`. Frontend packages are pinned to exact versions.

Production is one always-on Fly.io machine; `fly.toml` says why. The `Dockerfile` builds the static export and
embeds it like `scripts/build.sh`. CI deploys every push to main once the checks and browser tests pass; a push
that changes only Markdown files runs `scripts/check.sh` but skips the browser tests and the deploy. A deploy
replaces the machine and ends every game in progress (decision 5). Deploying by hand does the same:

```bash
fly deploy --remote-only                         # from the repository root; builds on Fly, not locally
```

`cmd/bot` load-tests a server with simulated phones that play a whole match at a human pace and report how
long each action takes to show up in a view. Run it against production only when nobody is playing, and read
CPU and memory for the same minutes in Fly's Grafana:

```bash
cd backend && go run ./cmd/bot -url https://playmi-wilson.fly.dev -game flagmemory -players 50
```

After cloning, enable the pre-commit hook that blocks secrets: `git config core.hooksPath .githooks`;
`scripts/check.sh` fails until it is enabled.

---

## 5. Conventions

- **This repository is public**: everything committed (code, comments, documents, commit messages) is in English.
  Never commit secrets, personal data, real player data or internal infrastructure details
- No emoji or decorative symbols in files; write statuses as text
- A change players can see adds a line to both `frontend/messages/changelog.*.json` (newest version first, only
  what players notice). A change to what data is kept, where, or for how long updates both
  `frontend/messages/privacy.*.json` in the same commit
- Discuss details before implementing, and work in small steps
- Prefer a test or an automated check over a rule that exists only in a document
- When Claude is corrected or hits a new trap, first ask whether it can become a check; only what cannot goes into
  this file. Where a check goes:

  | Kind | Place |
  |---|---|
  | General Go rules | `backend/.golangci.yml` |
  | playmi's own rules (layering, game purity) and new repository-wide file and text rules | `backend/internal/archtest` |
  | Frontend code | `frontend/.oxlintrc.json` |
  | What players see | the browser tests (`frontend/e2e/`) |

  The existing rules in `scripts/check.sh` and `scripts/check-features.sh` stay where they are. A check's message
  says why and what to do instead, so the rule is not repeated here; the same goes for comments that say "must"
  or "never". Text in a document is removed only once its check exists
- Comments explain why, never justify a workaround: code that needs one should change instead. No TODO comments;
  record open work in `docs/todo.md`
- Commit and push only when the maintainer asks. When asked to push (a push to main deploys):
  1. `git fetch`, and `git pull --rebase` when behind (work moves between laptops, so this is common)
  2. After a rebase, run `scripts/check.sh` again
  3. List `git log origin/main..HEAD`; name any commit made without doc-sync and run doc-sync on its range
  4. State the deploy's risk and wait for the maintainer: a documents-only push does not deploy; otherwise the
     running games end, which is no concern while the maintainer is iterating
  5. After the push, follow CI with `gh run watch` until the deploy ends and report; on a failure read
     `gh run view --log-failed` first
- The active `gh` account may be another one: prefix commands with
  `GH_TOKEN=$(gh auth token --user diverwil1995)` instead of switching it

---

## 6. Documents

| File | Content | Read when |
|---|---|---|
| `docs/games/quiz.md` | Quiz rulebook | Working on quiz |
| `docs/games/flag-memory.md` | Flag memory rulebook | Working on flag memory |
| `docs/games/deja-poke.md` | Deja Poke rulebook | Working on Deja Poke |
| `docs/games/quack-cluck.md` | Quack & Cluck rulebook (word matching) | Working on Quack & Cluck |
| `docs/design.md` | Visual design: style, tokens, type, mascot | Working on the frontend's look |
| `docs/mascot-prompts.md` | Gemini prompts for new animal mascots and avatars | Drawing a new animal |
| `docs/todo.md` | Open questions, roadmap | Planning the next step |
| `.claude/skills/verify/features/README.md` | Feature map: what players see, how to reach and test it | Verifying a change players can see; finding a feature by what is on screen |
