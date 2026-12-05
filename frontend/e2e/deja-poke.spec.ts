import { expect, test } from "@playwright/test";
import { t } from "../lib/i18n";
import { expectFitsScreen, newPhone, twoPhonesInARoom } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/deja-poke.md.

test("two phones play a hand of Deja Poke", { tag: ["@D1", "@D2", "@D3", "@D4", "@D5", "@D6", "@D8", "@D9", "@D10", "@D11"] }, async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await alice.getByTestId("game-dejapoke").click();
  await expect(bob.getByTestId("selected-game")).toHaveText(t("game.dejapoke"));
  await alice.getByTestId("setting-bestOf-1").click();
  await alice.getByTestId("setting-memorise-20").click();
  await expect(bob.getByTestId("setting-bestOf-1")).toBeVisible();
  await expect(bob.getByTestId("setting-bestOf-3")).toHaveCount(0);
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("poke-1-lobby.png"), fullPage: true });

  // The rules open over the lobby and close back to it, without leaving the room.
  await bob.getByTestId("rules-open").click();
  await expect(bob.getByTestId("rules-sheet")).toBeVisible();
  await expect(bob.getByTestId("ladder").getByRole("listitem")).toHaveCount(9);
  await expectFitsScreen(bob);
  await bob.screenshot({ path: info.outputPath("poke-1-rules.png"), fullPage: true });
  await bob.getByTestId("rules-close").click();
  await expect(bob.getByTestId("rules-sheet")).toHaveCount(0);
  await expect(bob.getByTestId("selected-game")).toBeVisible();

  await alice.getByTestId("start").click();
  // Each round opens with the pairings, so both see who they play.
  for (const phone of [alice, bob]) await expect(phone.getByTestId("matchup")).toBeVisible();
  await expect(alice.getByTestId("pairings").getByRole("listitem")).toHaveCount(1);
  await alice.screenshot({ path: info.outputPath("poke-2-pairing.png"), fullPage: true });

  for (const phone of [alice, bob]) {
    await expect(phone.getByTestId("memorise-cards").getByRole("listitem")).toHaveCount(16, { timeout: 10_000 });
  }
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("poke-3-memorise.png"), fullPage: true });
  // A number card shows as many suit pips as its rank, besides the two suits of its corner indices.
  for (const card of await alice.getByTestId("memorise-cards").locator("[data-card]").all()) {
    const rank = Number((await card.getAttribute("data-card"))?.split("-")[0]);
    if (rank >= 2 && rank <= 10) await expect(card.locator("svg")).toHaveCount(rank + 2);
  }
  await expect(alice.getByTestId("rules-open")).toHaveCount(0);

  // Once the cards turn over, the views carry no faces: only the backs and the shared cards.
  for (const phone of [alice, bob]) await expect(phone.getByTestId("backs")).toBeVisible({ timeout: 30_000 });
  await expect(alice.locator("[data-card]")).toHaveCount(2);
  // A selection survives a reload, because every tap sends it to the server.
  await bob.getByTestId("back-3").click();
  await expect(bob.getByTestId("back-3")).toHaveAttribute("aria-pressed", "true");
  await bob.waitForTimeout(300);
  await bob.reload();
  await expect(bob.getByTestId("back-3")).toHaveAttribute("aria-pressed", "true");

  for (const i of [0, 1, 2]) await alice.getByTestId(`back-${i}`).click();
  for (const i of [4, 5]) await bob.getByTestId(`back-${i}`).click();
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("poke-4-pick.png"), fullPage: true });
  await alice.getByTestId("submit").click();
  await expect(bob.getByTestId("done")).toHaveText(t("dejapoke.done", { done: 1, online: 2 }));
  await bob.getByTestId("submit").click();

  for (const phone of [alice, bob]) {
    await expect(phone.getByTestId("dejapoke-reveal")).toBeVisible();
    await expect(phone.getByTestId("outcome")).toBeVisible();
    await expect(phone.getByTestId("revealed-cards").getByRole("listitem")).toHaveCount(16);
    await expect(phone.getByTestId("hands").locator("[data-card]")).toHaveCount(6);
    await expect(phone.getByTestId("reason")).not.toBeEmpty();
  }
  await expectFitsScreen(bob);
  await bob.screenshot({ path: info.outputPath("poke-5-reveal.png"), fullPage: true });

  // Once both have read the reveal, the match moves on without waiting for the reveal time.
  await alice.getByTestId("read").click();
  await expect(bob.getByTestId("read-count")).toHaveText(t("reveal.readCount", { read: 1, online: 2 }));
  await bob.getByTestId("read").click();
  for (const phone of [alice, bob]) await expect(phone.getByTestId("dejapoke-reveal")).toHaveCount(0, { timeout: 3_000 });
});

// The quiz's answers are in games/dejapoke/examples.json: question 1 is won by A, question 4 by B.
test("the rules page explains Deja Poke and checks the reader's guesses", { tag: "@D8" }, async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/");
  await phone.getByTestId("rules-link").click();
  await phone.getByTestId("rules-dejapoke").click();
  await expect(phone.getByTestId("rules-title")).toHaveText(t("rules.title", { game: t("game.dejapoke") }));

  await phone.getByTestId("quiz-1-a").click();
  await expect(phone.getByTestId("quiz-1-result")).toContainText(t("dejapoke.rules.quiz.right"));
  await phone.getByTestId("quiz-4-a").click();
  await expect(phone.getByTestId("quiz-4-result")).toContainText(t("dejapoke.rules.quiz.wrong"));
  await expect(phone.getByTestId("quiz-score")).toHaveText(t("dejapoke.rules.quiz.score", { correct: 1, answered: 2, total: 8 }));
  await expectFitsScreen(phone);
  await phone.getByTestId("quiz-4").screenshot({ path: info.outputPath("poke-rules-quiz.png") });
  await phone.screenshot({ path: info.outputPath("poke-rules-page.png"), fullPage: true });
});
