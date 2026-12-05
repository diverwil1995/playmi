# Flag memory

Everyone memorises the same 6 to 10 flags, then finds the 5 of them hidden in a grid of 25; the lower half is
eliminated each round until one is left. Rules, timings and fairness are in `docs/games/flag-memory.md`.

## Sub-features

- F1 Settings: the owner chooses the number of flags, how long each is shown and how many times, the pick time and the reveal time; others see only the chosen values
- F2 Preload, then memorise: the countdown starts once every phone has loaded the round's images (decision 3), and the prepare screen stays at least 3 seconds, counting down once everyone has loaded
- F3 Pick: 5 of 25 tiles; each selection is sent at once and survives a reload
- F4 Submit, and the count of who has submitted
- F5 Reveal: own outcome, the memorised flags and the ranking
- F6 Next round, elimination to spectator and the end of the match. Not driven: needs more than two phones or several rounds; backend/internal/game/flagmemory tests cover the rules.
- F7 Rules: "How to play" in the lobby and after a match opens the rules over the room, never during a match; the rules page; the practice round
- F8 Reading the reveal: "Done reading" ends the reveal early once every online player of the round has tapped it

## How to get to it (player's view)

- Lobby, owner taps `game-flagmemory`, then `setting-<key>-<value>` buttons, then `start`
- F7: `rules-open` in the lobby or below a finished match; or home footer `rules-link` -> `rules-flagmemory`
- F8: `read` at the bottom of the reveal

## Driving it

Preconditions: `twoPhonesInARoom`.

- F1: owner taps `game-flagmemory`, `setting-showMs-1000`, `setting-loops-1`, `setting-flags-8` -> Bob sees
  `selected-game`, `setting-showMs-1000`, `setting-loops-1`, `setting-flags-8` and no `setting-flags-6`
- F2: `start` -> `prepare-countdown` once both have loaded, then both `memorise-flag` (within 15 s); no `rules-open`
- F3: both `tiles` with 25 items (within 30 s); Bob taps `tile-3` -> `aria-pressed=true`; after a reload still pressed
- F4: once 5 tiles are selected `submit` appears; Alice submits -> Bob's `done` is
  `t("flagmemory.done", { done: 1, online: 2 })`
- F5: Bob submits -> both `flagmemory-reveal` with `outcome`, `memorised` (8 items) and `ranking` (2 items)
- F6: `flagmemory-finished` at the end; eliminated players see `eliminated`
- F7: Bob taps `rules-open` in the lobby -> `rules-sheet` with `rules-flagmemory` -> `rules-close` -> the lobby again.
  On the rules page, `practice-start` -> `practice-flag`, then after 8 s `practice-tiles` (9 items); tap
  `[data-flag="ie"]`, `"is"`, `"ci"` and `practice-submit` -> `practice-score` is
  `t("flagmemory.yourCorrect", { n: 2, total: 3 })` with one item in `practice-wrong`
- F8: in F5's reveal Alice taps `read` -> Bob's `read-count` is `t("reveal.readCount", { read: 1, online: 2 })`;
  Bob taps `read` -> both `flagmemory-finished` at once, with `rules-open`

## Gotchas

- The practice flags come from `frontend/games/flagmemory/examples.json`; its grid is shuffled on every play, so
  tap tiles by `data-flag`, not by position. The Go test `TestFlagMemoryRulesExamples` fails when a practice flag
  is not drawable or two are nearly identical
- Wait about 300 ms after a tap before reloading: the selection must reach the server first
- The grid is shuffled per player, so tile N is a different flag on each phone
- Memorise time is flags x seconds each x times shown; 8 flags at 1 second, once, is 8 s. Set the shortest values the test needs
- Flags with coats of arms are large; a slow first preload is the images, not a hang
