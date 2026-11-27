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
- [ ] 2. CI, deployment, monitoring, load test with 50 bots. Done when a group of friends has played it
- [ ] 3. Flag memory, as a check of the game interface. Done when it needs no change in `room`
- [ ] 4. Login, custom questions, moderator mode, results (PostgreSQL)
- [ ] 5. Event log, replay, crash recovery

## To verify

- [ ] WebSocket proxying through the Next.js dev server (first task of phase 1)
- [ ] Availability of the `playmi` app name and conflicts with existing brands

## Later

Redis, multiple machines, a big screen page, hidden role games. Quiz waits for every phone to load question
images (decision 3) once questions have images
