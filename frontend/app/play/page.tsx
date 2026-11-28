"use client";

import { Suspense, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { QRCodeSVG } from "qrcode.react";
import { Quiz } from "@/games/quiz/Quiz";
import type { QuizView } from "@/games/quiz/views";
import { ApiFailure, joinRoom } from "@/lib/api";
import { t } from "@/lib/i18n";
import { loadProfile, saveProfile } from "@/lib/profile";
import { useRoom, type Room } from "@/lib/useRoom";
import type { RoomView } from "@/lib/views";
import { AVATARS, Avatar, DEFAULT_AVATAR, avatarLabel } from "../avatar";
import { Button, Card, ConfirmButton, Field, Footer, Notice, SecondaryButton } from "../ui";

export default function PlayPage() {
  return (
    <Suspense>
      <Play />
    </Suspense>
  );
}

function Play() {
  const router = useRouter();
  const code = useSearchParams().get("code") ?? "";
  const room = useRoom(code);
  const { connection, view } = room;

  useEffect(() => {
    if (connection.state === "left") router.replace("/");
  }, [connection.state, router]);

  switch (connection.state) {
    case "replaced":
      return <Ended message={t("conn.replaced")} />;
    case "notFound":
      return <Ended message={t("conn.notFound")} />;
    case "removed":
      return <Ended message={t("conn.removed")} />;
    case "closed":
      return <Ended message={t("conn.closed")} />;
    case "left":
      return null;
    case "unknownPlayer":
      return <JoinForm code={code} onJoined={room.reconnect} />;
  }
  if (!view) return <Notice>{t("conn.connecting")}</Notice>;

  return (
    <>
      {connection.state !== "open" && (
        <div className="sticky top-[env(safe-area-inset-top)] z-10 rounded-xl bg-ink px-4 py-2 text-center text-sm text-paper">
          {t("conn.reconnecting")}
        </div>
      )}
      {view.game === null ? <Lobby view={view} room={room} /> : <Game view={view as RoomView<QuizView>} room={room} />}
    </>
  );
}

/** JoinForm appears when this phone is not a member yet: after scanning the QR code, typing the room code, or
 * when the server no longer knows it, for example after a deploy (decision 5). */
function JoinForm({ code, onJoined }: { code: string; onJoined: () => void }) {
  const [name, setName] = useState("");
  const [avatar, setAvatar] = useState(DEFAULT_AVATAR);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const saved = loadProfile();
    if (saved) {
      setName(saved.name);
      if (AVATARS.includes(saved.avatar)) setAvatar(saved.avatar);
    }
  }, []);

  return (
    <>
      <Card>
        <form
          className="flex flex-col gap-5"
          onSubmit={(e) => {
            e.preventDefault();
            setBusy(true);
            setError("");
            joinRoom(code, name, avatar).then(
              () => {
                saveProfile({ name: name.trim(), avatar });
                onJoined();
              },
              (err: unknown) => {
                setError(err instanceof ApiFailure ? err.message : t("error.network"));
                setBusy(false);
              },
            );
          }}
        >
          <h1 className="text-2xl font-black" data-testid="join-title">
            {t("join.title", { code })}
          </h1>
          <Field
            label={t("join.name")}
            placeholder={t("join.name.placeholder")}
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={24}
            autoComplete="nickname"
            data-testid="name"
          />
          <fieldset className="flex flex-col gap-2">
            <legend className="mb-1.5 text-sm font-medium text-muted">{t("join.avatar")}</legend>
            <div className="grid grid-cols-4 gap-3">
              {AVATARS.map((id) => (
                <button
                  key={id}
                  type="button"
                  onClick={() => setAvatar(id)}
                  aria-pressed={avatar === id}
                  aria-label={avatarLabel(id)}
                  data-testid={`avatar-${id}`}
                  className={`grid aspect-square place-items-center rounded-2xl border-2 transition ${
                    avatar === id ? "border-accent bg-accent/10" : "border-transparent"
                  }`}
                >
                  <Avatar id={id} size={48} />
                </button>
              ))}
            </div>
          </fieldset>
          <Button type="submit" disabled={busy || !name.trim()} data-testid="join">
            {t("join.button")}
          </Button>
          {error && <Notice tone="bad">{error}</Notice>}
        </form>
      </Card>
      <Footer />
    </>
  );
}

function Game({ view, room }: { view: RoomView<QuizView>; room: Room }) {
  const game = view.game;
  if (!game) return null;
  const avatars = Object.fromEntries(view.members.map((m) => [m.id, m.avatar]));
  const isOwner = view.you === view.owner;
  return (
    <>
      {game.spectator && <Notice>{t("room.spectator")}</Notice>}
      <Quiz
        view={game}
        you={view.you}
        avatars={avatars}
        deadline={room.deadline}
        answer={(choice) => room.send({ type: "answer", choice })}
      />
      {game.phase === "finished" && (
        <div className="flex flex-col gap-3">
          {view.canStart && (
            <Button onClick={() => room.send({ type: "start" })} data-testid="start">
              {t("room.again")}
            </Button>
          )}
          {isOwner && (
            <SecondaryButton onClick={() => room.send({ type: "lobby" })} data-testid="lobby">
              {t("room.backToLobby")}
            </SecondaryButton>
          )}
          {!isOwner && <Notice>{t("room.waitOwner")}</Notice>}
        </div>
      )}
      <RoomActions view={view} room={room} />
    </>
  );
}

function Lobby({ view, room }: { view: RoomView; room: Room }) {
  const [joinUrl, setJoinUrl] = useState("");
  const [localOnly, setLocalOnly] = useState(false);
  useEffect(() => {
    setJoinUrl(`${location.origin}/play?code=${view.room}`);
    // localhost in a QR code means the scanning phone itself, so the code cannot work.
    setLocalOnly(["localhost", "127.0.0.1", "[::1]"].includes(location.hostname));
  }, [view.room]);
  const online = view.members.filter((m) => m.online).length;
  const isOwner = view.you === view.owner;

  return (
    <>
      <Card className="flex flex-col items-center gap-3 text-center">
        <p className="text-sm font-semibold text-muted">{t("room.code")}</p>
        <p className="text-5xl font-black tracking-[0.2em] tabular-nums" data-testid="room-code">
          {view.room}
        </p>
        {joinUrl && (
          <>
            <QRCodeSVG value={joinUrl} size={176} marginSize={2} className="rounded-lg bg-white" data-testid="qr" />
            <p className="text-sm text-muted">{t("room.scan")}</p>
            {localOnly && (
              <p className="text-sm text-bad" data-testid="localhost-warning">
                {t("room.scanLocalhost")}
              </p>
            )}
          </>
        )}
      </Card>

      <section className="flex flex-col gap-2">
        <h2 className="font-bold">{t("room.members", { online })}</h2>
        <ul className="flex flex-col gap-2" data-testid="members">
          {view.members.map((m) => (
            <li key={m.id} className="flex items-center gap-3 rounded-xl border border-line bg-card px-3 py-2.5">
              <span className={m.online ? "" : "opacity-40"}>
                <Avatar id={m.avatar} />
              </span>
              <span className={`min-w-0 flex-1 truncate ${m.online ? "" : "text-muted"}`}>{m.name}</span>
              {m.id === view.you && <Tag>{t("room.you")}</Tag>}
              {m.id === view.owner && <Tag>{t("room.owner")}</Tag>}
              {!m.online && <span className="text-sm text-muted">{t("room.offline")}</span>}
              {isOwner && m.id !== view.you && (
                <ConfirmButton small onConfirm={() => room.send({ type: "kick", player: m.id })} data-testid={`kick-${m.name}`}>
                  {t("room.kick")}
                </ConfirmButton>
              )}
            </li>
          ))}
        </ul>
      </section>

      {view.canStart ? (
        <Button onClick={() => room.send({ type: "start" })} data-testid="start">
          {t("room.start")}
        </Button>
      ) : (
        <Notice>
          {isOwner && online < view.minPlayers ? t("room.needPlayers", { min: view.minPlayers }) : t("room.waitOwner")}
        </Notice>
      )}
      <RoomActions view={view} room={room} />
      <Footer />
    </>
  );
}

/** RoomActions lets anyone leave and the owner close the room. Both ask for a second tap. */
function RoomActions({ view, room }: { view: RoomView; room: Room }) {
  return (
    <div className="mt-4 flex gap-3 border-t border-line pt-4">
      <ConfirmButton onConfirm={() => room.send({ type: "leave" })} data-testid="leave">
        {t("room.leaveRoom")}
      </ConfirmButton>
      {view.you === view.owner && (
        <ConfirmButton onConfirm={() => room.send({ type: "close" })} data-testid="close-room">
          {t("room.closeRoom")}
        </ConfirmButton>
      )}
    </div>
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
