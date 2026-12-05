// Mirrors flagmemory.View and flagmemory.Settings in backend/internal/game/flagmemory.

export type Phase = "prepare" | "memorise" | "pick" | "reveal" | "finished";

/** showMs is how long each memorised flag is on screen, loops how many times they are all shown; pick and reveal
 * are in seconds. */
export type Settings = { showMs: number; loops: number; pick: number; flags: number; reveal: number };

/** The owner's choices, as flagmemory.Configure accepts them. */
export const CHOICES = {
  flags: [6, 8, 10],
  showMs: [1000, 1500, 2000],
  loops: [1, 2, 3],
  pick: [15, 20, 30, 45, 60],
  reveal: [10, 20, 30],
} as const;

/** memoriseMs is the length of the memorise phase, as the server works it out from the settings. */
export function memoriseMs(s: Settings): number {
  return s.flags * s.showMs * s.loops;
}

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
  /** reveal: online players of the round who are done reading it */
  read: number;
  youRead: boolean;
  final: FinalRank[] | null;
};

export function flagUrl(code: string): string {
  return `/flags/${code}.svg`;
}
