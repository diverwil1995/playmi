# Open questions and roadmap

## Open questions

- [ ] Question banks: when starting a quiz, the owner picks one of several banks, such as the built-in general
  knowledge one or a bank made for one event (a company year-end party with jokes about the hosts). Roadmap step 4
  has custom questions with PostgreSQL; decide whether event banks come earlier, for example as a file the owner
  uploads, kept in memory with the room. Also open: the file format and limits, how a bank is named and listed,
  and whether whoever wrote a bank must moderate it (decision 6: whoever knows the answers cannot compete). Event
  banks never go into logs or this public repository

Settled: no license for now (all rights reserved); the rest are recorded in CLAUDE.md decisions 9 to 11 and the rulebooks.

## Roadmap

- [x] 0a. Name, product rules, layout, initial skeleton
- [x] 0b. Settle the rulebooks
- [ ] 1. Rooms, WebSocket, reconnect, quiz (no database, no login).
  Done when 5 real phones finish a game and a locked phone recovers mid-game
- [ ] 2. CI, deployment, monitoring, load test with 50 bots. Done when a group of friends has played it.
  One Fly.io machine in Tokyo; CI deploys every push to main. Left: monitoring. `cmd/bot` on 2026-12-03, three
  rooms of 50 playing flag memory at once: p95 from action to view 226 ms, CPU at most 9% of one core (a
  shared-cpu-1x machine may use 6.25% for as long as it likes and bursts above that), 85 MB of memory, no
  disconnects. Loading a round's images took up to 4.5 s with 150 bots on one laptop's connection. Deploys
  that do not end running games need draining (new rooms go to a new machine, the old one stops when its rooms
  close) and a directory of which machine holds each room; recovering from a crash needs step 5
- [ ] 3. Flag memory, as a check of the game interface. Done when it needs no change in `room`.
  Built before step 2 (maintainer's choice, 2026-11-29): the game design is played first
- [ ] 4. Login, custom questions, moderator mode, results (PostgreSQL)
- [ ] 5. Event log, replay, crash recovery

- [ ] Load test (step 2): estimates to confirm. One view carries the whole member list, about 5 KB with 50
  members, and the room pushes to everyone at most every 100 ms, so a busy pick phase can reach about 2.5 MB/s
  (20 Mbit/s) of WebSocket traffic, more than the flag images. If measured, push a change that only the viewer
  sees (their own selection) to that viewer alone, or compress the messages

## Interface

- [ ] Sound effects: on by default with a mute button always visible, the choice kept on the phone; the first tap
  (join) unlocks audio on iOS. Background music is left out for now
- [ ] Chinese display font: Chinese titles and big buttons fall back to the phone's bold font. A rounded Chinese
  font (such as jf open huninn, OFL) subset at build time to the characters in `frontend/messages/` would match
  the Latin display font; measure its size first
- [ ] English quiz questions: in English the interface is English but quiz questions are still Chinese; add an
  English question pool and pick by the phone's language, or choose the pool in the lobby

## To verify

- [ ] The timer bar seam check (frontend/e2e/quiz.spec.ts) has not been seen to fail: the seam appeared only on
  iPhone (WebKit), and Chromium draws both earlier layered bars without it. Confirm in CI that the iphone project
  fails with a layered fill
- [ ] Browser tests on WebKit: the Playwright WebKit build for macOS 14 does not run with Playwright 1.65, so the
  iphone project runs only in CI (Linux) until then; real iPhones are part of the step 1 check anyway
- [ ] Availability of the `playmi` app name and the Deja Poke game name, and conflicts with existing brands

## Flag memory

- [ ] Settings taps: the owner's panel builds each change on its own latest taps, but a view from the server
  that arrives between two quick taps resets the panel to the older settings for a moment, and a third tap in
  that moment builds on them. Rare with one owner; fix if playtesting shows it
- [ ] Flag images: the 271 SVGs of flag-icons 7.6.0 are in `frontend/public/flags`, 2.6 MB in all; one flag is
  7.1 KB on average and 2.4 KB gzipped, but those with coats of arms are far larger (Serbia 181 KB, 49 KB
  gzipped). The server sends them gzipped with an ETag; consider svgo, and measure the per-round total again
  after any change
- [ ] Later: distractors that look more alike in later rounds, for example by dominant colors read from the SVGs

## Later

Redis, multiple machines, a big screen page, hidden role games. Quiz waits for every phone to load question
images (decision 3) once questions have images
