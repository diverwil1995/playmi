"use client";

import { Avatar } from "@/app/avatar";
import { t } from "@/lib/i18n";
import { useCountdown } from "@/lib/useCountdown";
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

/** Quiz shows one phone's view of the quiz: everything comes from the server's view, nothing is decided here. */
export function Quiz({ view, you, avatars, deadline, answer }: Props) {
  const seconds = useCountdown(deadline);

  if (view.phase === "finished") {
    return (
      <section className="flex flex-col gap-4" data-testid="quiz-finished">
        <h2 className="text-2xl font-black">{t("quiz.final")}</h2>
        <Leaderboard ranks={view.leaderboard ?? []} you={you} avatars={avatars} />
      </section>
    );
  }

  const header = (
    <div className="flex items-center justify-between text-sm font-semibold text-muted">
      <span>{t("quiz.question", { n: view.number, total: view.total })}</span>
      {deadline !== null && (
        <span className="tabular-nums" data-testid="seconds">
          {t("quiz.seconds", { s: seconds })}
        </span>
      )}
    </div>
  );

  if (view.phase === "prepare" || !view.question) {
    return (
      <section className="flex flex-1 flex-col gap-6" data-testid="quiz-prepare">
        {header}
        <div className="flex flex-1 flex-col items-center justify-center gap-2 text-center">
          <p className="text-6xl font-black tabular-nums">{view.number}</p>
          <p className="text-xl text-muted">{t("quiz.getReady")}</p>
        </div>
      </section>
    );
  }

  const revealing = view.phase === "reveal";
  const locked = revealing || view.yourChoice !== null || view.spectator;
  return (
    <section className="flex flex-col gap-5" data-testid={`quiz-${view.phase}`}>
      {header}
      <h2 className="text-2xl leading-snug font-bold">{view.question.text}</h2>
      <ol className="grid gap-3">
        {view.question.options.map((option, i) => {
          const chosen = view.yourChoice === i;
          const isCorrect = revealing && view.correct === i;
          // In the reveal the chosen wrong option stays readable next to the correct one.
          const dimmed = revealing ? !isCorrect && !chosen : locked && !chosen;
          return (
            <li key={i}>
              <button
                type="button"
                disabled={locked}
                onClick={() => answer(i)}
                data-testid={`option-${i}`}
                aria-pressed={chosen}
                className={`flex min-h-16 w-full items-center gap-4 rounded-2xl px-4 py-3 text-left text-lg font-semibold text-white transition ${TONES[i]} ${
                  dimmed ? "opacity-35" : ""
                } ${chosen ? "ring-4 ring-ink ring-offset-2 ring-offset-paper" : ""} active:scale-[0.98]`}
              >
                <span className="grid size-9 shrink-0 place-items-center rounded-full bg-white/25 text-base">
                  {LETTERS[i]}
                </span>
                <span className="min-w-0 flex-1">{option}</span>
                {isCorrect && <Badge>{t("quiz.correctAnswer")}</Badge>}
                {revealing && chosen && !isCorrect && <Badge>{t("quiz.yourAnswer")}</Badge>}
              </button>
            </li>
          );
        })}
      </ol>

      {revealing ? (
        <>
          {!view.spectator && <Outcome view={view} />}
          <h3 className="text-lg font-bold">{t("quiz.leaderboard")}</h3>
          <Leaderboard ranks={view.leaderboard ?? []} you={you} avatars={avatars} />
        </>
      ) : (
        <div className="flex flex-col items-center gap-1 text-center text-muted" data-testid="answered">
          {view.yourChoice !== null && <p className="font-semibold text-ink">{t("quiz.waiting")}</p>}
          <p>{t("quiz.answered", { answered: view.answered, online: view.online })}</p>
        </div>
      )}
    </section>
  );
}

function Badge({ children }: { children: React.ReactNode }) {
  return <span className="shrink-0 rounded-full bg-white px-2.5 py-1 text-sm font-bold text-ink">{children}</span>;
}

function Outcome({ view }: { view: QuizView }) {
  if (view.yourChoice === null) return <p className="text-xl font-bold text-muted">{t("quiz.noAnswer")}</p>;
  if (view.yourChoice === view.correct) {
    return (
      <p className="text-xl font-bold text-good" data-testid="outcome">
        {t("quiz.correct", { points: view.yourPoints ?? 0 })}
      </p>
    );
  }
  return (
    <p className="text-xl font-bold text-bad" data-testid="outcome">
      {t("quiz.wrong")}
    </p>
  );
}

function Leaderboard({ ranks, you, avatars }: { ranks: Rank[]; you: string; avatars: Record<string, string> }) {
  return (
    <ol className="divide-y divide-line overflow-hidden rounded-2xl border border-line bg-card" data-testid="leaderboard">
      {ranks.map((r) => (
        <li
          key={r.player}
          className={`flex items-center gap-3 px-4 py-3 ${r.player === you ? "bg-accent/10 font-bold" : ""}`}
        >
          <span className="w-6 text-right text-muted tabular-nums">{r.place}</span>
          <Avatar id={avatars[r.player] ?? ""} size={28} />
          <span className="min-w-0 flex-1 truncate">{r.name}</span>
          <span className="tabular-nums">{t("quiz.points", { score: r.score })}</span>
        </li>
      ))}
    </ol>
  );
}
