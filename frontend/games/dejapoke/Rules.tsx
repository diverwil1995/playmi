"use client";

import { useState } from "react";
import { SectionLabel } from "@/app/ui";
import { t } from "@/lib/i18n";
import { Face, parseCards } from "./cards";
import examples from "./examples.json" with { type: "json" };
import { reasonText } from "./reason";
import type { Card, Category, Reason } from "./views";

// The hands come from examples.json, which a Go test in backend/internal/game/dejapoke plays through the real
// comparison, so the rules can never claim a winner the game would not pick.

type Side = "a" | "b" | "tie";

type Comparison = {
  shared: string;
  a: string;
  b: string;
  hands: [Category, Category];
  winner: Side;
  reason: Reason;
};

const LADDER = examples.ladder as { category: Category; cards: string }[];
const COMPARISONS = examples.comparisons as Comparison[];

/** DejaPokeRules explains the game: how a hand is played, which hand wins, and how the knockout runs. */
export function DejaPokeRules() {
  return (
    <div className="flex flex-col gap-5" data-testid="rules-dejapoke">
      <Section title={t("dejapoke.rules.how")}>
        <ol className="flex list-decimal flex-col gap-2 pl-6 leading-relaxed">
          <li>{t("dejapoke.rules.how.memorise")}</li>
          <li>{t("dejapoke.rules.how.pick")}</li>
          <li>{t("dejapoke.rules.how.compare")}</li>
        </ol>
        <p className="text-sm font-bold text-muted">{t("dejapoke.rules.how.tip")}</p>
      </Section>

      <Section title={t("dejapoke.rules.ladder")}>
        <p className="text-sm font-bold text-muted">{t("dejapoke.rules.ladder.note")}</p>
        <ol className="flex flex-col gap-2" data-testid="ladder">
          {LADDER.map((step) => (
            <li key={step.category} className="flex items-center gap-3 rounded-2xl border-[3px] border-ink bg-card p-2">
              <span className="w-20 shrink-0 font-bold">{t(`dejapoke.category.${step.category}`)}</span>
              <Cards cards={parseCards(step.cards)} />
            </li>
          ))}
        </ol>
      </Section>

      <Section title={t("dejapoke.rules.quiz")}>
        <Quiz />
      </Section>

      <Section title={t("dejapoke.rules.knockout")}>
        <ul className="flex list-disc flex-col gap-2 pl-6 leading-relaxed">
          <li>{t("dejapoke.rules.knockout.pairs")}</li>
          <li>{t("dejapoke.rules.knockout.series")}</li>
          <li>{t("dejapoke.rules.knockout.bye")}</li>
          <li>{t("dejapoke.rules.knockout.tie")}</li>
          <li>{t("dejapoke.rules.knockout.incomplete")}</li>
          <li>{t("dejapoke.rules.knockout.out")}</li>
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

function Cards({ cards }: { cards: Card[] }) {
  return (
    <div className="flex gap-1">
      {cards.map((card) => (
        <div key={`${card.rank}-${card.suit}`} className="w-9">
          <Face card={card} small />
        </div>
      ))}
    </div>
  );
}

/** Quiz asks which of two hands wins, one comparison at a time down the page, and explains each answer in the same
 * words as the reveal. Nothing is sent anywhere: it is practice. */
function Quiz() {
  const [answers, setAnswers] = useState<(Side | null)[]>(() => COMPARISONS.map(() => null));
  const answered = answers.filter((a) => a !== null).length;
  const correct = answers.filter((a, i) => a === COMPARISONS[i]?.winner).length;
  return (
    <>
      <p className="text-sm font-bold text-muted">{t("dejapoke.rules.quiz.note")}</p>
      <ol className="flex flex-col gap-4" data-testid="quiz">
        {COMPARISONS.map((c, i) => (
          <Question
            key={i}
            n={i + 1}
            comparison={c}
            answer={answers[i] ?? null}
            choose={(side) => setAnswers((prev) => prev.map((a, j) => (j === i ? side : a)))}
          />
        ))}
      </ol>
      {answered > 0 && (
        <p className="text-center font-display text-xl font-bold" data-testid="quiz-score">
          {t("dejapoke.rules.quiz.score", { correct, answered, total: COMPARISONS.length })}
        </p>
      )}
    </>
  );
}

function Question({ n, comparison: c, answer, choose }: { n: number; comparison: Comparison; answer: Side | null; choose: (side: Side) => void }) {
  const shown = answer !== null;
  const [winner, loser] = c.winner === "b" ? [c.hands[1], c.hands[0]] : [c.hands[0], c.hands[1]];
  const hands = [
    { side: "a" as const, label: t("dejapoke.rules.quiz.a"), cards: c.a, hand: c.hands[0] },
    { side: "b" as const, label: t("dejapoke.rules.quiz.b"), cards: c.b, hand: c.hands[1] },
  ];
  return (
    <li className="sticker flex flex-col gap-3 rounded-[28px] bg-card p-4" data-testid={`quiz-${n}`}>
      <div className="flex items-center gap-3">
        <span className="font-display text-lg font-bold">{t("dejapoke.rules.quiz.question", { n })}</span>
        <span className="ml-auto text-sm font-bold text-muted">{t("dejapoke.shared")}</span>
        <Cards cards={parseCards(c.shared)} />
      </div>
      {hands.map(({ side, label, cards, hand }) => (
        <div
          key={side}
          className={`flex items-center gap-3 rounded-2xl border-[3px] border-ink p-2 ${
            shown && c.winner === side ? "bg-mint" : shown && c.winner === "tie" ? "bg-sun" : "bg-card"
          }`}
        >
          <span className="grid size-9 shrink-0 place-items-center rounded-full border-[3px] border-ink bg-lilac font-display font-bold">
            {label}
          </span>
          <Cards cards={parseCards(cards)} />
          {shown && <span className="min-w-0 flex-1 truncate text-right font-bold">{t(`dejapoke.category.${hand}`)}</span>}
        </div>
      ))}
      {shown ? (
        <div className="text-center" data-testid={`quiz-${n}-result`}>
          <p className={`font-display text-xl font-bold ${answer === c.winner ? "" : "text-bad"}`}>
            {answer === c.winner ? t("dejapoke.rules.quiz.right") : t("dejapoke.rules.quiz.wrong")}
          </p>
          <p className="font-bold">{reasonText(c.reason, winner, loser)}</p>
        </div>
      ) : (
        <div className="grid grid-cols-3 gap-2">
          {(["a", "b", "tie"] as const).map((side) => (
            <button
              key={side}
              type="button"
              onClick={() => choose(side)}
              className="pressable rounded-full border-[3px] border-ink bg-sun py-2 font-bold"
              data-testid={`quiz-${n}-${side}`}
            >
              {t(`dejapoke.rules.quiz.pick.${side}`)}
            </button>
          ))}
        </div>
      )}
    </li>
  );
}
