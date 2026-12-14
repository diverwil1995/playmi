# Open questions and roadmap

## Open questions

- [ ] Question banks: when starting a quiz, the owner picks one of several banks, such as the built-in general
  knowledge one or a bank made for one event (a company year-end party with jokes about the hosts). Event banks
  never go into logs or this public repository. Direction discussed on 2026-12-04, not yet decided:
  - Only the maintainer publishes and edits banks, so a published bank works like a built-in one that can be
    edited online, not like player uploads. Questions may show an image, a video or an audio clip
  - Admin access: an `/admin` area behind one password kept as a Fly secret, with its own HttpOnly cookie and a
    rate limit on failed logins. Not an IP allowlist: the maintainer's address changes between home, the venue
    and mobile data, and decision 7 keeps players free of IP limits
  - Storage without PostgreSQL: media in object storage (Tigris, S3 compatible, on Fly) under
    `media/<sha256>.<ext>`, publicly readable with unguessable keys and `Cache-Control: immutable` so the CDN and
    phones cache them; banks as `banks/<id>.json` in the same bucket (one writer, so no conflicts). Uploads go from
    the browser straight to storage with a presigned PUT; media bytes never pass through the Go server. Plain public
    URLs rather than presigned GETs, because a URL that changes defeats caching. The room reads a snapshot of the
    bank when a match starts. The built-in bank stays embedded as the default and fallback. PostgreSQL comes with
    results and login, and the media keys stay the same
  - Media: converted on the maintainer's computer by a `scripts/media.sh` around ffmpeg (H.264 and AAC MP4 at
    720p, AAC m4a, WebP); the admin page rejects files outside the limits and the server never transcodes.
    Limits to tune after playtesting: image 300 KB, audio 30 s, video 15 s and 3 MB
  - Party Wi-Fi is the bottleneck (50 phones x 3 MB = 150 MB, about 25 s at 50 Mbit/s), so phones download the
    whole match's question media in the background from the start; each question's prepare phase still waits for
    `loaded` (decision 3)
  - Playback in sync: the server sends a start time. iOS needs a tap before sound plays: unlock one video and one
    audio element on the join tap and reuse them; verify on real iPhones. The silent switch mutes web audio, so
    audio and video questions ask players to turn it off
  - Decision 2: question media is preloaded, so players may see it early, but never the answer; an optional reveal
    media is sent only at the reveal
  - Moderator: only the maintainer knows a published bank's answers, so the system runs it like the built-in bank
    and the owner may play; the maintainer simply does not compete. This keeps moderators out of the game
    interface for now; the quiz rulebook's "owner supplies the questions" rule is left for player-made questions
  - Admin pages, usable on a phone at the venue: banks (create, rename, delete, listed in the lobby or hidden),
    questions (text, optional question media, four options, the answer, optional reveal media, order, delete),
    files (storage used, and removing files no question references; a file may be shared by several questions
    since keys are content hashes, so deleting a question does not delete its files)
  - Steps: (1) bucket, admin password, bank JSON, text-only editor, choosing a bank in the lobby `setup`; done when
    a bank made on a phone is played by friends. (2) Images, preloading, reveal media; done when 50 bots preload
    in acceptable time. (3) Audio and video, `scripts/media.sh`, synced playback, iOS unlock, silent switch hint;
    done when 5 real phones including an iPhone play in sync. (4) Storage use and cleanup of unused files.
    Each step writes its rules into the rulebook and appends decisions to CLAUDE.md before implementing
  - To decide, with the suggestions from 2026-12-09 (none decided yet). (a) to (c), (e) and (f) are enough to
    start step 1; (d) and (h) can wait for steps 2 and 3:
    - (a) Password and cookie instead of an IP allowlist. Suggested: yes; the admin cookie is `SameSite=Strict`,
      scoped to `/admin` and separate from the player cookie; the failed-login limit counts across all
      addresses, not per IP, which decision 7 rules out and which a changing address would bypass anyway
    - (b) Published banks run by the system with the owner playing. Suggested: yes
    - (c) How an owner reaches a hidden bank. Options: a bank code typed in the lobby (no login, anyone given the
      code can open it, for example the event's host); only rooms opened by the logged-in maintainer (strictest,
      but the maintainer must be there as owner); a link or QR code that opens a room with the bank chosen (a code
      in another form). Suggested: a random code of about 8 characters per hidden bank, which the admin page can
      replace to retire a leaked one; once the owner enters it in `setup`, the room sees the bank's title; wrong
      codes are rate limited. A link can carry the code later
    - (d) Answer time with media: 15 s after the media ends, or timing from the start of playback for media length
      plus 15 s so players may answer while it plays. Suggested: the latter, with scoring by the fraction of time
      left as today; waiting for the media to end is fairer but leaves everyone idle
    - (e) How a bank reaches the game without leaking answers. Games are pure, so neither `Configure` nor `Start`
      may read storage, and everyone sees the `setup` settings, so questions in the settings would break
      decision 2. Suggested: the settings hold only a bank ID (or nothing for the built-in bank); the server loads
      every bank into an immutable in-memory snapshot at startup and on each publish, swapped with an atomic
      pointer; quiz is registered with a read-only lookup by ID, `Configure` checks the ID and `Start` takes the
      questions. Tests pass a fake lookup, and the storage reading lives outside `internal/game` (for example a
      new `internal/bank` used by `cmd/server`), so the layering stays as it is
    - (f) Order within a bank. The built-in bank draws 10 at random and shuffles the options; an event bank may
      have a planned order (a closing joke) or an option such as "all of the above". Suggested: each bank sets
      its draw (N at random, or all in order) and whether options are shuffled
    - (g) Editing during an event: the match takes its snapshot at the start, so an edit takes effect from the
      next match. To be written into the rulebook
    - (h) Media privacy: media URLs are public and protected only by unguessable keys, so a forwarded URL shows an
      event photo of real people. Acceptable, or should the admin page warn? Either way the privacy texts
      (`frontend/messages/privacy.*.json`) need a line on where bank media is kept, since this changes what is
      stored and where
    - (i) English questions: once banks exist, language can be a property of a bank and the lobby lists banks by
      it, which would settle "English quiz questions" under Interface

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
- [ ] Flaky browser test: iphone `frontend/e2e/flag-memory.spec.ts:48` (after `bob.reload()`, `tile-3` is not
  found within 5 s) failed once in CI run 48455756551 on 2026-12-10 and passed on the rerun. Reproduce it first
  with `--repeat-each` on that test; find the cause and fix the app or the test's waiting, never loosen the test
  to make it pass
- [ ] Availability of the `playmi` app name and the Deja Poke and Quack & Cluck game names, and conflicts with
  existing brands

## Flag memory

- [ ] Settings taps: the owner's panel builds each change on its own latest taps, but a view from the server
  that arrives between two quick taps resets the panel to the older settings for a moment, and a third tap in
  that moment builds on them. Rare with one owner; fix if playtesting shows it
- [ ] Flag images: the 271 SVGs of flag-icons 7.6.0 are in `frontend/public/flags`, 2.6 MB in all; one flag is
  7.1 KB on average and 2.4 KB gzipped, but those with coats of arms are far larger (Serbia 181 KB, 49 KB
  gzipped). The server sends them gzipped with an ETag; consider svgo, and measure the per-round total again
  after any change
- [ ] Later: distractors that look more alike in later rounds, for example by dominant colors read from the SVGs

## Quack & Cluck

- [ ] Word matching game, Quack & Cluck (game ID `quackcluck`); rules in `docs/games/quack-cluck.md`, prompts in
  `backend/internal/content/quackcluck.zh-TW.json` (195: 124 general, 39 playful, 32 marked spicy). Choices that
  are easy to undo by accident: a maximum of 8 players instead of tables for large rooms; a fixed number of rounds
  instead of first to 25 points; exact match after normalizing, with no Traditional and Simplified folding, no
  merging at the reveal and no vote; no automatic submission when time runs out.
  - Done, one commit each: the six `pair-*.png` poses (`docs/design.md`); `Game.MaxPlayers()`; `Start` receiving
    the room's last finished match of the same game; the backend in `backend/internal/game/quackcluck` (tests
    included) with the prompts embedded as `content.QuackCluck`. Not registered in `cmd/server` yet, so the lobby
    does not offer a game without a screen
  - Next, one commit (step 5), the frontend and the registration together:
    1. Ask the maintainer first: the Traditional Chinese name (`game.quackcluck` in `frontend/messages/zh-TW.json`;
       English is "Quack & Cluck")
    2. `cmd/server/main.go`: `quackcluck.LoadPrompts(content.QuackCluck)` and `quackcluck.Game{Pool: ...}` in
       `room.NewRegistry`; `frontend/games/registry.tsx`: Screen, Settings and Rules
    3. `frontend/games/quackcluck/views.ts` mirroring `backend/internal/game/quackcluck/view.go` by hand. Actions
       the backend accepts: `submit` with `{"answer": "..."}` in the answer phase, `read` in the reveal
    4. Settings with `games/ChoiceSettings.tsx`: answer 20/30/45 s, rounds 5/10/15, reveal 10/15/20 s, and the
       spicy prompts switch, off by default (field names in `Settings` in `quackcluck.go`)
    5. Screens as the rulebook says: the answer phase (the blank drawn like an input box, submit disabled until
       1 to 12 characters remain after trimming, the draft kept on the phone per room and round, who has
       submitted); the reveal (groups appear one by one within 3 s, lone answers first and pairs last, the
       viewer's group outlined, colors sun/mint/silver/muted, points and totals, "3 / 10", "Done reading"); the
       end screen (standings, best partners). `Mascot` in `frontend/app/ui.tsx` only draws `duck-<pose>.png`:
       extend it for the `pair-*.png` poses, which are all 360px wide (heights: talk 264, peek 245, cheer 305,
       crowd 227, dizzy 239, hug 291). The home page has no game cards, so the rulebook's "home page card" for
       `pair-talk.png` means the rules screen only, unless the maintainer wants more
    6. `Rules.tsx` per the rulebook's Rules screen row, like `games/flagmemory/Rules.tsx`
    7. Every string in both `frontend/messages/*.json`; a changelog line in both `changelog.*.json`; the room's
       "too many players" message from `MaxPlayers` becomes visible with this game
    8. `.claude/skills/verify/features/quack-cluck.md` with sub-feature IDs, and `frontend/e2e/quack-cluck.spec.ts`
       tagged with them; the game needs 3 phones, and `e2e/phones.ts` has only `twoPhonesInARoom`
    9. CLAUDE.md: add Quack & Cluck to the Games product rule; then `scripts/check.sh`, doc-sync and the verify
       skill
  - Traps met so far: archtest refuses non-ASCII in Go files outside `content/`, and `golangci-lint fmt`
    (gofumpt) turns `\u` escapes in strings back into the characters, so tests build such strings from code
    points (`u()` in `quackcluck_test.go`)
  - Still open in the rulebook: choosing a question bank (waits for question banks above; prompts would become
    one more kind of bank), English prompts

## Later

Redis, multiple machines, a big screen page, hidden role games. Quiz waits for every phone to load question
images (decision 3) once questions have images
