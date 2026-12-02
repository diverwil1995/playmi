# Deja Poke

Players are paired each round; both in a pairing memorise the same 16 cards, then pick from the face-down backs
to make the best hand with the shared cards. Winners go on until one is left. Rules, timings and fairness are in
`docs/games/deja-poke.md`.

## Sub-features

- D1 Settings: the owner chooses best of 1, 3 or 5 and the memorise time; others see only the chosen values
- D2 Pairing: each round opens with who plays whom
- D3 Memorise: the 16 cards face up
- D4 Pick: only backs and the shared cards are shown; each selection is sent at once and survives a reload
- D5 Submit, and the count of who has submitted
- D6 Reveal: the 16 cards, both hands and the outcome
- D7 Next hand of a series, next round, the bye and the end of the match. Not driven: needs three or more phones or several hands; backend/internal/game tests cover the rules.

## How to get to it (player's view)

- Lobby, owner taps `game-dejapoke`, then `setting-<key>-<value>` buttons, then `start`

## Driving it

Preconditions: `twoPhonesInARoom`.

- D1: owner taps `game-dejapoke`, `setting-bestOf-1`, `setting-memorise-20` -> Bob sees `selected-game`,
  `setting-bestOf-1` and no `setting-bestOf-3`
- D2: `start` -> both `matchup`; owner's `pairings` has one item
- D3: both `memorise-cards` with 16 items (within 10 s)
- D4: both `backs` (within 30 s); exactly 2 `[data-card]` on the page (the shared cards); Bob taps `back-3` ->
  `aria-pressed=true`; after a reload still pressed
- D5: Alice picks `back-0..2` and `submit` -> Bob's `done` is `t("dejapoke.done", { done: 1, online: 2 })`
- D6: Bob submits -> both `dejapoke-reveal` with `outcome`, `revealed-cards` (16 items) and 6 `[data-card]` in `hands`
- D7: a bye shows `bye`; the end shows `dejapoke-finished`

## Gotchas

- Counting `[data-card]` during the pick is the hidden-information check (rulebook: Fairness): a face that leaks
  into the view shows up as an extra card
- The card order differs per player of a pairing, so `back-N` is a different card on each phone
- Wait about 300 ms after a tap before reloading: the selection must reach the server first
- With two phones there is one pairing and no bye; D7 needs at least three
