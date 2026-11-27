# playmi

A mobile party game platform for friends. Scan a QR code, join a room from your phone and play together; no app and no login needed.

Status: early planning. The backend is a skeleton and no game is playable yet.

## Planned games

- **[Quiz](docs/games/quiz.md)**: everyone answers at once, faster answers score more
- **[Flag memory](docs/games/flag-memory.md)**: memorise 5 flags, find them among 25, and avoid elimination

## Design

- Up to 50 players per room, one phone each, no big screen required
- Server-authoritative: timing, scoring and hidden information stay on the server
- One goroutine per room, with games written as pure functions
- A single Go binary serves the API, WebSocket and frontend

See [CLAUDE.md](CLAUDE.md) for product rules and architecture, and [docs/todo.md](docs/todo.md) for the roadmap.

## Development

Requires Go 1.27+.

```bash
cd backend
go run ./cmd/server     # http://localhost:8080/livez
go test -race ./...
```

Run `scripts/check.sh` for every check that CI runs, and `git config core.hooksPath .githooks` once to block secrets
before they are committed.
