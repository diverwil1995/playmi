# Deja Poke

Memorise 16 playing cards, then pick 3 of them from memory to build the best five-card hand with 2 shared cards.
Players meet one on one in a knockout bracket; each pairing plays the best of 3 hands.

| Topic | Rule | Status |
|---|---|---|
| Name | Deja Poke in English; the Traditional Chinese name is in the translation files. Game ID `dejapoke` | Decided |
| Moderator | Not needed; the system deals and the owner may play | Decided |
| Format | Knockout: each round pairs the remaining players at random; the winner of each pairing advances and the loser becomes a spectator (CLAUDE.md, decision 4) | Decided |
| Series length | Best of 3 hands; the owner picks 1, 3 or 5 | Default |
| Odd number | One player advances without playing (a bye), drawn at random from those who have not had a bye yet in this match | Default |
| Pairing | Each round opens with 5 seconds showing every pairing and the bye, so players know their opponent before the first hand | Default |
| Lockstep | Every pairing of a round plays each hand at the same time. A pairing that is already decided waits for the others and watches their results | Default |
| Deal | Each hand deals 18 distinct cards from one 52-card deck: 16 to memorise and 2 shared. Everyone in the round gets the same 18 | Default |
| Layout | Each player's 16 cards are laid out in a 4 x 4 grid in that player's own random order; the letters A to P label the positions on that player's grid | Default |
| Memorise | All 16 cards face up | Decided |
| Memorise time | 30 seconds; the owner picks 20, 30, 45 or 60 | Default |
| Shared cards | Hidden while memorising; shown once the 16 are turned face down, so players cannot know in advance which cards they will need | Decided |
| Pick | Tap 3 face-down cards; tapping a chosen card again unselects it | Decided |
| Pick time | 30 seconds; the owner picks 15, 20, 30 or 45 | Default |
| Submit | A submit button appears once 3 are chosen and locks the choice; when time runs out a selection of 3 is submitted | Default |
| Selection sync | Every tap sends the whole current selection to the server, which keeps it; the view restores the selection after a reconnect | Default |
| Early end | The pick phase ends once every online player in an undecided pairing has submitted | Default |
| Hand | The 2 shared cards plus the 3 picked cards | Decided |
| Hand categories | The categories of Texas hold'em, low to high: high card, one pair, two pairs, three of a kind, straight, flush, full house, four of a kind, straight flush. Every hand has a category, so every hand can be compared | Decided |
| Card order | Standard poker throughout: ace highest, then K, Q, J, 10 down to 2. Suits never rank | Decided |
| Straights | Five consecutive ranks from A-2-3-4-5 (the lowest, where the ace counts low) up to 10-J-Q-K-A (the highest). Runs do not wrap around, so J-Q-K-A-2 is not a straight. Straights and straight flushes compare by their top card | Decided |
| Comparing hands | Standard poker: higher category wins. Within a category, compare the cards grouped by size (four, three, pair, single), larger groups first and higher ranks first within a size, rank by rank. Hands with the same ranks tie, whatever the suits | Decided |
| Incomplete hand | A player who has not chosen 3 cards when time runs out loses the hand; if both have not, the hand is a tie | Default |
| Tie | Both hands tie (the same ranks, such as a pair of 7s in different suits with the same other cards), or both are incomplete: the hand is dealt again and not counted | Default |
| Repeated ties | After 3 tied hands in a row in one pairing, the player who locked their picks first in the last of them advances; a selection of 3 left unsubmitted locks when time runs out. If neither picked 3 cards, or both locked at the same moment, one is drawn at random | Default |
| Reveal | 20 seconds, and the owner picks 10, 20 or 30: every card face up, both players' picks and hand categories, who won the hand and the series score. Everyone also sees every pairing's score and the categories of the hand just played | Default |
| Done reading | The reveal has a "Done reading" button; it ends early once every online player of the hand has tapped it, including a pairing the hand just decided. Players who did not play the hand only see the count | Default |
| Reveal reason | The reveal says in one line what decided the hand: a better category; within one category the first group that differs (four of a kind, three of a kind, pair, single card, or a straight's top card) with both ranks; equal ranks, which tie; or fewer than 3 cards picked | Default |
| Rules screen | "How to play" opens the rules over the lobby and below a finished match, never during one, and `/rules?game=dejapoke` shows them on a page of its own to send before a party. They explain a hand, rank the categories with real cards, ask which of two hands wins with the same one-line reasons as the reveal, and explain the knockout. The hands are in `frontend/games/dejapoke/examples.json`; a test plays each through the real comparison | Default |
| Prepare | None (CLAUDE.md, decision 3): the theme's four card pictures are fetched when the game screen opens, during the pairing, and a card whose picture has not arrived still shows its rank and suit | Default |
| Card art | Number cards are drawn in code: an ace shows one big suit, and 2 to 10 show as many suit pips as their rank in the pattern of printed cards, those below the middle upside down, so rank and suit read at a glance. Every jack, queen and king, and the ace of spades, shows the maintainer's duck picture for that card; one picture per rank serves all four suits. Large cards are laid out like printed ones: the rank with its suit under it in the top left corner and the same index upside down in the bottom right. Face-up cards carry no grid letter; the letters appear only on the face-down cards. Small cards (hands and shared cards) show rank and suit only. No third-party artwork | Default |
| Final ranking | The winner first, then everyone else by the round they were eliminated in, later first; players eliminated in the same round share a place | Default |
| Minimum players | 2 | Default |

## Length

A hand is at most about 80 seconds (30 to memorise, up to 30 to pick, up to 20 for the reveal), less when
everyone submits or finishes reading early. A round lasts as long as its longest
series, so with lockstep a best of 3 round takes 2 or 3 hands.

| Players | Rounds | Best of 1 | Best of 3 (at most) |
|---|---|---|---|
| 8 | 3 | about 4 minutes | about 12 minutes |
| 50 | 6 | about 9 minutes | about 25 minutes |

Tied hands add more. This is accepted: the owner can choose best of 1 for a large room. Whether a full room needs a
format of its own, such as best of 1 until the last few rounds, is decided after playtesting.

## Flow

```
pairing -> memorise -> pick -> reveal (hands, winner, series score) -> next hand, or the next round's pairing, or end
```

## Fairness and hidden information

- Both players of a pairing get the same 18 cards, so only memory and choice decide the hand; each sees them in a
  different order, so a glance at a neighbour's screen does not help
- The faces of the 16 cards are sent only during the memorise phase; after they are turned over, a view carries
  only letters until the reveal
- The shared cards are not sent before the pick phase
- An opponent's selection is not sent until the reveal
- Everyone not in the current hand (spectators, eliminated players, the bye and players whose pairing is already
  decided) does not receive the faces until the reveal, so they cannot prompt the players around them
- Submission time is the time the server receives the submission
- Screenshots during the memorise phase cannot be prevented; acceptable among friends
