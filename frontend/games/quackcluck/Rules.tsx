"use client";

import { Mascot, SectionLabel } from "@/app/ui";
import { t } from "@/lib/i18n";
import { CROWD_POINTS, PAIR_POINTS } from "./views";

/** QuackCluckRules explains the game in the rulebook's three points. */
export function QuackCluckRules() {
  return (
    <div className="flex flex-col gap-5" data-testid="rules-quackcluck">
      <Mascot pose="pair-talk" width={180} className="self-center" />
      <section className="flex flex-col gap-3">
        <SectionLabel>
          <h2>{t("quackcluck.rules.how")}</h2>
        </SectionLabel>
        <ol className="flex list-decimal flex-col gap-2 pl-6 leading-relaxed" data-testid="rules-points">
          <li>{t("quackcluck.rules.how.fill")}</li>
          <li>{t("quackcluck.rules.how.score", { pair: PAIR_POINTS, crowd: CROWD_POINTS })}</li>
          <li>{t("quackcluck.rules.how.quiet")}</li>
        </ol>
      </section>
    </div>
  );
}
