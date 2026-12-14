import { isMessageKey, t } from "@/lib/i18n";
import type { Room } from "@/lib/useRoom";
import { DejaPokeScreen, DejaPokeSettings } from "./dejapoke/DejaPoke";
import { DejaPokeRules } from "./dejapoke/Rules";
import { FlagMemoryScreen, FlagMemorySettings } from "./flagmemory/FlagMemory";
import { FlagMemoryRules } from "./flagmemory/Rules";
import { QuackCluckScreen, QuackCluckSettings } from "./quackcluck/QuackCluck";
import { QuackCluckRules } from "./quackcluck/Rules";
import { QuizScreen } from "./quiz/Quiz";

/** What every game's screen gets from the room page. view is the match's own view, as the game's server code
 * sent it; each game casts it to its own type. */
export type ScreenProps = {
  view: unknown;
  you: string;
  /** Avatar names by player ID, from the room's member list. Players who left fall back to the default. */
  avatars: Record<string, string>;
  deadline: number | null;
  /** The settings the match started with, as the game's Configure returned them. */
  settings: unknown;
  send: Room["send"];
};

/** What a game's settings panel in the lobby gets. Only the owner may change the settings; everyone sees them. */
export type SettingsProps = {
  settings: unknown;
  canChange: boolean;
  change: (settings: unknown) => void;
};

type Entry = {
  /** Screen shows a running or finished match. */
  Screen: (props: ScreenProps) => React.ReactNode;
  /** Settings shows the game's settings in the lobby; a game without settings leaves it out. */
  Settings?: (props: SettingsProps) => React.ReactNode;
  /** Rules explains the game; the lobby, the game screen and the rules page show it. A game without one leaves
   * it out. */
  Rules?: () => React.ReactNode;
};

/** GAMES maps each game's ID, as the server's Game.ID returns it, to its screens. Its title is the
 * translation "game.<ID>". */
export const GAMES: Record<string, Entry> = {
  quiz: { Screen: QuizScreen },
  flagmemory: { Screen: FlagMemoryScreen, Settings: FlagMemorySettings, Rules: FlagMemoryRules },
  dejapoke: { Screen: DejaPokeScreen, Settings: DejaPokeSettings, Rules: DejaPokeRules },
  quackcluck: { Screen: QuackCluckScreen, Settings: QuackCluckSettings, Rules: QuackCluckRules },
};

/** gameTitle is the game's name for players, or its ID when this page does not know the game yet. */
export function gameTitle(id: string): string {
  const key = `game.${id}`;
  return isMessageKey(key) ? t(key) : id;
}
