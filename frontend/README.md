# frontend

The Next.js app, built as a static export. In development the Go server proxies every page request to `next dev`,
so phones use one address for pages, the API and the WebSocket; see Development in [CLAUDE.md](../CLAUDE.md).

- `app/` pages: `/` creates or joins a room, `/play?code=1234` is the room
- `games/<name>/` one folder per game
- `lib/` the API client (types generated from `backend/api/openapi.yaml`), the room connection, i18n
- `messages/` every user-facing string (decision 11)
- `e2e/` Playwright tests against the real Go server
