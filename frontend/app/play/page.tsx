"use client";

import { Suspense, useEffect, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { QRCodeSVG } from "qrcode.react";
import { Quiz } from "@/games/quiz/Quiz";
import type { QuizView } from "@/games/quiz/views";
import { ApiFailure, joinRoom } from "@/lib/api";
import { t } from "@/lib/i18n";
import { useRoom } from "@/lib/useRoom";
import type { RoomView } from "@/lib/views";
import { Button, Card, Field, Notice } from "../ui";

export default function PlayPage() {
  return (
    <Suspense>
      <Play />
    </Suspense>
  );
}

function Play() {
  const code = useSearchParams().get("code") ?? "";
  const room = useRoom(code);
  const { connection, view } = room;

  if (connection.state === "replaced") return <Ended message={t("conn.replaced")} />;
  if (connection.state === "notFound") return <Ended message={t("conn.notFound")} />;
  if (connection.state === "unknownPlayer") return <Rejoin code={code} onJoined={room.reconnect} />;
  if (!view) return <Notice>{t("conn.connecting")}</Notice>;

  return (
    <>
      {connection.state !== "open" && (
        <div className="sticky top-[env(safe-area-inset-top)] z-10 rounded-xl bg-ink px-4 py-2 text-center text-sm text-paper">
          {t("conn.reconnecting")}
        </div>
      )}
      {view.game === null ? (
        <Lobby view={view} start={() => room.send({ type: "start" })} />
      ) : (
        <Game view={view as RoomView<QuizView>} room={room} />
      )}
    </>
  );
}

function Game({ view, room }: { view: RoomView<QuizView>; room: ReturnType<typeof useRoom> }) {
  const game = view.game;
  if (!game) return null;
  return (
    <>
      {game.spectator && <Notice>{t("room.spectator")}</Notice>}
      <Quiz view={game} you={view.you} deadline={room.deadline} answer={(choice) => room.send({ type: "answer", choice })} />
      {game.phase === "finished" && <StartOrWait view={view} start={() => room.send({ type: "start" })} again />}
    </>
  );
}

function Lobby({ view, start }: { view: RoomView; start: () => void }) {
  const [joinUrl, setJoinUrl] = useState("");
  useEffect(() => setJoinUrl(`${location.origin}/?code=${view.room}`), [view.room]);
  const online = view.members.filter((m) => m.online).length;

  return (
    <>
      <Card className="flex flex-col items-center gap-3 text-center">
        <p className="text-sm font-semibold text-muted">{t("room.code")}</p>
        <p className="text-5xl font-black tracking-[0.2em] tabular-nums" data-testid="room-code">
          {view.room}
        </p>
        {joinUrl && (
          <>
            <QRCodeSVG value={joinUrl} size={176} marginSize={2} className="rounded-lg bg-white" />
            <p className="text-sm text-muted">{t("room.scan")}</p>
          </>
        )}
      </Card>

      <section className="flex flex-col gap-2">
        <h2 className="font-bold">{t("room.members", { online })}</h2>
        <ul className="flex flex-col gap-2" data-testid="members">
          {view.members.map((m) => (
            <li key={m.id} className="flex items-center gap-3 rounded-xl border border-line bg-card px-4 py-3">
              <span className={`size-2.5 rounded-full ${m.online ? "bg-good" : "bg-line"}`} />
              <span className={`min-w-0 flex-1 truncate ${m.online ? "" : "text-muted"}`}>{m.name}</span>
              {m.id === view.you && <Tag>{t("room.you")}</Tag>}
              {m.id === view.owner && <Tag>{t("room.owner")}</Tag>}
              {!m.online && <span className="text-sm text-muted">{t("room.offline")}</span>}
            </li>
          ))}
        </ul>
      </section>

      <StartOrWait view={view} start={start} />
    </>
  );
}

function StartOrWait({ view, start, again = false }: { view: RoomView; start: () => void; again?: boolean }) {
  if (view.canStart) {
    return (
      <Button onClick={start} data-testid="start">
        {again ? t("room.again") : t("room.start")}
      </Button>
    );
  }
  const online = view.members.filter((m) => m.online).length;
  const isOwner = view.you === view.owner;
  return (
    <Notice>{isOwner && online < view.minPlayers ? t("room.needPlayers", { min: view.minPlayers }) : t("room.waitOwner")}</Notice>
  );
}

function Tag({ children }: { children: React.ReactNode }) {
  return <span className="rounded-full bg-accent/15 px-2 py-0.5 text-xs font-bold text-accent">{children}</span>;
}

function Ended({ message }: { message: string }) {
  return (
    <Card className="flex flex-col gap-4 text-center">
      <p className="text-lg" data-testid="ended">
        {message}
      </p>
      <Link href="/" className="font-semibold text-accent">
        {t("room.leave")}
      </Link>
    </Card>
  );
}

/** Rejoin appears when the server no longer knows this phone, for example after a deploy (decision 5). */
function Rejoin({ code, onJoined }: { code: string; onJoined: () => void }) {
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  return (
    <Card>
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          joinRoom(code, name).then(onJoined, (err: unknown) =>
            setError(err instanceof ApiFailure ? err.message : t("error.network")),
          );
        }}
      >
        <p data-testid="rejoin">{t("conn.rejoin")}</p>
        <Field label={t("home.name")} value={name} onChange={(e) => setName(e.target.value)} data-testid="name" />
        <Button type="submit" disabled={!name.trim()} data-testid="join">
          {t("home.join.button")}
        </Button>
        {error && <Notice tone="bad">{error}</Notice>}
      </form>
    </Card>
  );
}
