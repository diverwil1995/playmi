"use client";

import { useState } from "react";
import { Avatar } from "@/app/avatar";
import { Mascot, Notice, SectionLabel, Star } from "@/app/ui";
import type { ScreenProps } from "@/games/registry";
import { t } from "@/lib/i18n";
import { useRemainingMs } from "@/lib/useCountdown";
import type { QuizView, Rank } from "./views";

const LETTERS = ["A", "B", "C", "D"];
const TONES = ["bg-option-a", "bg-option-b", "bg-option-c", "bg-option-d"];

type Props = {
  view: QuizView;
  you: string;
  /** Avatar names by player ID, from the room's member list. Players who left fall back to the default. */
  avatars: Record<string, string>;
  deadline: number | null;
  answer: (choice: number) => void;
};

/** QuizScreen is the quiz as the room page shows it. */
export function QuizScreen({ view, you, avatars, deadline, send }: ScreenProps) {
  const quiz = view as QuizView;
  return (
    <>
      {quiz.spectator && <Notice>{t("room.spectator")}</Notice>}
      <Quiz view={quiz} you={you} avatars={avatars} deadline={deadline} answer={(choice) => send({ type: "answer", choice })} />
    </>
  );
}

/** Quiz shows one phone's view of the quiz: everything comes from the server's view, nothing is decided here. */
export function Quiz({ view, you, avatars, deadline, answer }: Props) {
  if (view.phase === "finished") {
    const ranks = view.leaderboard ?? [];
    return (
      <section className="flex flex-col gap-5" data-testid="quiz-finished">
        <h2 className="ink-text-lg -rotate-2 text-center font-display text-5xl font-bold" style={{ color: "var(--color-sun)" }}>
          {t("quiz.final")}
        </h2>
        <Podium ranks={ranks.slice(0, 3)} you={you} avatars={avatars} />
        {ranks.length > 3 && <Leaderboard ranks={ranks.slice(3)} you={you} avatars={avatars} />}
      </section>
    );
  }

  const header = <Header view={view} deadline={deadline} />;

  if (view.phase === "prepare" || !view.question) {
    return (
      <section className="flex flex-1 flex-col gap-6" data-testid="quiz-prepare">
        {header}
        <div className="flex flex-1 flex-col items-center justify-center gap-1 text-center">
          <Mascot pose="stand" width={150} />
          <p className="ink-text-lg font-display text-8xl leading-none font-bold tabular-nums">{view.number}</p>
          <p className="mt-2 font-display text-2xl font-bold text-muted">{t("quiz.getReady")}</p>
        </div>
      </section>
    );
  }

  const revealing = view.phase === "reveal";
  const locked = revealing || view.yourChoice !== null || view.spectator;
  const options = (
    <ol className={`grid grid-cols-2 gap-x-3 ${revealing ? "gap-y-6 pb-2" : "gap-y-3"}`}>
      {view.question.options.map((option, i) => {
        const chosen = view.yourChoice === i;
        const isCorrect = revealing && view.correct === i;
        // In the reveal the chosen wrong option stays readable next to the correct one.
        const dimmed = revealing ? !isCorrect && !chosen : locked && !chosen;
        // Marks sit on the edges, outside the flow, so every option keeps the same size. The player's own pick
        // is the one left undimmed.
        return (
          <li key={i} className="flex">
            <button
              type="button"
              disabled={locked}
              onClick={() => answer(i)}
              data-testid={`option-${i}`}
              aria-pressed={chosen}
              className={`sticker pressable shine flex w-full flex-col items-center justify-center gap-2 rounded-3xl p-3 ${
                revealing ? "min-h-24" : "min-h-32"
              } ${TONES[i]} ${dimmed ? "opacity-40" : ""} ${chosen && !revealing ? "translate-y-1 shadow-[0_2px_0_var(--color-ink)]" : ""}`}
            >
              <span className="grid size-10 shrink-0 place-items-center rounded-full border-4 border-ink bg-card font-display text-xl font-bold text-ink">
                {LETTERS[i]}
              </span>
              <span className="ink-text-sm text-xl leading-tight font-black break-words">{option}</span>
              {isCorrect && <Stamp good label={t("quiz.correctAnswer")} />}
              {revealing && chosen && !isCorrect && <Stamp good={false} label={t("quiz.wrong")} />}
              {revealing && view.counts && (
                <span
                  className="absolute -bottom-3.5 left-1/2 -translate-x-1/2 rounded-full border-[3px] border-ink bg-card px-2.5 text-sm font-bold whitespace-nowrap text-ink"
                  data-testid={`count-${i}`}
                >
                  {t("quiz.count", { n: view.counts[i] ?? 0 })}
                </span>
              )}
            </button>
          </li>
        );
      })}
    </ol>
  );

  if (revealing) {
    return (
      <section className="flex flex-col gap-4" data-testid="quiz-reveal">
        {header}
        {!view.spectator && <Outcome view={view} you={you} />}
        {options}
        <SectionLabel>
          <h3>{t("quiz.leaderboard")}</h3>
        </SectionLabel>
        <Leaderboard ranks={view.leaderboard ?? []} you={you} avatars={avatars} />
      </section>
    );
  }

  return (
    <section className="flex flex-1 flex-col gap-4" data-testid="quiz-answer">
      {header}
      <div className="sticker relative mt-24 rounded-[28px] bg-card px-5 pt-7 pb-6 text-center">
        <Mascot pose="peek" width={132} className="absolute -top-[100px] left-1/2 -translate-x-1/2" />
        <h2 className="text-2xl leading-snug font-black">{view.question.text}</h2>
      </div>
      <div className="mt-auto flex flex-col items-center gap-0.5 text-center font-bold text-muted" data-testid="answered">
        {view.yourChoice !== null && <p className="text-ink">{t("quiz.waiting")}</p>}
        <p>{t("quiz.answered", { answered: view.answered, online: view.online })}</p>
      </div>
      {options}
    </section>
  );
}

/** Header shows the question number and, while a deadline runs, a shrinking bar and the seconds left. */
function Header({ view, deadline }: { view: QuizView; deadline: number | null }) {
  const remaining = useRemainingMs(deadline);
  // The bar is measured against the time left when this phase first arrived; the view does not carry the full
  // length, and a phone that reconnects mid-question simply starts from a full bar.
  const key = `${view.number}-${view.phase}`;
  const [span, setSpan] = useState({ key: "", total: 1 });
  // Measured from the clock, not from `remaining`, which may lag by one tick; read once per phase.
  // oxlint-disable-next-line react/purity
  if (deadline !== null && span.key !== key) setSpan({ key, total: Math.max(deadline - performance.now(), 1) });
  const fraction = deadline === null ? 0 : Math.min(1, remaining / span.total);

  return (
    <div className="flex items-center gap-2.5">
      <span className="ink-text-sm shrink-0 rounded-full border-4 border-ink bg-sun px-3.5 py-1 font-display text-xl font-bold">
        {t("quiz.question", { n: view.number, total: view.total })}
      </span>
      {deadline !== null ? (
        <>
          {/* One element and one painted background: a fill drawn as a separate layer over a white track leaves a
              white seam at the rounded edge whenever the bar lands on a fractional pixel. */}
          <div
            className="h-6 flex-1 rounded-full border-4 border-ink"
            data-testid="timer-bar"
            style={
              {
                "--fill": `${fraction * 100}%`,
                background: "linear-gradient(to right, var(--color-mint) var(--fill), var(--color-card) var(--fill))",
                transition: "--fill 200ms linear",
              } as React.CSSProperties
            }
          />
          <span
            className="grid size-12 shrink-0 place-items-center rounded-full border-4 border-ink bg-card font-display text-xl font-bold tabular-nums"
            aria-label={t("quiz.seconds", { s: Math.ceil(remaining / 1000) })}
            data-testid="seconds"
          >
            {Math.ceil(remaining / 1000)}
          </span>
        </>
      ) : (
        <span className="flex-1" />
      )}
    </div>
  );
}

/** Stamp is the round mark pressed onto an option's corner in the reveal: a tick for right, a cross for wrong. */
function Stamp({ good, label }: { good: boolean; label: string }) {
  return (
    <span
      role="img"
      aria-label={label}
      data-testid={good ? "stamp-correct" : "stamp-wrong"}
      className={`animate-stamp absolute -top-3 -right-2 grid size-14 place-items-center rounded-full border-4 border-ink shadow-[0_3px_0_var(--color-ink)] ${
        good ? "bg-mint" : "bg-bad"
      }`}
    >
      <svg viewBox="0 0 24 24" className="size-8" aria-hidden="true">
        {good ? (
          <path d="M5 12.5 L10 17.5 L19 7" fill="none" stroke="#ffffff" strokeWidth="4" strokeLinecap="round" strokeLinejoin="round" />
        ) : (
          <path d="M6.5 6.5 L17.5 17.5 M17.5 6.5 L6.5 17.5" fill="none" stroke="#ffffff" strokeWidth="4" strokeLinecap="round" />
        )}
      </svg>
    </span>
  );
}

/** Outcome is the result card of the reveal: the verdict and the duck, the points with the streak, and how far
 * the player is from the one ranked above. */
function Outcome({ view, you }: { view: QuizView; you: string }) {
  const place = view.leaderboard?.find((r) => r.player === you)?.place;
  const streak = view.streak ?? 0;
  const result = view.yourChoice === null ? "none" : view.yourChoice === view.correct ? "correct" : "wrong";
  const band = { correct: "bg-mint", wrong: "bg-pop", none: "bg-lilac-deep" }[result];
  const title = { correct: t("quiz.correct"), wrong: t("quiz.wrong"), none: t("quiz.noAnswer") }[result];
  return (
    <div className="sticker relative mt-16 rounded-[28px] bg-card" data-testid="outcome">
      <Mascot
        pose={result === "correct" ? "cheer" : "dizzy"}
        width={result === "correct" ? 112 : 124}
        className="absolute -top-[76px] -left-2 z-10"
      />
      <div className={`rounded-t-[24px] border-b-4 border-ink py-3 pr-4 pl-28 ${band}`}>
        <p className="ink-text-lg -rotate-3 font-display text-4xl font-bold">{title}</p>
      </div>
      <div className="flex flex-col gap-1 px-4 pt-3 pb-4">
        <SectionLabel>{t("quiz.pointsLabel")}</SectionLabel>
        <div className="flex items-center justify-center gap-3">
          <p className="ink-text-lg font-display text-5xl font-bold" style={{ color: "var(--color-sun)" }}>
            {t("quiz.gain", { points: view.yourPoints ?? 0 })}
          </p>
          {streak >= 2 && (
            <span
              className="ink-text-sm flex items-center gap-1 rounded-full border-[3px] border-ink bg-pop py-0.5 pr-3 pl-1.5 font-display font-bold"
              data-testid="streak"
            >
              <Star className="size-5" />
              {t("quiz.streak", { n: streak })}
            </span>
          )}
        </div>
        {place !== undefined && (
          <>
            <SectionLabel>{t("quiz.rankLabel")}</SectionLabel>
            <div className="flex items-center gap-2.5">
              <span className="ink-text shrink-0 rounded-full border-4 border-ink bg-grape px-4 py-0.5 font-display text-3xl font-bold">
                #{place}
              </span>
              <p className="min-w-0 flex-1 font-bold" data-testid="ahead">
                {view.ahead
                  ? t("quiz.ahead", { place: view.ahead.place, name: view.ahead.name, gap: view.ahead.gap })
                  : t("quiz.leading")}
              </p>
            </div>
          </>
        )}
      </div>
    </div>
  );
}

function Leaderboard({ ranks, you, avatars }: { ranks: Rank[]; you: string; avatars: Record<string, string> }) {
  return (
    <ol className="flex flex-col gap-2" data-testid="leaderboard">
      {ranks.map((r) => (
        <li
          key={r.player}
          className={`flex items-center gap-3 rounded-full border-[3px] border-ink py-1 pr-4 pl-1 ${
            r.player === you ? "bg-lilac" : "bg-card"
          }`}
        >
          <span className="ink-text-sm grid size-9 shrink-0 place-items-center rounded-full border-[3px] border-ink bg-grape font-display text-lg font-bold">
            {r.place}
          </span>
          <Avatar id={avatars[r.player] ?? ""} size={28} />
          <span className="min-w-0 flex-1 truncate font-bold">{r.name}</span>
          <span className="font-display font-bold tabular-nums">{t("quiz.points", { score: r.score })}</span>
        </li>
      ))}
    </ol>
  );
}

const STEPS = [
  { height: "h-44", fill: "bg-sun", text: "text-6xl" },
  { height: "h-32", fill: "bg-silver", text: "text-5xl" },
  { height: "h-24", fill: "bg-bronze", text: "text-5xl" },
];

/** Podium stands the top three side by side, first in the middle, with the crowned duck on top. */
function Podium({ ranks, you, avatars }: { ranks: Rank[]; you: string; avatars: Record<string, string> }) {
  // Second, first, third from left to right; with fewer players the missing steps are left out.
  const order = [1, 0, 2].filter((i) => i < ranks.length);
  return (
    <ol className="flex items-end justify-center gap-2.5" data-testid="podium">
      {order.map((i) => {
        const r = ranks[i]!;
        const step = STEPS[i]!;
        return (
          <li key={r.player} className="flex flex-1 flex-col items-center gap-1">
            {i === 0 && <Mascot pose="crown" width={104} />}
            <Avatar id={avatars[r.player] ?? ""} size={34} />
            <span className={`w-full truncate text-center font-black ${r.player === you ? "text-grape" : ""}`}>{r.name}</span>
            <div
              className={`sticker shine flex w-full flex-col items-center gap-1 rounded-t-3xl rounded-b-xl pt-3 ${step.height} ${step.fill}`}
            >
              <span className={`ink-text-lg font-display leading-none font-bold ${step.text}`}>{r.place}</span>
              <span className="font-display font-bold tabular-nums">{t("quiz.points", { score: r.score })}</span>
            </div>
          </li>
        );
      })}
    </ol>
  );
}
