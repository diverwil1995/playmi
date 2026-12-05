"use client";

import { useEffect, useState } from "react";
import { Button, Mascot, Notice, SectionLabel } from "@/app/ui";
import { ChoiceSettings } from "@/games/ChoiceSettings";
import { RankLine } from "@/games/RankLine";
import { ReadButton } from "@/games/ReadButton";
import type { ScreenProps, SettingsProps } from "@/games/registry";
import { DEFAULT_LANGUAGE, language, t } from "@/lib/i18n";
import { useRemainingMs } from "@/lib/useCountdown";
import { ANSWERS, CHOICES, flagUrl, memoriseMs, type FlagMemoryView, type Settings } from "./views";

/** FlagMemorySettings shows the owner's choices in the lobby. */
export function FlagMemorySettings(props: SettingsProps) {
  const seconds = (s: number) => t("flagmemory.seconds", { s });
  const rows = [
    { key: "flags", label: t("flagmemory.settings.flags"), values: CHOICES.flags, show: (n: number) => t("flagmemory.settings.count", { n }) },
    { key: "showMs", label: t("flagmemory.settings.showEach"), values: CHOICES.showMs, show: (ms: number) => seconds(ms / 1000) },
    { key: "loops", label: t("flagmemory.settings.loops"), values: CHOICES.loops, show: (n: number) => t("flagmemory.settings.times", { n }) },
    { key: "pick", label: t("flagmemory.settings.pick"), values: CHOICES.pick, show: seconds },
    { key: "reveal", label: t("flagmemory.settings.reveal"), values: CHOICES.reveal, show: seconds },
  ];
  return <ChoiceSettings {...props} rows={rows} />;
}

/** FlagMemoryScreen is flag memory as the room page shows it: everything comes from the server's view. */
export function FlagMemoryScreen({ view, you, avatars, deadline, settings, send }: ScreenProps) {
  const v = view as FlagMemoryView;
  const s = settings as Settings;
  // Each phase of each round mounts afresh, so local state such as the selection starts from the view.
  const key = `${v.round}-${v.phase}`;
  if (v.phase === "finished") return <Final view={v} you={you} avatars={avatars} />;
  return (
    <section className="flex flex-1 flex-col gap-4" data-testid={`flagmemory-${v.phase}`}>
      <Header view={v} deadline={deadline} />
      {v.spectator && v.phase !== "reveal" && <Notice>{t("flagmemory.spectating")}</Notice>}
      {v.phase === "prepare" && <Prepare key={key} view={v} deadline={deadline} send={send} />}
      {v.phase === "memorise" && <Memorise view={v} deadline={deadline} settings={s} />}
      {v.phase === "pick" && <Pick key={key} view={v} send={send} />}
      {v.phase === "reveal" && <Reveal view={v} you={you} avatars={avatars} send={send} />}
    </section>
  );
}

function Header({ view, deadline }: { view: FlagMemoryView; deadline: number | null }) {
  const seconds = Math.ceil(useRemainingMs(deadline) / 1000);
  return (
    <div className="flex items-center gap-2.5">
      <span className="ink-text-sm shrink-0 rounded-full border-4 border-ink bg-sun px-3.5 py-1 font-display text-xl font-bold">
        {t("flagmemory.round", { n: view.round })}
      </span>
      <span className="flex-1 font-bold text-muted">{t("flagmemory.remaining", { n: view.remaining })}</span>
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

/** Prepare loads every image of the round, then tells the server, so the countdown starts only once the flags
 * can be shown (decision 3). The server keeps the phase for at least 3 seconds even when the images are cached,
 * and once everyone has loaded, those last seconds count down here. */
function Prepare({ view, deadline, send }: { view: FlagMemoryView; deadline: number | null; send: ScreenProps["send"] }) {
  const remaining = useRemainingMs(deadline);
  const [count, setCount] = useState(0);
  const preload = view.preload;
  // Every view carries a new array; the joined list changes only when the images do.
  const list = preload?.join(",") ?? "";
  useEffect(() => {
    if (!list) return;
    const codes = list.split(",");
    let live = true;
    // A flag that fails to load still counts: the server's maximum wait would end the phase anyway, and the
    // player sees a broken image instead of holding everyone up.
    const load = (code: string) => {
      const img = new Image();
      img.src = flagUrl(code);
      return img.decode().catch(() => undefined).then(() => live && setCount((n) => n + 1));
    };
    Promise.all(codes.map(load)).then(() => live && send({ type: "loaded" }));
    return () => {
      live = false;
    };
  }, [list, send]);
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-2 text-center">
      <Mascot pose="stand" width={150} />
      <p className="font-display text-2xl font-bold">{t("flagmemory.getReady")}</p>
      {view.online > 0 && view.loaded >= view.online ? (
        <p className="ink-text-lg font-display text-7xl font-bold tabular-nums" data-testid="prepare-countdown">
          {Math.max(1, Math.ceil(remaining / 1000))}
        </p>
      ) : (
        <>
          {preload && (
            <div className="flex w-full max-w-xs flex-col gap-1.5" data-testid="preload-progress">
              {/* One element with one background, so no second layer can show through at the rounded edge. */}
              <div
                className="h-5 rounded-full border-[3px] border-ink"
                style={{
                  background: `linear-gradient(to right, var(--color-mint) ${(100 * count) / preload.length}%, var(--color-card) 0)`,
                }}
              />
              <p className="font-bold text-muted tabular-nums">{t("flagmemory.loadingImages", { n: count, total: preload.length })}</p>
            </div>
          )}
          <p className="text-sm font-bold text-muted">{t("flagmemory.loaded", { loaded: view.loaded, online: view.online })}</p>
        </>
      )}
    </div>
  );
}

/** Memorise shows one flag at a time. Which one is worked out from the time left, which every phone gets from
 * the server, so all phones show the same flag without a message for every flag. */
function Memorise({ view, deadline, settings }: { view: FlagMemoryView; deadline: number | null; settings: Settings }) {
  const remaining = useRemainingMs(deadline);
  const flags = view.memorise;
  if (!flags) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-2 text-center">
        <Mascot pose="peek" width={140} />
        <p className="font-bold text-muted">{t("flagmemory.othersMemorise")}</p>
      </div>
    );
  }
  const elapsed = Math.max(0, memoriseMs(settings) - remaining);
  const index = Math.floor(elapsed / settings.showMs) % flags.length;
  const code = flags[index]!;
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-5">
      <p className="font-display text-2xl font-bold">{t("flagmemory.memorise", { n: flags.length })}</p>
      <img
        key={code}
        src={flagUrl(code)}
        alt=""
        data-testid="memorise-flag"
        className="sticker aspect-[4/3] w-full max-w-sm rounded-2xl bg-card object-cover"
      />
      <ol className="flex gap-2" aria-label={t("flagmemory.position", { n: index + 1, total: flags.length })}>
        {flags.map((c, i) => (
          <li key={c} className={`size-3.5 rounded-full border-2 border-ink ${i === index ? "bg-ink" : "bg-card"}`} />
        ))}
      </ol>
    </div>
  );
}

/** Pick lets a player choose ANSWERS of the tiles. The tap shows at once; each change sends the whole selection,
 * so the server always holds the latest and a reload restores it. */
function Pick({ view, send }: { view: FlagMemoryView; send: ScreenProps["send"] }) {
  const [selection, setSelection] = useState<string[]>(view.selection ?? []);
  const locked = view.submitted || view.spectator;
  const toggle = (code: string) => {
    const next = selection.includes(code)
      ? selection.filter((c) => c !== code)
      : selection.length < ANSWERS
        ? [...selection, code]
        : selection;
    if (next === selection) return;
    setSelection(next);
    send({ type: "select", flags: next });
  };
  return (
    <>
      <p className="text-center font-bold">
        {locked && !view.spectator ? t("flagmemory.waiting") : t("flagmemory.pick", { n: ANSWERS })}
      </p>
      <ol className="grid grid-cols-5 gap-1.5" data-testid="tiles">
        {(view.tiles ?? []).map((code, i) => {
          const chosen = selection.includes(code);
          return (
            <li key={code} className="flex">
              <button
                type="button"
                disabled={locked}
                onClick={() => toggle(code)}
                aria-pressed={chosen}
                data-testid={`tile-${i}`}
                className={`relative w-full overflow-hidden rounded-lg border-[3px] transition ${
                  chosen ? "-translate-y-0.5 border-ink shadow-[0_3px_0_var(--color-ink)]" : "border-ink/20"
                } ${locked && !chosen ? "opacity-50" : ""}`}
              >
                <img src={flagUrl(code)} alt="" className="block aspect-[4/3] w-full object-cover" />
                {chosen && (
                  <span className="absolute top-0.5 right-0.5 grid size-5 place-items-center rounded-full border-2 border-ink bg-mint text-xs font-black">
                    {selection.indexOf(code) + 1}
                  </span>
                )}
              </button>
            </li>
          );
        })}
      </ol>
      <div className="mt-auto flex flex-col gap-3">
        <p className="text-center font-bold text-muted tabular-nums" data-testid="done">
          {t("flagmemory.done", { done: view.done, online: view.online })}
        </p>
        {!locked && selection.length === ANSWERS && (
          <Button onClick={() => send({ type: "submit" })} data-testid="submit">
            {t("flagmemory.submit")}
          </Button>
        )}
        {!locked && selection.length < ANSWERS && (
          <p className="text-center font-bold" data-testid="selected-count">
            {t("flagmemory.selected", { n: selection.length, total: ANSWERS })}
          </p>
        )}
      </div>
    </>
  );
}

function Reveal({ view, you, avatars, send }: { view: FlagMemoryView; you: string; avatars: Record<string, string>; send: ScreenProps["send"] }) {
  const out = view.eliminated?.some((p) => p.player === you) ?? false;
  const played = view.yourCorrect !== null;
  const picked = new Set(view.selection ?? []);
  return (
    <>
      {played && (
        <div className={`sticker rounded-[28px] px-4 py-3 text-center ${out ? "bg-pop" : "bg-mint"}`} data-testid="outcome">
          <p className="ink-text-lg font-display text-4xl font-bold">
            {t("flagmemory.yourCorrect", { n: view.yourCorrect ?? 0, total: ANSWERS })}
          </p>
          <p className="mt-1 font-bold">{out ? t("flagmemory.youOut") : t("flagmemory.youStay")}</p>
        </div>
      )}

      <SectionLabel>
        <h3>{t("flagmemory.memorised")}</h3>
      </SectionLabel>
      <ul className="grid grid-cols-2 gap-2" data-testid="memorised">
        {(view.memorised ?? []).map((f) => (
          <li
            key={f.code}
            className={`flex items-center gap-2 rounded-xl border-[3px] border-ink p-1.5 ${f.answer ? "bg-card" : "bg-card opacity-60"}`}
          >
            <img src={flagUrl(f.code)} alt="" className="aspect-[4/3] w-12 shrink-0 rounded border-2 border-ink object-cover" />
            <span className="min-w-0 flex-1">
              <span className="block truncate text-sm font-bold">{f.names[language()] ?? f.names[DEFAULT_LANGUAGE]}</span>
              <span className="block text-xs font-bold text-muted">
                {!f.answer
                  ? t("flagmemory.decoy")
                  : !played
                    ? t("flagmemory.inGrid")
                    : picked.has(f.code)
                      ? t("flagmemory.picked")
                      : t("flagmemory.missed")}
              </span>
            </span>
          </li>
        ))}
      </ul>

      <SectionLabel>
        <h3>{t("flagmemory.ranking")}</h3>
      </SectionLabel>
      <ol className="flex flex-col gap-2" data-testid="ranking">
        {(view.ranking ?? []).map((r) => (
          <RankLine key={r.player} place={r.place} player={r.player} name={r.name} you={you} avatars={avatars}>
            {r.selected ? t("flagmemory.correctCount", { n: r.correct }) : t("flagmemory.noSelection")}
          </RankLine>
        ))}
      </ol>
      <p className="text-center font-bold text-muted" data-testid="eliminated">
        {view.eliminated?.length
          ? t("flagmemory.eliminated", { names: view.eliminated.map((p) => p.name).join(t("flagmemory.nameSeparator")) })
          : t("flagmemory.nobodyOut")}
      </p>
      <ReadButton read={view.read} online={view.online} youRead={view.youRead} canRead={played} send={send} />
    </>
  );
}

function Final({ view, you, avatars }: { view: FlagMemoryView; you: string; avatars: Record<string, string> }) {
  return (
    <section className="flex flex-col gap-5" data-testid="flagmemory-finished">
      <Mascot pose="crown" width={120} className="self-center" />
      <h2 className="ink-text-lg -rotate-2 text-center font-display text-5xl font-bold" style={{ color: "var(--color-sun)" }}>
        {t("flagmemory.final")}
      </h2>
      <ol className="flex flex-col gap-2" data-testid="final">
        {(view.final ?? []).map((r) => (
          <RankLine key={r.player} place={r.place} player={r.player} name={r.name} you={you} avatars={avatars}>
            {r.round === 0 ? t("flagmemory.winner") : t("flagmemory.outIn", { n: r.round })}
          </RankLine>
        ))}
      </ol>
    </section>
  );
}
