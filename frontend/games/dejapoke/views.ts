// Mirrors dejapoke.View and dejapoke.Settings in backend/internal/game/dejapoke.

export type Phase = "pairing" | "memorise" | "pick" | "reveal" | "finished";

export type Settings = { memorise: number; pick: number; bestOf: number; reveal: number };

/** The owner's choices, as dejapoke.Configure accepts them. */
export const CHOICES = {
  memorise: [20, 30, 45, 60],
  pick: [15, 20, 30, 45],
  bestOf: [1, 3, 5],
  reveal: [10, 20, 30],
} as const;

export const GRID_SIZE = 16;
export const PICKS = 3;

/** playing: in an undecided pairing; waiting: the pairing is decided; bye: advancing without playing this round;
 * spectator: eliminated earlier, or joined after the start. */
export type Status = "playing" | "waiting" | "bye" | "spectator";

export type Suit = "clubs" | "diamonds" | "hearts" | "spades";
/** rank is 1 (ace) to 13 (king). */
export type Card = { rank: number; suit: Suit };

export type Category =
  | "highCard"
  | "onePair"
  | "twoPairs"
  | "threeOfAKind"
  | "straight"
  | "flush"
  | "fullHouse"
  | "fourOfAKind"
  | "straightFlush";

/** Reason is what decided a hand, the same from either side. For "rank", high is the winner's rank where the
 * hands first differ and low the loser's, in a group: four, three, pair, single, or a straight's top card. */
export type Reason =
  | { kind: "category" | "tie" | "incomplete" }
  | { kind: "rank"; group: "four" | "three" | "pair" | "single" | "top"; high: number; low: number };

/** A hand of "" means fewer than 3 cards were picked. */
export type Result = {
  yourPick: Card[] | null;
  yourHand: Category | "";
  theirPick: Card[] | null;
  theirHand: Category | "";
  outcome: "win" | "loss" | "tie";
  reason: Reason;
  byTies: boolean;
};

export type Named = { player: string; name: string };

/** hands are the categories of the latest hand, when played is true. */
export type Pairing = {
  players: [Named, Named];
  wins: [number, number];
  winner: string;
  hands: [Category | "", Category | ""];
  played: boolean;
};

/** round is the round the player was eliminated in, 0 for the winner. */
export type FinalRank = { player: string; name: string; place: number; round: number };

export type DejaPokeView = {
  phase: Phase;
  round: number;
  hand: number;
  bestOf: number;
  remaining: number;
  status: Status;
  opponent: Named | null;
  wins: number;
  losses: number;
  series: "" | "won" | "lost";
  online: number;
  done: number;
  /** reveal: online players of the hand who are done reading it */
  read: number;
  youRead: boolean;
  /** In the viewer's own layout while memorising and at the reveal; positions are indexes into it. */
  cards: Card[] | null;
  shared: Card[] | null;
  selection: number[] | null;
  submitted: boolean;
  result: Result | null;
  pairings: Pairing[] | null;
  bye: Named | null;
  final: FinalRank[] | null;
};

/** letter labels a position in the grid: A to P. */
export function letter(position: number): string {
  return String.fromCharCode(65 + position);
}
