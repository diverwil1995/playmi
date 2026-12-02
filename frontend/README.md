# frontend

The Next.js app, built as a static export. In development the Go server proxies every page request to `next dev`,
so phones use one address for pages, the API and the WebSocket; see Development in [CLAUDE.md](../CLAUDE.md).

- `app/` pages: `/` creates a room or takes a room code, `/play?code=1234` is the room (the QR code links
  here; a phone that is not a member yet is asked for a nickname and avatar), `/changelog`, `/privacy`
- `games/<name>/` one folder per game
- `lib/` the API client (types generated from `backend/api/openapi.yaml`), the room connection, i18n
- `messages/` every user-facing string (decision 11), including the changelog and the privacy policy
- `e2e/` Playwright tests against the real Go server, one spec per feature, tagged with the sub-feature IDs in
  `.claude/skills/verify/features/`
