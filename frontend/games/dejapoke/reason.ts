import { t } from "@/lib/i18n";
import { RANKS } from "./cards";
import type { Category, Reason } from "./views";

/** reasonText explains a hand in one sentence, from the winner's side: winner and loser are the two hands'
 * categories, "" for a player who picked fewer than 3 cards. The reveal and the rules screen share it, so the
 * rules teach exactly what the reveal says. */
export function reasonText(reason: Reason, winner: Category | "", loser: Category | ""): string {
  switch (reason.kind) {
    case "category":
      return t("dejapoke.reason.category", { winner: categoryName(winner), loser: categoryName(loser) });
    case "rank":
      return t(`dejapoke.reason.${reason.group}`, {
        category: categoryName(winner),
        high: RANKS[reason.high] ?? "",
        low: RANKS[reason.low] ?? "",
      });
    case "tie":
      return t("dejapoke.reason.tie");
    case "incomplete":
      return winner || loser ? t("dejapoke.reason.incomplete") : t("dejapoke.reason.neitherComplete");
  }
}

function categoryName(category: Category | ""): string {
  return category ? t(`dejapoke.category.${category}`) : t("dejapoke.noHand");
}
