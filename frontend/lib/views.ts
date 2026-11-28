// The views the server pushes over the WebSocket. They mirror room.View and quiz.View in the backend; there is
// no schema for WebSocket messages yet, so keep these in step by hand.

export type Member = { id: string; name: string; avatar: string; online: boolean };

export type RoomView<Game = unknown> = {
  type: "view";
  room: string;
  you: string;
  owner: string;
  members: Member[];
  minPlayers: number;
  canStart: boolean;
  remainingMs: number;
  game: Game | null;
};
