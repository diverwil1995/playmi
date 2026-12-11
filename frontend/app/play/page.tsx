"use client";

import { Suspense, useEffect, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { QRCodeSVG } from "qrcode.react";
import { GAMES, gameTitle } from "@/games/registry";
import { RulesButton } from "@/games/RulesButton";
import { ApiFailure, joinRoom } from "@/lib/api";
import { t } from "@/lib/i18n";
import { loadProfile, saveProfile } from "@/lib/profile";
import { useRoom, type Room } from "@/lib/useRoom";
import type { RoomView } from "@/lib/views";
import { AVATARS, Avatar, DEFAULT_AVATAR, avatarLabel } from "../avatar";
import { Button, ButtonLink, Card, ConfirmButton, Field, Footer, Logo, Mascot, Notice, SecondaryButton, SectionLabel } from "../ui";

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
        <div className="sticky top-[env(safe-area-inset-top)] z-10 rounded-full border-4 border-ink bg-sun px-4 py-2 text-center text-sm font-bold text-ink">
          {t("conn.reconnecting")}
        </div>
      )}
      {view.game === null ? <Lobby view={view} room={room} /> : <Game view={view} room={room} />}
    </>
  );
}

/** JoinForm appears when this phone is not a member yet: after scanning the QR code, typing the room code, or
 * when the server no longer knows it, for example after a deploy (decision 5). */
function JoinForm({ code, onJoined }: { code: string; onJoined: () => void }) {
  // Read during render: this form appears only after the server answered, never in the static export's HTML.
  const [saved] = useState(loadProfile);
  const [name, setName] = useState(saved?.name ?? "");
  const [avatar, setAvatar] = useState(saved && AVATARS.includes(saved.avatar) ? saved.avatar : DEFAULT_AVATAR);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  return (
    <>
      <Mascot pose="wave" width={128} className="-mb-8 self-center" />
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
          <h1 className="text-center text-2xl font-black" data-testid="join-title">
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
            <legend className="mb-1.5 text-sm font-bold text-muted">{t("join.avatar")}</legend>
            <div className="grid grid-cols-4 gap-3">
              {AVATARS.map((id) => (
                <button
                  key={id}
                  type="button"
                  onClick={() => setAvatar(id)}
                  aria-pressed={avatar === id}
                  aria-label={avatarLabel(id)}
                  data-testid={`avatar-${id}`}
                  className={`grid aspect-square place-items-center rounded-2xl border-4 transition ${
                    avatar === id ? "-translate-y-0.5 border-ink bg-lilac shadow-[0_4px_0_var(--color-ink)]" : "border-transparent"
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

function Game({ view, room }: { view: RoomView; room: Room }) {
  const avatars = Object.fromEntries(view.members.map((m) => [m.id, m.avatar]));
  const isOwner = view.you === view.owner;
  const Screen = GAMES[view.setup.game]?.Screen;
  return (
    <>
      {Screen ? (
        <Screen
          view={view.game}
          you={view.you}
          avatars={avatars}
          deadline={room.deadline}
          settings={view.setup.settings}
          send={room.send}
        />
      ) : (
        <Notice tone="bad">{t("room.unknownGame")}</Notice>
      )}
      {view.finished && (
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
          <RulesButton game={view.setup.game} />
        </div>
      )}
      <RoomActions view={view} room={room} />
    </>
  );
}

function Lobby({ view, room }: { view: RoomView; room: Room }) {
  // The lobby needs a view from the server, so it never renders in the static export and may read location.
  const joinUrl = `${location.origin}/play?code=${view.room}`;
  // localhost in a QR code means the scanning phone itself, so the code cannot work.
  const localOnly = ["localhost", "127.0.0.1", "[::1]"].includes(location.hostname);
  const online = view.members.filter((m) => m.online).length;
  const isOwner = view.you === view.owner;

  return (
    <>
      <header className="flex flex-col items-center">
        <Mascot pose="wave" width={120} />
        <Logo />
      </header>

      <Card className="flex flex-col items-center gap-3 text-center">
        <div className="flex items-baseline gap-3">
          <span className="text-sm font-bold tracking-wider text-muted">{t("room.code")}</span>
          <span className="font-display text-5xl font-bold tracking-[0.15em] tabular-nums" data-testid="room-code">
            {view.room}
          </span>
        </div>
        <QRCodeSVG
          value={joinUrl}
          size={168}
          marginSize={2}
          fgColor="#24133f"
          className="rounded-2xl border-4 border-ink bg-white"
          data-testid="qr"
        />
        <p className="text-sm font-bold text-muted">{t("room.scan")}</p>
        {localOnly && (
          <p className="text-sm font-bold text-bad" data-testid="localhost-warning">
            {t("room.scanLocalhost")}
          </p>
        )}
      </Card>

      <Card className="flex flex-col gap-3">
        <SectionLabel>
          <h2>{t("room.members", { online })}</h2>
        </SectionLabel>
        <ul className="flex flex-col gap-2" data-testid="members">
          {view.members.map((m) => (
            <li
              key={m.id}
              className={`flex items-center gap-2.5 rounded-full border-[3px] border-ink py-1 pr-2 pl-1 ${
                m.id === view.you ? "bg-lilac" : "bg-card"
              }`}
            >
              <span className={m.online ? "" : "opacity-40"}>
                <Avatar id={m.avatar} />
              </span>
              <span className={`min-w-0 flex-1 truncate font-bold ${m.online ? "" : "text-muted"}`}>{m.name}</span>
              {m.id === view.you && <Tag>{t("room.you")}</Tag>}
              {m.id === view.owner && <Tag tone="owner">{t("room.owner")}</Tag>}
              {!m.online && <span className="text-sm font-bold text-muted">{t("room.offline")}</span>}
              {isOwner && m.id !== view.you && (
                <ConfirmButton small onConfirm={() => room.send({ type: "kick", player: m.id })} data-testid={`kick-${m.name}`}>
                  {t("room.kick")}
                </ConfirmButton>
              )}
            </li>
          ))}
        </ul>
      </Card>

      <GamePicker view={view} room={room} />

      {view.canStart ? (
        <Button onClick={() => room.send({ type: "start" })} data-testid="start">
          {t("room.start")}
        </Button>
      ) : (
        <Notice>
          {!isOwner
            ? t("room.waitOwner")
            : online < view.minPlayers
              ? t("room.needPlayers", { min: view.minPlayers })
              : online > view.maxPlayers
                ? t("room.tooManyPlayers", { max: view.maxPlayers })
                : t("room.waitOwner")}
        </Notice>
      )}
      <RoomActions view={view} room={room} />
      <Footer />
    </>
  );
}

/** GamePicker shows everyone which game comes next and its settings; the owner picks the game when there is more
 * than one, and changes the settings. Picking a game starts from its default settings. */
function GamePicker({ view, room }: { view: RoomView; room: Room }) {
  const isOwner = view.you === view.owner;
  const canPick = isOwner && view.games.length > 1;
  const Settings = GAMES[view.setup.game]?.Settings;
  return (
    <Card className="flex flex-col gap-3">
      <SectionLabel>
        <h2>{t("room.game")}</h2>
      </SectionLabel>
      {canPick ? (
        <div className="grid grid-cols-2 gap-3" data-testid="games">
          {view.games.map((id) => (
            <button
              key={id}
              type="button"
              onClick={() => room.send({ type: "setup", game: id })}
              aria-pressed={view.setup.game === id}
              data-testid={`game-${id}`}
              className={`rounded-2xl border-4 px-3 py-3 font-bold transition ${
                view.setup.game === id ? "border-ink bg-lilac shadow-[0_4px_0_var(--color-ink)]" : "border-ink/30 bg-card"
              }`}
            >
              {gameTitle(id)}
            </button>
          ))}
        </div>
      ) : (
        <p className="text-center text-lg font-bold" data-testid="selected-game">
          {gameTitle(view.setup.game)}
        </p>
      )}
      {Settings && (
        <Settings
          settings={view.setup.settings}
          canChange={isOwner}
          change={(settings) => room.send({ type: "setup", game: view.setup.game, settings })}
        />
      )}
      <RulesButton game={view.setup.game} />
    </Card>
  );
}

/** RoomActions lets anyone leave and the owner close the room. Both ask for a second tap. */
function RoomActions({ view, room }: { view: RoomView; room: Room }) {
  return (
    <div className="mt-2 flex gap-3">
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

function Tag({ children, tone = "you" }: { children: React.ReactNode; tone?: "you" | "owner" }) {
  return (
    <span
      className={`shrink-0 rounded-full border-2 border-ink px-2 py-0.5 text-xs font-bold ${
        tone === "owner" ? "bg-sun text-ink" : "bg-grape text-white"
      }`}
    >
      {children}
    </span>
  );
}

function Ended({ message }: { message: string }) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-2">
      <Mascot pose="dizzy" width={160} />
      <Card className="flex w-full flex-col gap-4 text-center">
        <p className="text-lg font-bold" data-testid="ended">
          {message}
        </p>
        <ButtonLink href="/" data-testid="home">
          {t("room.leave")}
        </ButtonLink>
      </Card>
    </div>
  );
}
