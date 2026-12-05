# Flag memory

Memorise 6 to 10 flags, then find the 5 of them that are hidden among 25. The lower half is eliminated each round;
the last player standing wins.

| Topic | Rule | Status |
|---|---|---|
| Moderator | Not needed; the system sets the questions and the owner may play | Decided |
| Memorise | The memorised flags take turns on screen for the same time each, looping from the last back to the first as many times as the owner chose | Decided |
| Memorised flags | 6; the owner picks 6, 8 or 10. Exactly 5 of them are among the 25 in the pick phase, so players must remember them all to know which 5 | Decided |
| Memorise names | No country names; they appear in the reveal | Decided |
| Memorise order | Every player sees the flags in the same order from the same start; dots show which of them is on screen | Decided |
| Pick | Choose 5 out of 25 flags; tapping a chosen flag again unselects it | Decided |
| Submit | A submit button appears once 5 are chosen and locks the choice; when time runs out the current selection is submitted | Decided |
| Selection sync | Every tap sends the whole current selection to the server, which keeps it; the phone shows the tap at once, and the view restores the selection after a reconnect | Decided |
| Early end | The pick phase ends once every online remaining player has submitted | Default |
| Match settings | Before starting, the owner sets the number of memorised flags, how long each is shown, how many times they are shown, the pick time and the reveal time | Decided |
| Showing each flag | 2 seconds; the owner picks 1, 1.5 or 2 | Default |
| Times shown | 2; the owner picks 1, 2 or 3 | Default |
| Memorise time | Flags x seconds each x times shown, so every flag is on screen equally often and a loop never stops halfway: 24 seconds at the defaults, 6 to 60 seconds over all choices | Decided |
| Pick time | 30 seconds; the owner picks from 15, 20, 30, 45 or 60 | Default |
| Prepare | Every image of the round is preloaded, memorised flags and the 25 alike; ends once every online remaining player has reported them loaded, but never before 3 seconds, so a round whose images are cached does not just flash by; the screen counts those seconds down once everyone has loaded. At most 10 seconds | Default |
| Reveal | 20 seconds, and the owner picks 10, 20 or 30: the memorised flags with their names, marking the 5 that were among the 25, the viewer's number correct, the ranking and who was eliminated this round | Default |
| Done reading | The reveal has a "Done reading" button; it ends early once every online player of the round, those it eliminated included, has tapped it. Spectators' taps do not count | Default |
| Ranking | By number correct; ties go to the player who submitted first | Decided |
| Exact tie | Players tied on both, at the elimination line, all advance | Decided |
| Elimination size | Half the remaining players each round, rounded down: 3 players lose 1, 2 players are the final | Decided |
| Flag set | Every flag in flag-icons (MIT licence), regions included, except the excluded ones below; country names live in a content file | Decided |
| Distractors | Drawn at random, except that nearly identical flags never appear in the same round, counting the memorised flags and the 25 together: same layout and colours, differing only in shade or a small emblem. Mirrored or inverted pairs (Ireland and Ivory Coast, Iceland and Norway) may, since telling them apart is the memory test | Decided |
| Excluded flags | Never drawn: the blank placeholder (`xx`) and territories whose flag is exactly another's, which is drawn instead (French overseas territories show France's, Bouvet Island Norway's, and so on). `backend/internal/content/flags.json` lists each with its reason | Decided |
| Country names | Traditional Chinese names in `backend/internal/content`; a test checks that every drawable flag has one | Decided |
| No selection | Players who select nothing are eliminated, even when that is more than half, and ranked last; the exact tie rule does not apply to them | Decided |
| Nobody selects | The round is void, the game ends and the remaining players share the win | Default |
| No elimination | After 3 rounds in a row that eliminate nobody (exact ties, a tied final), the remaining players share the win | Decided |
| Repeats | A flag may appear again in a later round of the same match, as a distractor or as one of the 5 | Decided |
| Rules screen | "How to play" opens the rules over the lobby and below a finished match, never during one, and `/rules?game=flagmemory` shows them on a page of their own. They explain a round, offer a practice round on the phone alone (memorise 4 flags for 8 seconds, one pass, then find the 3 of them among 9 with no time limit; the result marks each flag without names) and explain ranking and elimination. The practice flags are in `frontend/games/flagmemory/examples.json`; a test checks they are drawable and never nearly identical | Default |
| Final ranking | The winners first, sharing a place; then everyone else by the round they were eliminated in, later first, and within one round by that round's ranking | Decided |
| Minimum players | 2 | Default |

## Length

Halving each round, 50 players take 6 rounds: 50 -> 25 -> 13 -> 7 -> 4 -> 2 -> 1. With the default times a round
is at most about 80 seconds (3 to load, 24 to memorise, up to 30 to pick, up to 20 for the reveal), so a full
room plays for about 8 minutes, less when everyone submits or finishes reading early.

Players who never press submit are all submitted at the same moment when time runs out, so exact ties at the
elimination line are common and such a round may eliminate fewer than half. This is accepted; it only adds rounds.

## Flow

```
prepare (preload images) -> memorise -> pick -> reveal (score, ranking, elimination) -> next round or end
```

## Fairness and hidden information

- Everyone gets the same flags, but the 25 are arranged differently for each player to prevent copying a neighbour
- Every image of the round is preloaded without revealing which are memorised: the preload list is sorted, never in
  memorise order, and the memorised flags are not sent again in the pick phase
- Spectators, eliminated players included, do not receive the memorised flags until the reveal, so they cannot prompt the
  players around them
- The countdown starts after images are loaded (CLAUDE.md, decision 3)
- Nearly identical flags never appear together (such as Romania and Chad, or Indonesia and Monaco). The groups are
  in `backend/internal/content/flags.json`; a flag may be in several, since looking alike is not transitive.
  Comparing rendered images found the candidates, but a pixel distance cannot decide alone: Romania and Chad
  differ only in shade yet score as far apart as many flags nobody would confuse, so the groups were chosen by eye
- The blue ensigns with a badge (and Australia, New Zealand and the Cook Islands) are drawn, but form one group:
  their badges are hard to tell apart at tile size, so at most one of them is in a round
- Answer time is the time the server receives the submission
- Screenshots during the memorise phase cannot be prevented; acceptable among friends
