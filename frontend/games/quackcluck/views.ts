// Mirrors quackcluck.View and quackcluck.Settings in backend/internal/game/quackcluck.

export type Phase = "answer" | "reveal" | "finished";

/** answer and reveal are in seconds; spicy includes the prompts with a double meaning. */
export type Settings = { answer: number; rounds: number; reveal: number; spicy: boolean };

/** The owner's choices, as quackcluck.Configure accepts them. */
export const CHOICES = {
  answer: [20, 30, 45],
  rounds: [5, 10, 15],
  reveal: [10, 15, 20],
} as const;

/** Values from the rulebook, as in quackcluck.go. */
export const MAX_ANSWER_LEN = 12;
export const PAIR_POINTS = 3;
export const CROWD_POINTS = 1;

/** The blank comes after before or before after, one of which is empty. */
export type Prompt = { before: string; after: string };
export type Named = { player: string; name: string };
/** answer is as its earliest submitter typed it; points is what each player in it scored. */
export type Group = { answer: string; players: Named[]; points: number };
/** round is the points of the last round, in the reveal. Equal totals share a place. */
export type Standing = { player: string; name: string; total: number; round: number; place: number };
export type Partners = { players: [Named, Named]; times: number };

export type QuackCluckView = {
  phase: Phase;
  round: number;
  rounds: number;
  prompt: Prompt | null;
  /** Players of the match who are online: the "everyone" that ends a phase early. */
  online: number;
  /** Joined after the start. */
  spectator: boolean;
  submitted: Named[] | null;
  /** The viewer's own answer as typed; empty if none. */
  yourAnswer: string;
  /** Exactly two first, then three or more, then lone answers. */
  groups: Group[] | null;
  missing: Named[] | null;
  standings: Standing[] | null;
  read: number;
  youRead: boolean;
  bestPartners: Partners[] | null;
};

/** answerText returns the answer as the server will keep it, trimmed, or null when the server would refuse it: 1 to
 * MAX_ANSWER_LEN characters, and something left once whitespace and punctuation are removed. */
export function answerText(raw: string): string | null {
  const text = raw.trim();
  const length = [...text].length;
  if (length < 1 || length > MAX_ANSWER_LEN) return null;
  if (text.normalize("NFKC").replace(/[\s\p{P}]/gu, "") === "") return null;
  return text;
}
