# Quack & Cluck

Each round shows a word with a blank, such as "hot ___". Every player secretly types one word to fill it, and all
answers are revealed at once. Matching exactly one other player scores best; an answer everyone thought of scores
little. The highest total after a fixed number of rounds wins.

| Topic | Rule | Status |
|---|---|---|
| Name | Quack & Cluck in English; the Traditional Chinese name is in the translation files. Game ID `quackcluck` | Decided |
| Moderator | Not needed; the system draws the prompts and the owner may play | Decided |
| Players | 3 to 8 | Default |
| Too many players | With more online members than the maximum, spectators included, the match cannot start and the lobby says why; the owner removes someone or the group opens a second room. No tables or splitting | Decided |
| Round | One prompt with a blank before or after it; each player types one answer without talking, and all are revealed together | Decided |
| Answer | 1 to 12 characters after trimming, and not empty after normalizing (only punctuation is refused); the submit button stays disabled until then, and the server checks again | Default |
| Submit | Final once submitted | Decided |
| No submission | An answer not submitted when time runs out is no answer: 0 points and in no group. The unsubmitted text is not sent; typing with an input method is often mid-composition | Decided |
| Draft | Kept on the phone only, so a reload or reconnect restores it | Decided |
| Answer time | 30 seconds; the owner picks 20, 30 or 45 | Default |
| Early end | The answer phase ends once every online player has submitted | Default |
| Answered | During the answer phase everyone sees how many have submitted and who, never what | Default |
| Matching | Two answers are the same when they are identical after normalizing; typos and synonyms are different answers | Decided |
| Normalizing | NFKC (full-width and half-width forms), lower case, all whitespace and punctuation removed. No Traditional and Simplified folding: prompts are Traditional Chinese and players type it | Decided |
| Scoring | Exactly 2 players with the same answer score 3 each; 3 or more score 1 each; a lone answer scores 0 | Default |
| Length | 10 rounds; the owner picks 5, 10 or 15 | Default |
| Final ranking | By total points; equal totals share a place. The end screen also shows the viewer's place | Decided |
| Best partners | The end screen names the pair who matched as exactly 2 most often; tied pairs are all named, and nobody is named when no pair matched | Default |
| Prompts | Written by us, never copied from an existing card set; in `backend/internal/content/quackcluck.zh-TW.json`, Traditional Chinese only for now, so an English interface shows Chinese prompts (CLAUDE.md, decision 11) | Decided |
| Prompt format | `before` and `after` the blank, exactly one of them empty: the blank is always first or last. Blanks in the middle were tried and nearly all had a single answer | Decided |
| Good prompts | Answers cluster on a few common words. Not one obvious answer (everyone matches) and not endless answers (nobody matches) | Decided |
| Spicy prompts | Prompts with a double meaning are marked `"spicy": true`; a lobby setting includes them, off by default. When on, they are shuffled in with the rest, not grouped. Nothing explicit: the repository is public | Default |
| Draw | Like a deck within one room: no prompt repeats until every drawable prompt has been used, then the deck is reshuffled; a new room starts a new deck. Needs a change to the game interface, see below | Default |
| Pool size | At least 120 drawable prompts with spicy prompts off; a test checks it, and that no prompt appears twice | Default |
| Question banks | Only the built-in prompts. Choosing a bank waits for question banks (`docs/todo.md`) | Open |
| Prepare | None (CLAUDE.md, decision 3): prompts are text, and the mascot pictures are fetched with the game screen | Default |
| Reveal order | Groups of exactly 2 first, then 3 or more, then lone answers, then the names of those who did not answer. Each group shows the answer, its members and their points; the viewer's group is outlined | Default |
| Group label | A group's answer is shown as typed by its earliest submitter | Default |
| Reveal animation | Groups appear one by one on the phone, lone answers first and pairs last, within 3 seconds; the server's timing does not change | Default |
| Reveal content | Also every player's total and points this round, sorted by total, and the round number ("3 / 10") | Default |
| Reveal time | 15 seconds; the owner picks 10, 15 or 20 | Default |
| Done reading | The reveal has a "Done reading" button; it ends early once every online player has tapped it. Spectators' taps do not count | Default |
| Offline | A submitted answer counts; a player who returns before time runs out may still answer; offline players do not hold up the early end. A member who leaves or is removed counts as offline for the rest of the match and keeps their points (CLAUDE.md, decision 13) | Decided |
| Too few online | When fewer than 2 players are online as a round would start, the match ends with the current totals | Default |
| Joining mid-match | As a spectator (CLAUDE.md, decision 10), who sees the prompt and the reveal | Decided |
| Rules screen | Like the other games' "How to play"; contents not yet discussed | Open |

## Length

A round is at most about 45 seconds (30 to answer, 15 for the reveal), so 10 rounds take at most about 8 minutes,
less when everyone submits or finishes reading early.

## Flow

```
answer -> reveal (groups, points, totals) -> next round or end (final ranking, best partners)
```

## Fairness and hidden information

- Answers are not sent to anyone, spectators included, before the reveal; the answer phase shows only who has
  submitted
- The same prompt goes to everyone at the same time
- Answer time is the time the server receives the submission
- Players can see each other's screens and talk; not talking is a house rule, as at a table

## Artwork

A yellow chick joins the white duck as its partner. The pictures come from the maintainer, like the duck's, and
are listed in `docs/design.md`.

| Pose | Screen | Status |
|---|---|---|
| Duck and chick turned away from each other, each talking with a different icon in a speech bubble | Home page card, rules screen (`pair-talk.png`) | Default |
| Duck peeking from behind a blank card showing only an underline; chick thinking | Answer phase (`pair-peek.png`) | Default |
| Duck and chick jumping into a high five | Reveal, viewer matched exactly one other (`pair-cheer.png`) | Default |
| Three bored ducks squeezed together under a "..." | Reveal, viewer in a group of 3 or more (`pair-crowd.png`) | Default |
| Chick squawking, duck baffled under a purple swirl | Reveal, lone or no answer (`pair-dizzy.png`) | Default |
| Duck with a wing round the chick, cheek to cheek, a heart above | End screen, best partners (`pair-hug.png`) | Default |

Colors use the existing tokens: groups of exactly 2 in sun, 3 or more in mint, lone answers in silver, no answer in
muted; the blank in the prompt is drawn like an input box.

## Changes outside the game

Two changes to the game interface and the room, recorded here because the rules above depend on them; the details
are settled when they are built (`docs/todo.md`):

- A game declares a maximum number of players, as it declares a minimum, and the room refuses to start above it.
  The other games take the room's limit
- `Start` also receives this room's last finished match of the same game, or nothing, so a game can carry state
  such as the deck from one match to the next. The room keeps and hands it over without reading it
