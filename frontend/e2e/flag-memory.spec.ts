import { expect, test } from "@playwright/test";
import { t } from "../lib/i18n";
import { expectFitsScreen, newPhone, twoPhonesInARoom } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/flag-memory.md.

test("two phones play a round of flag memory with the owner's settings", { tag: ["@F1", "@F2", "@F3", "@F4", "@F5", "@F7", "@F8"] }, async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await alice.getByTestId("game-flagmemory").click();
  await expect(bob.getByTestId("selected-game")).toHaveText(t("game.flagmemory"));
  // 8 flags shown 1 second each, once: 8 seconds to memorise.
  await alice.getByTestId("setting-showMs-1000").click();
  await alice.getByTestId("setting-loops-1").click();
  await alice.getByTestId("setting-flags-8").click();
  // Everyone sees the choices; only the owner sees the alternatives.
  await expect(bob.getByTestId("setting-showMs-1000")).toBeVisible();
  await expect(bob.getByTestId("setting-loops-1")).toBeVisible();
  await expect(bob.getByTestId("setting-flags-8")).toBeVisible();
  await expect(bob.getByTestId("setting-flags-6")).toHaveCount(0);
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("flags-1-lobby.png"), fullPage: true });

  // The rules open over the lobby and close back to it, without leaving the room.
  await bob.getByTestId("rules-open").click();
  await expect(bob.getByTestId("rules-sheet")).toBeVisible();
  await expect(bob.getByTestId("rules-flagmemory")).toBeVisible();
  await bob.getByTestId("rules-close").click();
  await expect(bob.getByTestId("rules-sheet")).toHaveCount(0);
  await expect(bob.getByTestId("selected-game")).toBeVisible();

  await alice.getByTestId("start").click();
  // Once both phones have loaded the round's images, the last of the prepare phase's 3 seconds count down.
  await expect(alice.getByTestId("prepare-countdown")).toBeVisible({ timeout: 10_000 });
  await alice.screenshot({ path: info.outputPath("flags-1b-prepare.png"), fullPage: true });
  for (const phone of [alice, bob]) await expect(phone.getByTestId("memorise-flag")).toBeVisible({ timeout: 15_000 });
  // The rules are not offered during a match.
  await expect(alice.getByTestId("rules-open")).toHaveCount(0);
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("flags-2-memorise.png"), fullPage: true });

  for (const phone of [alice, bob]) await expect(phone.getByTestId("tiles")).toBeVisible({ timeout: 30_000 });
  await expect(alice.getByTestId("tiles").getByRole("listitem")).toHaveCount(25);
  // A selection survives a reload, because every tap sends it to the server.
  await bob.getByTestId("tile-3").click();
  await expect(bob.getByTestId("tile-3")).toHaveAttribute("aria-pressed", "true");
  await bob.waitForTimeout(300);
  await bob.reload();
  await expect(bob.getByTestId("tile-3")).toHaveAttribute("aria-pressed", "true");

  for (const phone of [alice, bob]) {
    for (const i of [0, 1, 2, 4]) await phone.getByTestId(`tile-${i}`).click();
    if (phone === alice) await alice.getByTestId("tile-3").click();
    await expect(phone.getByTestId("submit")).toBeVisible();
  }
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("flags-3-pick.png"), fullPage: true });
  await alice.getByTestId("submit").click();
  await expect(bob.getByTestId("done")).toHaveText(t("flagmemory.done", { done: 1, online: 2 }));
  await bob.getByTestId("submit").click();

  for (const phone of [alice, bob]) {
    await expect(phone.getByTestId("flagmemory-reveal")).toBeVisible();
    await expect(phone.getByTestId("outcome")).toBeVisible();
    await expect(phone.getByTestId("memorised").getByRole("listitem")).toHaveCount(8);
    await expect(phone.getByTestId("ranking").getByRole("listitem")).toHaveCount(2);
  }
  await expectFitsScreen(bob);
  await bob.screenshot({ path: info.outputPath("flags-4-reveal.png"), fullPage: true });

  // Once both have read the reveal, the match moves on without waiting for the reveal time: with two players one
  // is eliminated, so the match ends, and the rules are offered again.
  await alice.getByTestId("read").click();
  await expect(alice.getByTestId("read")).toHaveCount(0);
  await expect(bob.getByTestId("read-count")).toHaveText(t("reveal.readCount", { read: 1, online: 2 }));
  await bob.getByTestId("read").click();
  for (const phone of [alice, bob]) await expect(phone.getByTestId("flagmemory-finished")).toBeVisible({ timeout: 3_000 });
  await expect(bob.getByTestId("rules-open")).toBeVisible();
});

// The practice flags are in games/flagmemory/examples.json: ie, is and de are in the grid, be is not, and ci is a
// distractor.
test("the rules page explains flag memory and plays a practice round", { tag: "@F7" }, async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/");
  await phone.getByTestId("rules-link").click();
  await phone.getByTestId("rules-flagmemory").click();
  await expect(phone.getByTestId("rules-title")).toHaveText(t("rules.title", { game: t("game.flagmemory") }));

  await phone.getByTestId("practice-start").click();
  await expect(phone.getByTestId("practice-flag")).toBeVisible();
  await phone.getByTestId("practice").screenshot({ path: info.outputPath("flags-rules-memorise.png") });
  // Memorising takes 8 seconds.
  await expect(phone.getByTestId("practice-tiles").getByRole("listitem")).toHaveCount(9, { timeout: 12_000 });
  for (const code of ["ie", "is", "ci"]) await phone.locator(`[data-flag="${code}"]`).click();
  await phone.getByTestId("practice-submit").click();
  await expect(phone.getByTestId("practice-score")).toHaveText(t("flagmemory.yourCorrect", { n: 2, total: 3 }));
  await expect(phone.getByTestId("practice-memorised").getByRole("listitem")).toHaveCount(4);
  await expect(phone.getByTestId("practice-wrong").getByRole("listitem")).toHaveCount(1);
  await expectFitsScreen(phone);
  await phone.getByTestId("practice").screenshot({ path: info.outputPath("flags-rules-result.png") });
  await phone.screenshot({ path: info.outputPath("flags-rules-page.png"), fullPage: true });

  await phone.getByTestId("practice-again").click();
  await expect(phone.getByTestId("practice-flag")).toBeVisible();
});
