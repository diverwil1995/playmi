"use client";

import { Suspense } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { GAMES, gameTitle } from "@/games/registry";
import { t } from "@/lib/i18n";
import { BackLink, Footer } from "../ui";

// /rules?game=dejapoke shows one game's rules, so a link can be sent to friends before the party; /rules lists
// the games that have them. A query rather than a path, like /play?code=, because the static export has one page
// per path.

export default function RulesPage() {
  return (
    <Suspense>
      <Rules />
    </Suspense>
  );
}

function Rules() {
  const game = useSearchParams().get("game") ?? "";
  const GameRules = GAMES[game]?.Rules;
  if (!GameRules) {
    const games = Object.keys(GAMES).filter((id) => GAMES[id]?.Rules);
    return (
      <>
        <BackLink />
        <h1 className="text-3xl font-black">{t("rules.pageTitle")}</h1>
        <ul className="flex flex-col gap-3" data-testid="rules-games">
          {games.map((id) => (
            <li key={id}>
              <Link href={`/rules?game=${id}`} className="sticker block rounded-[28px] bg-card px-5 py-4 text-xl font-bold" data-testid={`rules-${id}`}>
                {t("rules.title", { game: gameTitle(id) })}
              </Link>
            </li>
          ))}
        </ul>
        <Footer />
      </>
    );
  }
  return (
    <>
      <BackLink href="/rules" />
      <h1 className="text-3xl font-black" data-testid="rules-title">
        {t("rules.title", { game: gameTitle(game) })}
      </h1>
      <GameRules />
      <Footer />
    </>
  );
}
