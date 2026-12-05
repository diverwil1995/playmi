"use client";

import { useEffect, useState } from "react";
import { Button, SecondaryButton, SectionLabel } from "@/app/ui";
import { t } from "@/lib/i18n";
import { useRemainingMs } from "@/lib/useCountdown";
import examples from "./examples.json" with { type: "json" };
import { flagUrl } from "./views";

// The practice flags come from examples.json, which a Go test in backend/internal/content checks against the real
// flag set, so the practice never shows a flag or a pair of lookalikes that a real round could not.

const MEMORISE = examples.memorise;
const TILES = examples.tiles;
const ANSWERS = MEMORISE.filter((code) => TILES.includes(code));
/** One pass through the flags, 2 seconds each, as in the game. */
const SHOW_EACH_MS = 2000; // the default of a real round
const MEMORISE_MS = MEMORISE.length * SHOW_EACH_MS;

/** FlagMemoryRules explains the game: how a round goes, a small round to practise, and how players are ranked and
 * eliminated. */
export function FlagMemoryRules() {
  return (
    <div className="flex flex-col gap-5" data-testid="rules-flagmemory">
      <Section title={t("flagmemory.rules.how")}>
        <ol className="flex list-decimal flex-col gap-2 pl-6 leading-relaxed">
          <li>{t("flagmemory.rules.how.memorise")}</li>
          <li>{t("flagmemory.rules.how.pick")}</li>
          <li>{t("flagmemory.rules.how.out")}</li>
        </ol>
        <p className="text-sm font-bold text-muted">{t("flagmemory.rules.how.tip")}</p>
      </Section>

      <Section title={t("flagmemory.rules.practice")}>
        <p className="text-sm font-bold text-muted">
          {t("flagmemory.rules.practice.note", { flags: MEMORISE.length, s: MEMORISE_MS / 1000, tiles: TILES.length, answers: ANSWERS.length })}
        </p>
        <Practice />
      </Section>

      <Section title={t("flagmemory.rules.ranking")}>
        <ul className="flex list-disc flex-col gap-2 pl-6 leading-relaxed">
          <li>{t("flagmemory.rules.ranking.order")}</li>
          <li>{t("flagmemory.rules.ranking.half")}</li>
          <li>{t("flagmemory.rules.ranking.tie")}</li>
          <li>{t("flagmemory.rules.ranking.none")}</li>
          <li>{t("flagmemory.rules.ranking.stuck")}</li>
          <li>{t("flagmemory.rules.ranking.out")}</li>
        </ul>
      </Section>
    </div>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section className="flex flex-col gap-3">
      <SectionLabel>
        <h2>{title}</h2>
      </SectionLabel>
      {children}
    </section>
  );
}

type Round = { phase: "memorise"; deadline: number } | { phase: "pick"; tiles: string[] } | { phase: "result"; tiles: string[]; picked: string[] };

/** Practice plays one small round on this phone alone: nothing is sent anywhere. It waits for a tap before the
 * countdown, so reading the rules above does not use up the time. */
function Practice() {
  const [round, setRound] = useState<Round | null>(null);
  const start = () => setRound({ phase: "memorise", deadline: performance.now() + MEMORISE_MS });
  return (
    <div className="sticker flex flex-col gap-3 rounded-[28px] bg-card p-4" data-testid="practice">
      {round === null && (
        <Button onClick={start} data-testid="practice-start">
          {t("flagmemory.rules.practice.start")}
        </Button>
      )}
      {round?.phase === "memorise" && <Memorise deadline={round.deadline} done={() => setRound({ phase: "pick", tiles: shuffle(TILES) })} />}
      {round?.phase === "pick" && <Pick tiles={round.tiles} submit={(picked) => setRound({ phase: "result", tiles: round.tiles, picked })} />}
      {round?.phase === "result" && (
        <>
          <Result picked={round.picked} />
          <SecondaryButton onClick={start} data-testid="practice-again">
            {t("flagmemory.rules.practice.again")}
          </SecondaryButton>
        </>
      )}
    </div>
  );
}

function Memorise({ deadline, done }: { deadline: number; done: () => void }) {
  const remaining = useRemainingMs(deadline);
  useEffect(() => {
    if (remaining === 0) done();
  }, [remaining, done]);
  const index = Math.min(MEMORISE.length - 1, Math.floor((MEMORISE_MS - remaining) / SHOW_EACH_MS));
  const code = MEMORISE[index]!;
  return (
    <div className="flex flex-col items-center gap-3" data-testid="practice-memorise">
      <div className="flex w-full items-center gap-2">
        <p className="flex-1 font-display text-xl font-bold">{t("flagmemory.memorise", { n: MEMORISE.length })}</p>
        <span className="grid size-11 shrink-0 place-items-center rounded-full border-4 border-ink bg-sun font-display text-lg font-bold tabular-nums">
          {Math.ceil(remaining / 1000)}
        </span>
      </div>
      <img key={code} src={flagUrl(code)} alt="" data-testid="practice-flag" className="aspect-[4/3] w-full max-w-xs rounded-2xl border-[3px] border-ink object-cover" />
      <ol className="flex gap-2" aria-label={t("flagmemory.position", { n: index + 1, total: MEMORISE.length })}>
        {MEMORISE.map((c, i) => (
          <li key={c} className={`size-3.5 rounded-full border-2 border-ink ${i === index ? "bg-ink" : "bg-card"}`} />
        ))}
      </ol>
    </div>
  );
}

function Pick({ tiles, submit }: { tiles: string[]; submit: (picked: string[]) => void }) {
  const [selection, setSelection] = useState<string[]>([]);
  const toggle = (code: string) =>
    setSelection((prev) => (prev.includes(code) ? prev.filter((c) => c !== code) : prev.length < ANSWERS.length ? [...prev, code] : prev));
  return (
    <div className="flex flex-col gap-3" data-testid="practice-pick">
      <p className="text-center font-bold">{t("flagmemory.pick", { n: ANSWERS.length })}</p>
      <ol className="grid grid-cols-3 gap-2" data-testid="practice-tiles">
        {tiles.map((code) => {
          const chosen = selection.includes(code);
          return (
            <li key={code} className="flex">
              <button
                type="button"
                onClick={() => toggle(code)}
                aria-pressed={chosen}
                data-flag={code}
                className={`relative w-full overflow-hidden rounded-lg border-[3px] transition ${
                  chosen ? "-translate-y-0.5 border-ink shadow-[0_3px_0_var(--color-ink)]" : "border-ink/20"
                }`}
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
      {selection.length === ANSWERS.length ? (
        <Button onClick={() => submit(selection)} data-testid="practice-submit">
          {t("flagmemory.submit")}
        </Button>
      ) : (
        <p className="text-center font-bold">{t("flagmemory.selected", { n: selection.length, total: ANSWERS.length })}</p>
      )}
    </div>
  );
}

/** Result marks the memorised flags as the game's reveal does, without names, and lists the wrong picks too. */
function Result({ picked }: { picked: string[] }) {
  const correct = picked.filter((code) => ANSWERS.includes(code)).length;
  const wrong = picked.filter((code) => !MEMORISE.includes(code));
  const label = (code: string) =>
    !ANSWERS.includes(code) ? t("flagmemory.decoy") : picked.includes(code) ? t("flagmemory.picked") : t("flagmemory.missed");
  return (
    <div className="flex flex-col gap-3" data-testid="practice-result">
      <p className="text-center font-display text-2xl font-bold" data-testid="practice-score">
        {t("flagmemory.yourCorrect", { n: correct, total: ANSWERS.length })}
      </p>
      <p className="text-sm font-bold text-muted">{t("flagmemory.memorised")}</p>
      <ul className="grid grid-cols-2 gap-2" data-testid="practice-memorised">
        {MEMORISE.map((code) => (
          <Marked key={code} code={code} label={label(code)} faded={!ANSWERS.includes(code)} />
        ))}
      </ul>
      {wrong.length > 0 && (
        <ul className="grid grid-cols-2 gap-2" data-testid="practice-wrong">
          {wrong.map((code) => (
            <Marked key={code} code={code} label={t("flagmemory.rules.practice.wrong")} bad />
          ))}
        </ul>
      )}
    </div>
  );
}

function Marked({ code, label, faded = false, bad = false }: { code: string; label: string; faded?: boolean; bad?: boolean }) {
  return (
    <li className={`flex items-center gap-2 rounded-xl border-[3px] border-ink bg-card p-1.5 ${faded ? "opacity-60" : ""}`}>
      <img src={flagUrl(code)} alt="" className="aspect-[4/3] w-12 shrink-0 rounded border-2 border-ink object-cover" />
      <span className={`min-w-0 flex-1 text-xs font-bold ${bad ? "text-bad" : "text-muted"}`}>{label}</span>
    </li>
  );
}

function shuffle<T>(items: T[]): T[] {
  const out = [...items];
  for (let i = out.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [out[i], out[j]] = [out[j]!, out[i]!];
  }
  return out;
}
