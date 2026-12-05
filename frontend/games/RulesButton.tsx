"use client";

import { useState } from "react";
import { SecondaryButton } from "@/app/ui";
import { t } from "@/lib/i18n";
import { GAMES, gameTitle } from "./registry";

/** RulesButton opens a game's rules over the room page and closes them again, so nobody leaves the room or misses
 * a view to read them. A game without rules shows nothing. It is a big button like the room's other actions: the
 * small rounded style is the lobby's chosen setting, and players took it for one. */
export function RulesButton({ game }: { game: string }) {
  const [open, setOpen] = useState(false);
  const Rules = GAMES[game]?.Rules;
  if (!Rules) return null;
  return (
    <>
      <SecondaryButton type="button" onClick={() => setOpen(true)} data-testid="rules-open">
        {t("rules.open")}
      </SecondaryButton>
      {open && (
        <div role="dialog" aria-modal="true" aria-label={t("rules.title", { game: gameTitle(game) })} className="fixed inset-0 z-20 overflow-y-auto bg-cream" data-testid="rules-sheet">
          <div className="mx-auto flex max-w-md flex-col gap-5 px-4 pt-[max(1.5rem,env(safe-area-inset-top))] pb-[max(1.5rem,env(safe-area-inset-bottom))]">
            <div className="flex items-center gap-3">
              <h2 className="min-w-0 flex-1 text-2xl font-black">{t("rules.title", { game: gameTitle(game) })}</h2>
              <button type="button" onClick={() => setOpen(false)} className="shrink-0 rounded-full border-[3px] border-ink bg-card px-4 py-1.5 font-bold" data-testid="rules-close">
                {t("rules.close")}
              </button>
            </div>
            <Rules />
            <SecondaryButton onClick={() => setOpen(false)}>{t("rules.close")}</SecondaryButton>
          </div>
        </div>
      )}
    </>
  );
}
