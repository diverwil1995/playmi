import { expect, test } from "@playwright/test";
import { t } from "../lib/i18n";
import { expectFitsScreen, twoPhonesInARoom } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/deja-poke.md.

test("two phones play a hand of Deja Poke", { tag: ["@D1", "@D2", "@D3", "@D4", "@D5", "@D6"] }, async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await alice.getByTestId("game-dejapoke").click();
  await expect(bob.getByTestId("selected-game")).toHaveText(t("game.dejapoke"));
  await alice.getByTestId("setting-bestOf-1").click();
  await alice.getByTestId("setting-memorise-20").click();
  await expect(bob.getByTestId("setting-bestOf-1")).toBeVisible();
  await expect(bob.getByTestId("setting-bestOf-3")).toHaveCount(0);
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("poke-1-lobby.png"), fullPage: true });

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
  }
  await expectFitsScreen(bob);
  await bob.screenshot({ path: info.outputPath("poke-5-reveal.png"), fullPage: true });
});
