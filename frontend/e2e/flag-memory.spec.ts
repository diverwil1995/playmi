import { expect, test } from "@playwright/test";
import { t } from "../lib/i18n";
import { expectFitsScreen, twoPhonesInARoom } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/flag-memory.md.

test("two phones play a round of flag memory with the owner's settings", { tag: ["@F1", "@F2", "@F3", "@F4", "@F5"] }, async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await alice.getByTestId("game-flagmemory").click();
  await expect(bob.getByTestId("selected-game")).toHaveText(t("game.flagmemory"));
  await alice.getByTestId("setting-memorise-20").click();
  await alice.getByTestId("setting-flags-8").click();
  // Everyone sees the choices; only the owner sees the alternatives.
  await expect(bob.getByTestId("setting-memorise-20")).toBeVisible();
  await expect(bob.getByTestId("setting-flags-8")).toBeVisible();
  await expect(bob.getByTestId("setting-flags-6")).toHaveCount(0);
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("flags-1-lobby.png"), fullPage: true });

  await alice.getByTestId("start").click();
  // The countdown starts once both phones have loaded the round's images.
  for (const phone of [alice, bob]) await expect(phone.getByTestId("memorise-flag")).toBeVisible({ timeout: 15_000 });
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
});
