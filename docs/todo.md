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
  Deployment includes embedding the frontend's static export in the Go binary (today it is served only through
  `next dev`) and adding the hosting provider and region to the privacy policy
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
- [ ] Display text (titles, buttons, badges) uses one Latin display font, so its strings are English for now; they
  still live in the translation files (decision 11). Later: a rounded Chinese display font, subset to the characters
  in use, and Chinese strings

## To verify

- [ ] The timer bar seam check (frontend/e2e/room.spec.ts) has not been seen to fail: the seam appeared only on
  iPhone (WebKit), and Chromium draws both earlier layered bars without it. Confirm in CI that the iphone project
  fails with a layered fill
- [ ] Browser tests on WebKit: the Playwright WebKit build for macOS 14 does not run with Playwright 1.65, so the
  iphone project runs only in CI (Linux) until then; real iPhones are part of the step 1 check anyway
- [ ] Availability of the `playmi` app name and conflicts with existing brands

## Flag memory

- [ ] Match settings: the owner sets the memorise and pick times (docs/games/flag-memory.md), so starting a match
  needs settings beside the roster, time and seed, plus a lobby control. Settle the shape while building flag
  memory; quiz has no settings yet
- [ ] Flag images: flag-icons 7.6.0 has 271 SVGs in 4x3, 2.6 MB in all; one flag is 7.1 KB on average and 2.4 KB
  gzipped, but those with coats of arms are far larger (Serbia 181 KB, 51 KB gzipped). Serve them compressed with
  long-lived caching, consider svgo, and measure the per-round total again after any change
- [ ] Similar flag groups: render every flag small, list pairs that differ by few pixels, review the list by hand
  and keep it as content; a test checks that every code in it exists
- [ ] Later: distractors that look more alike in later rounds, for example by dominant colors read from the SVGs

## Later

Redis, multiple machines, a big screen page, hidden role games. Quiz waits for every phone to load question
images (decision 3) once questions have images
