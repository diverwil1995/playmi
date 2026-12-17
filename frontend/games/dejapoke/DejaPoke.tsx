"use client";

import { useEffect, useState } from "react";
import { Avatar } from "@/app/avatar";
import { Button, Mascot, Notice, SectionLabel } from "@/app/ui";
import { ChoiceSettings } from "@/games/ChoiceSettings";
import { RankLine } from "@/games/RankLine";
import { ReadButton } from "@/games/ReadButton";
import type { ScreenProps, SettingsProps } from "@/games/registry";
import { t, type MessageKey } from "@/lib/i18n";
import { useTheme } from "@/lib/theme";
import { useRemainingMs } from "@/lib/useCountdown";
import { Back, cardPictures, Face } from "./cards";
import { reasonText } from "./reason";
import { CHOICES, PICKS, letter, type Card, type Category, type DejaPokeView, type Pairing } from "./views";

/** Each series length has its own name, and the typecheck fails when a choice lacks one. */
const BEST_OF: Record<(typeof CHOICES.bestOf)[number], MessageKey> = {
  1: "dejapoke.bestOf.1",
  3: "dejapoke.bestOf.3",
  5: "dejapoke.bestOf.5",
};

/** DejaPokeSettings shows the owner's choices in the lobby. */
export function DejaPokeSettings(props: SettingsProps) {
  const seconds = (s: number) => t("dejapoke.seconds", { s });
  const rows = [
    { key: "bestOf", label: t("dejapoke.settings.bestOf"), values: CHOICES.bestOf, show: (n: number) => t(BEST_OF[n as keyof typeof BEST_OF]) },
    { key: "memorise", label: t("dejapoke.settings.memorise"), values: CHOICES.memorise, show: seconds },
    { key: "pick", label: t("dejapoke.settings.pick"), values: CHOICES.pick, show: seconds },
    { key: "reveal", label: t("dejapoke.settings.reveal"), values: CHOICES.reveal, show: seconds },
  ];
  return <ChoiceSettings {...props} rows={rows} />;
}

/** DejaPokeScreen is Deja Poke as the room page shows it: everything comes from the server's view. */
export function DejaPokeScreen({ view, you, avatars, deadline, send }: ScreenProps) {
  const v = view as DejaPokeView;
  // Fetch the theme's cards while the pairing shows, so they are cached before the first faces appear. A card whose
  // picture is late still shows its rank and suit, so nothing waits for it.
  const theme = useTheme();
  useEffect(() => {
    for (const src of Object.values(cardPictures(theme))) new Image().src = src;
  }, [theme]);
  if (v.phase === "finished") return <Final view={v} you={you} avatars={avatars} />;
  // Each phase of each hand mounts afresh, so local state such as the selection starts from the view.
  const key = `${v.round}-${v.hand}-${v.phase}`;
  return (
    <section className="flex flex-1 flex-col gap-4" data-testid={`dejapoke-${v.phase}`}>
      <Header view={v} deadline={deadline} />
      {v.phase !== "reveal" && v.phase !== "pairing" && <StatusNotice view={v} />}
      {v.phase === "pairing" && <PairingPhase view={v} you={you} avatars={avatars} />}
      {v.phase === "memorise" && <Memorise view={v} />}
      {v.phase === "pick" && <Pick key={key} view={v} send={send} />}
      {v.phase === "reveal" && <Reveal view={v} you={you} send={send} />}
    </section>
  );
}

function Header({ view, deadline }: { view: DejaPokeView; deadline: number | null }) {
  const seconds = Math.ceil(useRemainingMs(deadline) / 1000);
  return (
    <div className="flex items-center gap-2.5">
      <span className="ink-text-sm shrink-0 rounded-full border-4 border-ink bg-sun px-3.5 py-1 font-display text-xl font-bold">
        {t("dejapoke.round", { n: view.round })}
      </span>
      <span className="min-w-0 flex-1 truncate font-bold text-muted">
        {view.hand > 0 ? t("dejapoke.hand", { n: view.hand }) : t("dejapoke.remaining", { n: view.remaining })}
      </span>
      {view.opponent && (
        <span className="shrink-0 rounded-full border-[3px] border-ink bg-card px-3 py-0.5 font-display text-lg font-bold tabular-nums" data-testid="score">
          {view.wins} : {view.losses}
        </span>
      )}
      {deadline !== null && (
        <span
          className="grid size-12 shrink-0 place-items-center rounded-full border-4 border-ink bg-card font-display text-xl font-bold tabular-nums"
          data-testid="seconds"
        >
          {seconds}
        </span>
      )}
    </div>
  );
}

/** StatusNotice tells anyone who is not in the current hand why they only watch. */
function StatusNotice({ view }: { view: DejaPokeView }) {
  if (view.status === "playing") return null;
  const key: MessageKey =
    view.status === "bye" ? "dejapoke.byeYou" : view.status === "waiting" ? "dejapoke.waiting" : "dejapoke.spectating";
  return <Notice>{t(key)}</Notice>;
}

function PairingPhase({ view, you, avatars }: { view: DejaPokeView; you: string; avatars: Record<string, string> }) {
  return (
    <>
      {view.opponent ? (
        <div className="sticker flex flex-col items-center gap-3 rounded-[28px] bg-card px-4 py-5" data-testid="matchup">
          <p className="text-sm font-bold text-muted">{t("dejapoke.yourOpponent")}</p>
          <div className="flex w-full items-center justify-center gap-3">
            <Player id={you} name={t("room.you")} avatars={avatars} />
            <span className="ink-text-sm font-display text-3xl font-bold" style={{ color: "var(--color-pop)" }}>
              {t("dejapoke.vs")}
            </span>
            <Player id={view.opponent.player} name={view.opponent.name} avatars={avatars} />
          </div>
        </div>
      ) : (
        <StatusNotice view={view} />
      )}
      <Pairings view={view} you={you} />
    </>
  );
}

function Player({ id, name, avatars }: { id: string; name: string; avatars: Record<string, string> }) {
  return (
    <span className="flex min-w-0 flex-1 flex-col items-center gap-1">
      <Avatar id={avatars[id] ?? ""} size={48} />
      <span className="w-full truncate text-center font-bold">{name}</span>
    </span>
  );
}

function Memorise({ view }: { view: DejaPokeView }) {
  if (!view.cards) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-2 text-center">
        <Mascot pose="peek" width={140} />
        <p className="font-bold text-muted">{t("dejapoke.othersMemorise")}</p>
      </div>
    );
  }
  return (
    <>
      <p className="text-center font-display text-2xl font-bold">{t("dejapoke.memorise")}</p>
      <Grid data-testid="memorise-cards">
        {view.cards.map((card, i) => (
          <li key={i}>
            <Face card={card} />
          </li>
        ))}
      </Grid>
    </>
  );
}

/** Pick lets a player choose PICKS of the face-down cards. The tap shows at once; each change sends the whole
 * selection, so the server always holds the latest and a reload restores it. */
function Pick({ view, send }: { view: DejaPokeView; send: ScreenProps["send"] }) {
  const [selection, setSelection] = useState<number[]>(view.selection ?? []);
  const playing = view.status === "playing";
  const locked = view.submitted || !playing;
  const toggle = (position: number) => {
    const next = selection.includes(position)
      ? selection.filter((p) => p !== position)
      : selection.length < PICKS
        ? [...selection, position]
        : selection;
    if (next === selection) return;
    setSelection(next);
    send({ type: "select", positions: next });
  };
  return (
    <>
      <Shared cards={view.shared} />
      {playing && (
        <p className="text-center font-bold">{view.submitted ? t("dejapoke.sent") : t("dejapoke.pick", { n: PICKS })}</p>
      )}
      <Grid data-testid="backs">
        {Array.from({ length: 16 }, (_, i) => {
          const chosen = selection.includes(i);
          return (
            <li key={i}>
              <button
                type="button"
                disabled={locked}
                onClick={() => toggle(i)}
                aria-pressed={chosen}
                aria-label={letter(i)}
                data-testid={`back-${i}`}
                className={`relative block w-full transition ${chosen ? "-translate-y-1" : ""} ${locked && !chosen ? "opacity-50" : ""}`}
              >
                <Back label={letter(i)} chosen={chosen} />
                {chosen && <OrderBadge n={selection.indexOf(i) + 1} />}
              </button>
            </li>
          );
        })}
      </Grid>
      {playing && (
        <div className="mt-auto flex flex-col gap-3">
          <p className="text-center font-bold text-muted tabular-nums" data-testid="done">
            {t("dejapoke.done", { done: view.done, online: view.online })}
          </p>
          {!locked && selection.length === PICKS && (
            <Button onClick={() => send({ type: "submit" })} data-testid="submit">
              {t("dejapoke.submit")}
            </Button>
          )}
          {!locked && selection.length < PICKS && (
            <p className="text-center font-bold" data-testid="selected-count">
              {t("dejapoke.selected", { n: selection.length, total: PICKS })}
            </p>
          )}
        </div>
      )}
    </>
  );
}

function Reveal({ view, you, send }: { view: DejaPokeView; you: string; send: ScreenProps["send"] }) {
  const r = view.result;
  const picked = new Set(view.selection ?? []);
  return (
    <>
      {r ? (
        <div
          className={`sticker rounded-[28px] px-4 py-3 text-center ${
            r.outcome === "win" ? "bg-mint" : r.outcome === "loss" ? "bg-pop" : "bg-sun"
          }`}
          data-testid="outcome"
        >
          <p className="ink-text-sm font-display text-2xl font-bold">{t(`dejapoke.outcome.${r.outcome}`)}</p>
          <p className="mt-1 text-sm font-bold" data-testid="reason">
            {r.outcome === "loss" ? reasonText(r.reason, r.theirHand, r.yourHand) : reasonText(r.reason, r.yourHand, r.theirHand)}
          </p>
          {view.series && <p className="mt-1 font-bold">{t(`dejapoke.series.${view.series}`)}</p>}
          {r.byTies && <p className="mt-1 text-sm font-bold">{t("dejapoke.byTies")}</p>}
        </div>
      ) : (
        <StatusNotice view={view} />
      )}
      <Shared cards={view.shared} />
      {r && (
        <div className="flex flex-col gap-2" data-testid="hands">
          <HandLine title={t("dejapoke.yourHand")} cards={r.yourPick} hand={r.yourHand} />
          <HandLine title={t("dejapoke.theirHand", { name: view.opponent?.name ?? "" })} cards={r.theirPick} hand={r.theirHand} />
        </div>
      )}
      <SectionLabel>
        <h3>{t("dejapoke.grid")}</h3>
      </SectionLabel>
      <Grid data-testid="revealed-cards">
        {(view.cards ?? []).map((card, i) => (
          <li key={i} className={`relative transition ${picked.has(i) ? "-translate-y-1" : r ? "opacity-60" : ""}`}>
            <Face card={card} />
            {picked.has(i) && <OrderBadge n={(view.selection ?? []).indexOf(i) + 1} />}
          </li>
        ))}
      </Grid>
      <Pairings view={view} you={you} />
      <ReadButton read={view.read} online={view.online} youRead={view.youRead} canRead={r !== null} send={send} />
    </>
  );
}

function HandLine({ title, cards, hand }: { title: string; cards: Card[] | null; hand: Category | "" }) {
  return (
    <div className="flex items-center gap-3 rounded-2xl border-[3px] border-ink bg-card p-2">
      <div className="flex shrink-0 gap-1">
        {(cards ?? []).map((card, i) => (
          <div key={i} className="w-10">
            <Face card={card} small />
          </div>
        ))}
      </div>
      <div className="min-w-0 flex-1">
        <p className="truncate text-xs font-bold text-muted">{title}</p>
        <p className="font-bold">{hand ? t(`dejapoke.category.${hand}`) : t("dejapoke.noHand")}</p>
      </div>
    </div>
  );
}

function Shared({ cards }: { cards: Card[] | null }) {
  if (!cards) return null;
  return (
    <div className="flex items-center justify-center gap-3" data-testid="shared">
      <span className="text-sm font-bold text-muted">{t("dejapoke.shared")}</span>
      {cards.map((card, i) => (
        <div key={i} className="w-12">
          <Face card={card} small />
        </div>
      ))}
    </div>
  );
}

/** Pairings lists every match of the round, with the categories of the hand just played. */
function Pairings({ view, you }: { view: DejaPokeView; you: string }) {
  if (!view.pairings) return null;
  return (
    <>
      <SectionLabel>
        <h3>{t("dejapoke.pairings")}</h3>
      </SectionLabel>
      <ul className="flex flex-col gap-2" data-testid="pairings">
        {view.pairings.map((p) => (
          <PairingLine key={p.players[0].player} pairing={p} you={you} />
        ))}
      </ul>
      {view.bye && (
        <p className="text-center text-sm font-bold text-muted" data-testid="bye">
          {t("dejapoke.bye", { name: view.bye.name })}
        </p>
      )}
    </>
  );
}

function PairingLine({ pairing, you }: { pairing: Pairing; you: string }) {
  const mine = pairing.players.some((p) => p.player === you);
  return (
    <li className={`grid grid-cols-[1fr_auto_1fr] items-center gap-2 rounded-2xl border-[3px] border-ink px-3 py-1.5 ${mine ? "bg-lilac" : "bg-card"}`}>
      {([0, 1] as const).map((side) => {
        const player = pairing.players[side];
        const lost = pairing.winner !== "" && pairing.winner !== player.player;
        const hand = pairing.hands[side];
        return (
          <span key={side} className={`min-w-0 ${side === 1 ? "order-3 text-right" : ""} ${lost ? "opacity-50" : ""}`}>
            <span className="block truncate font-bold">{player.name}</span>
            {pairing.played && (
              <span className="block truncate text-xs font-bold text-muted">
                {hand ? t(`dejapoke.category.${hand}`) : t("dejapoke.noHand")}
              </span>
            )}
          </span>
        );
      })}
      <span className="order-2 font-display text-lg font-bold tabular-nums">
        {pairing.wins[0]} : {pairing.wins[1]}
      </span>
    </li>
  );
}

function Final({ view, you, avatars }: { view: DejaPokeView; you: string; avatars: Record<string, string> }) {
  return (
    <section className="flex flex-col gap-5" data-testid="dejapoke-finished">
      <Mascot pose="crown" width={120} className="self-center" />
      <h2 className="ink-text-lg -rotate-2 text-center font-display text-5xl font-bold" style={{ color: "var(--color-sun)" }}>
        {t("dejapoke.final")}
      </h2>
      <ol className="flex flex-col gap-2" data-testid="final">
        {(view.final ?? []).map((r) => (
          <RankLine key={r.player} place={r.place} player={r.player} name={r.name} you={you} avatars={avatars}>
            {r.round === 0 ? t("dejapoke.winner") : t("dejapoke.outIn", { n: r.round })}
          </RankLine>
        ))}
      </ol>
    </section>
  );
}

/** Grid lays out the 16 cards 4 by 4, narrow enough that all four rows fit on a phone. */
function Grid({ children, ...props }: { children: React.ReactNode; "data-testid": string }) {
  return (
    <ol className="mx-auto grid w-full max-w-[21rem] grid-cols-4 gap-2" {...props}>
      {children}
    </ol>
  );
}

function OrderBadge({ n }: { n: number }) {
  return (
    <span className="absolute -top-1.5 -right-1.5 grid size-6 place-items-center rounded-full border-2 border-ink bg-mint text-xs font-black">
      {n}
    </span>
  );
}
