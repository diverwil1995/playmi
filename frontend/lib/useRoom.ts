"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import type { RoomView } from "./views";

// Close codes from backend/internal/realtime.
const REPLACED = 4000;
const UNKNOWN_PLAYER = 4001;
const LEFT = 4002;
const REMOVED = 4003;
const ROOM_NOT_FOUND = 4004;
const ROOM_CLOSED = 4005;

export type Connection =
  | { state: "connecting" }
  | { state: "open" }
  | { state: "reconnecting" }
  | { state: "replaced" } // another tab took over: never reconnect, or the two tabs keep replacing each other
  | { state: "unknownPlayer" } // the cookie is not a member of this room: join again
  | { state: "notFound" }
  | { state: "left" } // this member left, on this tab or another
  | { state: "removed" } // the owner removed this member
  | { state: "closed" }; // the owner closed the room

export type Room = {
  connection: Connection;
  view: RoomView | null;
  /** When the current deadline passes, on the performance.now() clock; null without a deadline. */
  deadline: number | null;
  send: (message: { type: string } & Record<string, unknown>) => void;
  /** reconnect tries again at once, for example after joining. */
  reconnect: () => void;
};

/**
 * useRoom keeps one WebSocket to the room open. It reconnects with backoff after a drop, at once when the phone
 * comes back to the page, and never after a close code that says reconnecting cannot help.
 */
export function useRoom(code: string): Room {
  const [connection, setConnection] = useState<Connection>({ state: "connecting" });
  const [view, setView] = useState<RoomView | null>(null);
  const [deadline, setDeadline] = useState<number | null>(null);
  const socket = useRef<WebSocket | null>(null);
  const retryTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const attempts = useRef(0);
  const stopped = useRef(false); // set by a final close code or by unmounting

  // A named function so the retry timer can schedule it while `connect` is still being initialized.
  const connect = useCallback(function connect() {
    clearTimeout(retryTimer.current);
    if (stopped.current) return;
    if (socket.current && socket.current.readyState <= WebSocket.OPEN) return;
    const scheme = location.protocol === "https:" ? "wss" : "ws";
    const ws = new WebSocket(`${scheme}://${location.host}/rooms/${encodeURIComponent(code)}/ws`);
    socket.current = ws;

    ws.onopen = () => {
      attempts.current = 0;
      setConnection({ state: "open" });
    };
    ws.onmessage = (event: MessageEvent<string>) => {
      const v = JSON.parse(event.data) as RoomView;
      if (v.type !== "view") return;
      setView(v);
      // A remaining time, not a clock time: the phone's clock may be seconds off from the server's.
      setDeadline(v.remainingMs > 0 ? performance.now() + v.remainingMs : null);
    };
    ws.onclose = (event) => {
      // A socket this hook already replaced or closed may report its close late; only the current one counts.
      if (socket.current !== ws) return;
      socket.current = null;
      if (stopped.current) return;
      const final: Record<number, Connection> = {
        [REPLACED]: { state: "replaced" },
        [UNKNOWN_PLAYER]: { state: "unknownPlayer" },
        [ROOM_NOT_FOUND]: { state: "notFound" },
        [LEFT]: { state: "left" },
        [REMOVED]: { state: "removed" },
        [ROOM_CLOSED]: { state: "closed" },
      };
      const end = final[event.code];
      if (end) {
        stopped.current = true; // neither the backoff timer nor unlocking the phone may reconnect now
        clearTimeout(retryTimer.current);
        setConnection(end);
        return;
      }
      setConnection({ state: "reconnecting" });
      // 0.5 s, 1 s, 2 s ... up to 10 s, with jitter so 50 phones do not all retry at the same moment.
      const wait = Math.min(10_000, 500 * 2 ** attempts.current) * (0.5 + Math.random() / 2);
      attempts.current++;
      retryTimer.current = setTimeout(connect, wait);
    };
  }, [code]);

  useEffect(() => {
    stopped.current = false;
    connect();
    // Unlocking the phone should not wait for the backoff timer.
    const onVisible = () => {
      if (document.visibilityState === "visible" && !socket.current && !stopped.current) connect();
    };
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      stopped.current = true;
      document.removeEventListener("visibilitychange", onVisible);
      clearTimeout(retryTimer.current);
      const ws = socket.current;
      socket.current = null; // so its close event is recognized as stale
      ws?.close();
    };
  }, [connect]);

  const send = useCallback((message: { type: string } & Record<string, unknown>) => {
    if (socket.current?.readyState === WebSocket.OPEN) socket.current.send(JSON.stringify(message));
  }, []);

  const reconnect = useCallback(() => {
    stopped.current = false;
    setConnection({ state: "connecting" });
    connect();
  }, [connect]);

  return { connection, view, deadline, send, reconnect };
}
