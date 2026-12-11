// The views the server pushes over the WebSocket. They mirror room.View and quiz.View in the backend; there is
// no schema for WebSocket messages yet, so keep these in step by hand.

export type Member = { id: string; name: string; avatar: string; online: boolean };

/** Setup is the game the owner selected in the lobby and its settings, which only that game understands. */
export type Setup = { game: string; settings: unknown };

export type RoomView<Game = unknown> = {
  type: "view";
  room: string;
  you: string;
  owner: string;
  members: Member[];
  /** IDs of the games the owner may select, in lobby order. */
  games: string[];
  setup: Setup;
  /** Of the selected game. */
  minPlayers: number;
  /** Of the selected game; online members count, spectators included. */
  maxPlayers: number;
  canStart: boolean;
  /** A match is on screen and over. */
  finished: boolean;
  remainingMs: number;
  game: Game | null;
};
