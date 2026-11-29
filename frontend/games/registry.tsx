import { isMessageKey, t } from "@/lib/i18n";
import type { Room } from "@/lib/useRoom";
import { QuizScreen } from "./quiz/Quiz";

/** What every game's screen gets from the room page. view is the match's own view, as the game's server code
 * sent it; each game casts it to its own type. */
export type ScreenProps = {
  view: unknown;
  you: string;
  /** Avatar names by player ID, from the room's member list. Players who left fall back to the default. */
  avatars: Record<string, string>;
  deadline: number | null;
  send: Room["send"];
};

type Entry = {
  /** Screen shows a running or finished match. */
  Screen: (props: ScreenProps) => React.ReactNode;
};

/** GAMES maps each game's ID, as the server's Game.ID returns it, to its screens. Its title is the
 * translation "game.<ID>". */
export const GAMES: Record<string, Entry> = {
  quiz: { Screen: QuizScreen },
};

/** gameTitle is the game's name for players, or its ID when this page does not know the game yet. */
export function gameTitle(id: string): string {
  const key = `game.${id}`;
  return isMessageKey(key) ? t(key) : id;
}
