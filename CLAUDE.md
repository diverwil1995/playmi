# playmi

A mobile party game platform for friends: scan a QR code, join a room, and play quiz, memory and other mini games together.

Status: initial skeleton. Items marked "Open" in any document are not decided; do not implement them as if they were.

---

## 1. Product rules

| Topic | Rule |
|---|---|
| Setting | Friends in the same place, one phone each; no big screen required |
| Players | Up to 50 per room; each game defines its own minimum |
| Concurrent games | One at a time in the MVP (a config value, not hard-coded) |
| Identity | No login; players enter a nickname and can return as the same player after a disconnect |
| Games | Every game is an independent module; quiz first, then flag memory |
| Originality | Common mechanics are fine; never reuse an existing game's name, artwork or music |

### Terms

- **Owner**: the person who opens the room; picks the game, starts it, removes players. Every room has one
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

A game declares its minimum player count, whether it needs a moderator and which assets it needs, and provides two pure functions:

- `Apply(state, event, now)`: computes the next state
- `View(state, viewer)`: computes what one viewer (player, moderator or spectator) sees

The interface is settled while building quiz and checked again with flag memory. Avoid abstractions nothing uses yet.

### Stack

| Part | Choice | Status |
|---|---|---|
| Backend | Go, chi, OpenAPI with oapi-codegen, WebSocket | Go in place, the rest planned |
| Frontend | Next.js static export, React, Tailwind CSS, shadcn/ui | Planned |
| Database | PostgreSQL, pgx, sqlc, goose | Planned, after the MVP |
| Hosting | Fly.io, GitHub Actions | Planned |

---

## 3. Layout

```
backend/
  cmd/server/             server entry point
  cmd/bot/                simulated players for load tests (planned)
  api/                    openapi.yaml and WebSocket message schema (planned)
  internal/httpapi/       HTTP handlers
  internal/realtime/      connections, heartbeat, reconnect
  internal/room/          room goroutine, players, timers
  internal/game/          game interface, shared scoring and elimination
    quiz/  flagmemory/
  internal/content/       embedded questions and flag data
  internal/archtest/      layering checks
frontend/                 Next.js app, one folder per game under games/ (planned)
docs/
  games/                  rulebooks
  todo.md                 open questions and roadmap
```

Dependencies point one way: `httpapi, realtime -> room -> game`.
Adding a game touches only its rulebook, `backend/internal/game/<name>`, `frontend/games/<name>` and one registration line.

---

## 4. Development

```bash
cd backend
go run ./cmd/server     # :8080, GET /livez
go test -race ./...
go vet ./...
```

---

## 5. Conventions

- **This repository is public**: everything committed (code, comments, documents, commit messages) is in English.
  Never commit secrets, personal data, real player data or internal infrastructure details
- No emoji or decorative symbols in files; write statuses as text
- Discuss details before implementing, and work in small steps
- Prefer a test or an automated check over a rule that exists only in a document
- Commit and push only when the maintainer asks

---

## 6. Documents

| File | Content | Read when |
|---|---|---|
| `docs/games/quiz.md` | Quiz rulebook | Working on quiz |
| `docs/games/flag-memory.md` | Flag memory rulebook | Working on flag memory |
| `docs/todo.md` | Open questions, roadmap | Planning the next step |
