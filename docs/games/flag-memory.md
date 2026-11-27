# Flag memory

Memorise 5 flags, then find them among 25. The lowest ranked are eliminated each round; the last player standing wins.

| Topic | Rule | Status |
|---|---|---|
| Moderator | Not needed; the system sets the questions and the owner may play | Decided |
| Memorise | 5 flags for 10 seconds | Decided |
| Pick | Choose 5 out of 25 flags | Decided |
| Ranking | By number correct; ties go to the faster player | Decided |
| Exact tie | Players tied on both, at the elimination line, all advance | Decided |
| Final | Played when 2 players remain | Decided |
| Elimination size | 8 players or fewer: 1 per round. More than 8: 30% per round, rounded down | Decided |
| Pick time | 20 seconds; the current selection is submitted when time runs out | Default |
| No selection | Always ranked last and excluded from the exact tie rule, so a room of disconnected players can end | Default |
| Nobody selects | The round is void, the game ends and the remaining players share the win | Default |
| Tied final | Replay up to 3 rounds, then share the win | Default |
| Difficulty | Distractor flags become more similar in later rounds | Default |
| Minimum players | 3 | Default |

## Why not eliminate one player per round with 50 players

Assuming about 40 seconds per round and nobody advancing through a tie:

| Approach | Rounds for 50 players, including the final | Approximate time |
|---|---|---|
| 1 per round | 49 | 33 minutes |
| 30% per round above 8 players | 12 | 8 minutes |

With 30%: 50 -> 35 -> 25 -> 18 -> 13 -> 10 -> 7, then one per round down to 2.

## Flow

```
prepare (preload images) -> memorise -> pick -> reveal (score, ranking, elimination) -> next round or end
```

## Fairness and hidden information

- Everyone gets the same flags, but the 25 are arranged differently for each player to prevent copying a neighbour
- All 25 images are preloaded without revealing which 5 are the question; the question is not sent again in the pick phase
- The countdown starts after images are loaded (CLAUDE.md, decision 3)
- Nearly identical flags never appear together (such as Romania and Chad, or Indonesia and Monaco); this needs an exclusion list
- Answer time is the time the server receives the answer
- Screenshots during the memorise phase cannot be prevented; acceptable among friends
