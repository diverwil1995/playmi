# Flag memory

Memorise 5 flags, then find them among 25. The lower half is eliminated each round; the last player standing wins.

| Topic | Rule | Status |
|---|---|---|
| Moderator | Not needed; the system sets the questions and the owner may play | Decided |
| Memorise | The 5 flags take turns on screen, 2 seconds each, looping from the fifth back to the first | Decided |
| Memorise names | No country names; they appear in the reveal | Decided |
| Memorise order | Every player sees the flags in the same order from the same start; dots show which of the 5 is on screen | Decided |
| Pick | Choose 5 out of 25 flags; tapping a chosen flag again unselects it | Decided |
| Submit | A submit button appears once 5 are chosen and locks the choice; when time runs out the current selection is submitted | Decided |
| Selection sync | Every tap sends the whole current selection to the server, which keeps it; the phone shows the tap at once, and the view restores the selection after a reconnect | Decided |
| Early end | The pick phase ends once every online remaining player has submitted | Default |
| Durations | The owner sets the memorise and pick times before starting | Decided |
| Memorise time | 30 seconds, so each flag is seen 3 times; the owner picks from 10, 20, 30 or 40 | Default |
| Pick time | 30 seconds; the owner picks from 15, 20, 30, 45 or 60 | Default |
| Prepare | Ends once every online player has reported the images loaded, or after 10 seconds | Default |
| Reveal | 8 seconds: the 5 flags with their names, the viewer's number correct, the ranking and who was eliminated this round | Default |
| Ranking | By number correct; ties go to the player who submitted first | Decided |
| Exact tie | Players tied on both, at the elimination line, all advance | Decided |
| Elimination size | Half the remaining players each round, rounded down: 3 players lose 1, 2 players are the final | Decided |
| Flag set | Every flag in flag-icons (MIT licence), regions included, except the excluded ones below; country names live in a content file | Decided |
| Distractors | Drawn at random, except that nearly identical flags never appear together: same layout and colours, differing only in shade or a small emblem. Mirrored or inverted pairs (Ireland and Ivory Coast, Iceland and Norway) may, since telling them apart is the memory test | Decided |
| Excluded flags | Never drawn: the blank placeholder (`xx`) and territories whose flag is exactly another's, which is drawn instead (French overseas territories show France's, Bouvet Island Norway's, and so on). `backend/internal/content/flags.json` lists each with its reason | Decided |
| Country names | Traditional Chinese names in `backend/internal/content`; a test checks that every drawable flag has one | Decided |
| No selection | Always ranked last and excluded from the exact tie rule, so a room of disconnected players can end | Default |
| Nobody selects | The round is void, the game ends and the remaining players share the win | Default |
| Tied final | Replay up to 3 rounds, then share the win | Default |
| Minimum players | 2 | Default |

## Length

Halving each round, 50 players take 6 rounds: 50 -> 25 -> 13 -> 7 -> 4 -> 2 -> 1. With the default times a round
is about 70 seconds (loading, 30 to memorise, up to 30 to pick, the reveal), so a full room plays for about 7
minutes.

Players who never press submit are all submitted at the same moment when time runs out, so exact ties at the
elimination line are common and such a round may eliminate fewer than half. This is accepted; it only adds rounds.

## Flow

```
prepare (preload images) -> memorise -> pick -> reveal (score, ranking, elimination) -> next round or end
```

## Fairness and hidden information

- Everyone gets the same flags, but the 25 are arranged differently for each player to prevent copying a neighbour
- All 25 images are preloaded without revealing which 5 are the question: the preload list is sorted, never in
  question order, and the question is not sent again in the pick phase
- Spectators, eliminated players included, do not receive the 5 flags until the reveal, so they cannot prompt the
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
