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
- [ ] Availability of the `playmi` app name and the Deja Poke game name, and conflicts with existing brands

## Development quality

- [ ] Shared principles with go-dutch, all settled on 2026-12-09 and not yet applied. The principles and what
  changes:
  1. Decided: a recurring correction becomes a check, placed by kind: general Go rules in
     `backend/.golangci.yml`, playmi's own rules in archtest, frontend code in oxlint, repository-wide file and
     text rules in archtest (new ones; today they are also in `scripts/check.sh` and `check-features.sh`, which
     stay), what players see in the browser tests. Each message says what to do instead. Text in CLAUDE.md goes
     only once its check exists. Both CLAUDE.md files keep the same kind-to-place table
  2. Decided: one entry point, `scripts/check.sh`, runs everything CI runs except the browser tests, and CI calls
     it. Already true here
  3. Secrets are stopped before the commit: the pre-commit hook runs gitleaks on staged changes and CI scans the
     whole history. Decided: `scripts/check.sh` fails when `core.hooksPath` is not `.githooks` and prints the
     command that sets it (skipped in CI); no automatic setup. The hook is not enabled in every clone today
  4. Same baseline checks in both repositories: golangci-lint, `go test -race`, govulncheck, `go mod tidy`;
     frontend lint, typecheck, build, audit; generated code matches its source; actions pinned to a SHA; the
     feature map matches the tests. playmi lacks a frontend linter. Decided: existing findings are fixed before a
     check is turned on, none are excluded. Here that means oxlint (the same linter as go-dutch): a trial run on
     2026-12-09 found no errors and 14 warnings. Turn off `no-img-element` with the reason (a static export cannot
     use next/image optimization) and review the other six (`set-state-in-effect`, `immutability`, `purity`)
  5. Decided: tool versions are pinned in the repository, the same locally and in CI. Already true here
  6. Decided: CI checks every push; a push that changes only documents (md) skips the browser tests and the
     deploy. Today a documents-only push here deploys and ends running games. A job lists the files changed in
     `github.event.before..HEAD`, so checkout needs `fetch-depth: 0` (with depth 1 such a check always sees
     changes)
  7. Browser tests gate the deploy (already true here). Decided: go-dutch's tests become a CI job too
  8. Decided: before a commit, `scripts/check.sh` and doc-sync; document edits go into the commit that caused
     them; pushed history is never rewritten. Already true here
  9. Decided: commit and push only when asked. When asked to push: (1) `git fetch`, and `git pull --rebase` when
     behind (work moves between laptops, so this is common); (2) after a rebase, run `scripts/check.sh` again;
     (3) list `git log origin/main..HEAD`, name any commit not made under item 8 and run doc-sync on it; (4) state
     the deploy's risk and wait for the maintainer: a documents-only push does not deploy. Ending running games
     is not a concern while the maintainer is iterating, since nobody plays then; (5) after the push, follow CI with `gh run watch` until the deploy ends and report; on a
     failure read `gh run view --log-failed` first. The active `gh` account may be another one, so prefix
     commands with `GH_TOKEN=$(gh auth token --user <personal account>)` instead of switching it; document this
     in CLAUDE.md
  10. Decided: commit straight on main; skills never mention branches, pull requests or force pushes
  11. Decided: same skill structure, project-specific content: verify, doc-sync and maintain-verify in both.
     playmi ports go-dutch's maintain-verify in English, without branches or pull requests (item 10), run only
     when the maintainer types /maintain-verify

## Flag memory

- [ ] Settings taps: the owner's panel builds each change on its own latest taps, but a view from the server
  that arrives between two quick taps resets the panel to the older settings for a moment, and a third tap in
  that moment builds on them. Rare with one owner; fix if playtesting shows it
- [ ] Flag images: the 271 SVGs of flag-icons 7.6.0 are in `frontend/public/flags`, 2.6 MB in all; one flag is
  7.1 KB on average and 2.4 KB gzipped, but those with coats of arms are far larger (Serbia 181 KB, 49 KB
  gzipped). The server sends them gzipped with an ETag; consider svgo, and measure the per-round total again
  after any change
- [ ] Later: distractors that look more alike in later rounds, for example by dominant colors read from the SVGs

## Game ideas

- [ ] Word matching game, proposed on 2026-12-09, name not chosen. Nothing decided; no rulebook yet:
  - Each round shows a prompt with a blank, such as "___ train" or "hot ___"; every player secretly types one
    word to fill it, without talking, and all answers are revealed at once
  - Points by how many players gave the same answer: exactly 2 score 3 each (the best match), 3 or more score 1
    each (too obvious), a lone answer scores 0. First to 25 points wins
  - Originality: the mechanic is common, but the name, the prompts and the artwork must be our own; prompts are
    written by us, not copied from an existing card set
  - To decide: (a) when two answers count as the same: free text needs normalizing (case, spaces, full-width
    and half-width forms, Traditional and Simplified characters) and still misses synonyms; options are exact
    match after normalizing, players or the owner merging near matches at the reveal, or a vote; (b) room size:
    the mechanic suits 3 to 8 players, while a room holds up to 50, where "exactly 2" gets rare and "3 or more"
    common; for example scale the thresholds with the player count, or split a large room into tables;
    (c) end of the match: first to 25 points, or a fixed number of rounds so the length is known; (d) minimum
    players and the answer time; (e) prompts as content files in both languages, which ties in with question
    banks

## Later

Redis, multiple machines, a big screen page, hidden role games. Quiz waits for every phone to load question
images (decision 3) once questions have images
