// Mirrors flagmemory.View and flagmemory.Settings in backend/internal/game/flagmemory.

export type Phase = "prepare" | "memorise" | "pick" | "reveal" | "finished";

export type Settings = { memorise: number; pick: number; flags: number };

/** The owner's choices, as flagmemory.Configure accepts them. */
export const CHOICES = {
  memorise: [20, 30, 40],
  pick: [15, 20, 30, 45, 60],
  flags: [6, 8, 10],
} as const;

/** Each memorised flag stays on screen this long before the next one. */
export const SHOW_EACH_MS = 2000;

/** How many of the memorised flags are among the tiles. */
export const ANSWERS = 5;

/** names holds the country name in every language the server knows, by language tag. */
export type Shown = { code: string; names: Record<string, string>; answer: boolean };
export type Rank = { player: string; name: string; correct: number; selected: boolean; place: number };
export type Named = { player: string; name: string };
/** round is the round the player was eliminated in, 0 for winners. */
export type FinalRank = { player: string; name: string; place: number; round: number };

export type FlagMemoryView = {
  phase: Phase;
  round: number;
  remaining: number;
  online: number;
  /** Not competing in this round: eliminated earlier, or joined after the start. */
  spectator: boolean;
  preload: string[] | null;
  loaded: number;
  memorise: string[] | null;
  tiles: string[] | null;
  selection: string[] | null;
  submitted: boolean;
  done: number;
  memorised: Shown[] | null;
  yourCorrect: number | null;
  ranking: Rank[] | null;
  eliminated: Named[] | null;
  final: FinalRank[] | null;
};

export function flagUrl(code: string): string {
  return `/flags/${code}.svg`;
}
