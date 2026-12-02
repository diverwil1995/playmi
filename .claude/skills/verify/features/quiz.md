# Quiz

Everyone answers the same question at the same time on their own phone; faster correct answers score more. Rules,
timings and scoring are in `docs/games/quiz.md`.

## Sub-features

- Q1 Prepare and answer: the question number shows, then the question with four options and the timer bar; others see how many have answered
- Q2 An answer survives a reload of the phone
- Q3 Reveal: the correct option, how many chose each option, the ranking and the gap to the player above
- Q4 The next question follows the reveal on its own
- Q5 The final ranking after the last question. Not driven: a full match is 10 questions, about 3 minutes.

## How to get to it (player's view)

- Lobby, owner leaves `game-quiz` selected (the default) and taps `start`

## Driving it

Preconditions: `twoPhonesInARoom`.

- Q1: `start` -> both `quiz-prepare` -> both `quiz-answer` (within 10 s) with `timer-bar`; Alice taps `option-0` ->
  Bob sees `t("quiz.answered", { answered: 1, online: 2 })`
- Q2: see room R7
- Q3: Bob answers too, so the question ends early -> both `quiz-reveal`; `stamp-correct` once; `count-0` and
  `count-1` are `t("quiz.count", { n: 1 })`; `leaderboard` has two items; `ahead` visible
- Q4: within 10 s of the reveal, `t("quiz.question", { n: 2, total: 10 })` appears
- Q5: after question 10, `quiz-finished` with `podium` and `final`; owner sees `start` and `lobby`

## Gotchas

- With two phones the question ends as soon as both answered; one phone not answering waits the full 15 seconds
- The correct option is random per match, so do not assume which option scores; check counts and the single stamp
- `option-N` is final once tapped (rulebook: Answers); tapping another option is not a way to test a change
- The timer bar seam appeared only in WebKit at fractional widths; the check runs at many widths for that reason
