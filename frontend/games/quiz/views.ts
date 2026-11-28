// Mirrors quiz.View in backend/internal/game/quiz/view.go.

export type Phase = "prepare" | "answer" | "reveal" | "finished";

export type Rank = { player: string; name: string; score: number; place: number };

export type QuizView = {
  phase: Phase;
  number: number;
  total: number;
  question: { text: string; options: string[] } | null;
  answered: number;
  online: number;
  spectator: boolean;
  yourChoice: number | null;
  correct: number | null;
  yourPoints: number | null;
  leaderboard: Rank[] | null;
  /** In the reveal: how many chose each option. */
  counts: number[] | null;
  /** In the reveal, for players who are not first: the nearest player above and the points to draw level. */
  ahead: { name: string; place: number; gap: number } | null;
  /** In the reveal, for players: correct answers in a row, this one included. */
  streak: number | null;
};
