# Quiz

Everyone sees the question and answers at the same time. Correct answers score points; the highest total wins.

| Topic | Rule | Status |
|---|---|---|
| Elimination | None; ranking by score only | Decided |
| Moderator | When the owner supplies the questions, the owner moderates and does not compete | Decided |
| Moderator | With built-in questions there is no moderator; the system advances and the owner may play | Decided |
| MVP content | Built-in questions only; custom questions come after the database | Decided |
| Answering race | Everyone may answer and faster answers score more (not first buzzer only) | Decided |
| Scoring | Correct: 500 + 500 x fraction of time left. Wrong or no answer: 0 | Default |
| Answers | Four options, final once submitted | Default |
| Length | 10 questions, 15 seconds each; a question ends early once everyone has answered | Default |
| Minimum players | 2 | Default |
| Prepare | Each question is announced by number for 3 seconds before it appears; with text-only questions there is nothing to load | Default |
| Reveal | 5 seconds, then the system moves on | Default |
| Reveal content | The correct answer, how many chose each option, the viewer's points for the question, rank and gap to the player one place above | Default |
| Streak | The reveal shows how many questions in a row the viewer has answered correctly; it does not change the score | Default |
| Question pool | Each match draws 10 questions at random from the built-in pool and shuffles each question's options | Default |
| Ranking | The top 5 plus the viewer; equal scores share a place | Default |
| End | The final ranking stays until the owner starts the next match | Default |

## Flow

```
prepare -> answer -> reveal (correct answer, own points, ranking) -> next question or end
```

## Hidden information

- Before the reveal, players receive neither the correct answer nor other players' choices, only how many have answered
- Answer time is the time the server receives the answer
