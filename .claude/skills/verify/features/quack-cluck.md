# Quack & Cluck

Each round shows a word with a blank; every player secretly types one word into it, and all answers are revealed
together. Matching exactly one other player scores best. Rules, scoring and fairness are in
`docs/games/quack-cluck.md`.

## Sub-features

- C1 Settings: the owner chooses the answer time, the number of rounds, the reveal time and the double-meaning prompts; others see only the chosen values
- C2 Answer: the prompt with its blank as the input box; submit stays disabled until 1 to 12 characters remain after trimming and something besides punctuation
- C3 Draft: the text typed but not submitted stays on the phone through a reload
- C4 Submitted: the count and names of who has submitted, never their answers
- C5 Reveal: groups appear one by one, pairs in sun, three or more in mint, lone answers in silver, the viewer's group outlined, each answer shown inside the prompt; the viewer's outcome with its picture; points and totals; the round number
- C6 Reading the reveal: "Done reading" ends the reveal early once every online player has tapped it
- C7 End: final ranking with shared places, the viewer's place and the best partners
- C8 Rules: "How to play" in the lobby and after a match opens the rules over the room, never during a match; the rules page
- C9 Too many players: with more than 8 online the lobby says why the match cannot start. Not driven: needs nine phones; `backend/internal/room` tests cover the refusal.

## How to get to it (player's view)

- Lobby, owner taps `game-quackcluck`, then `setting-<key>-<value>` buttons (`setting-spicy-true` for the switch), then `start`
- C8: `rules-open` in the lobby or below a finished match; or home footer `rules-link` -> `rules-quackcluck`
- C6: `read` at the bottom of the reveal

## Driving it

Preconditions: `threePhonesInARoom` (Alice owns the room; Bob and Carol joined).

- C1: owner taps `game-quackcluck`, `setting-rounds-5`, `setting-spicy-true` -> Bob sees `selected-game`,
  `setting-rounds-5`, `setting-spicy-true` and no `setting-rounds-10`
- C2: `start` -> every phone's `round` is `t("quackcluck.round", { n: 1, total: 5 })`; Carol's `submit` is disabled
  for blank, punctuation-only and 13-character text in `answer`, enabled for `Chick`
- C3: Carol reloads -> `answer` still holds `Chick`
- C4: Alice submits -> her `sent`; Bob's `submitted-count` is `t("quackcluck.submitted", { n: 1, online: 3 })`,
  `submitted` names Alice, and her answer appears nowhere on Bob's page
- C5: Bob submits `mallard!` and Carol `Chick` -> `quackcluck-reveal` on every phone; Alice's first `group` has
  `data-size=2`, `data-mine=true` and her spelling `Mallard`, its `group-word` the prompt with it in the blank; her `outcome` is the pair line naming Bob; Carol's
  `outcome` is `t("quackcluck.outcome.lone")`; `standings` has 3 items
- C6: Alice taps `read` -> Bob's `read-count` is `t("reveal.readCount", { read: 1, online: 3 })`; Bob and Carol tap
  `read` -> the reveal ends at once
- C7: four more rounds with Alice and Bob matching -> `quackcluck-finished`; Alice's `your-place` is first, Carol's
  third; `best-partners` names Alice and Bob, 5 times
- C8: Bob taps `rules-open` in the lobby -> `rules-quackcluck` with 3 items in `rules-points` -> `rules-close` -> the
  lobby again; on the rules page `rules-title` names the game

## Gotchas

- The last player to submit ends the answer phase at once, so their phone may never show `sent`
- The groups take up to 3 seconds to appear; Playwright counts a group still fading in as visible, so wait before
  a screenshot
- The draft is in the phone's storage under one key; a new browser context starts without one
