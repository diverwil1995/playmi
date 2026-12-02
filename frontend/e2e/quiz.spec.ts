import { expect, test, type Page } from "@playwright/test";
import { t } from "../lib/i18n";
import { expectFitsScreen, twoPhonesInARoom } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/quiz.md and room.md.

/**
 * expectTimerBarHasNoSeam looks at the pixels just inside the timer bar's left outline at many phone widths. A
 * fill drawn as a layer over a white track showed a white seam there, but only when the bar landed on a
 * fractional pixel, so one width is not enough to catch it.
 */
async function expectTimerBarHasNoSeam(phone: Page) {
  const original = phone.viewportSize();
  for (const width of [360, 365, 375, 384, 390, 393, 400, 412, 414, 428, 430]) {
    await phone.setViewportSize({ width, height: original?.height ?? 800 });
    const png = await phone.getByTestId("timer-bar").screenshot({ animations: "disabled" });
    // The browser decodes the screenshot, so the test needs no image library.
    const row = await phone.evaluate(async (base64) => {
      const bitmap = await createImageBitmap(await (await fetch(`data:image/png;base64,${base64}`)).blob());
      const canvas = new OffscreenCanvas(bitmap.width, bitmap.height);
      const context = canvas.getContext("2d")!;
      context.drawImage(bitmap, 0, 0);
      const data = context.getImageData(0, Math.floor(bitmap.height / 2), bitmap.width, 1).data;
      return Array.from({ length: bitmap.width }, (_, x) => [data[x * 4]!, data[x * 4 + 1]!, data[x * 4 + 2]!]);
    }, png.toString("base64"));
    // The shot includes the page around the rounded end, so find the dark outline first, then step past it.
    const dark = ([r, g, b]: number[]) => r! + g! + b! < 300;
    const outline = row.findIndex(dark);
    const inside = row.findIndex((pixel, x) => x > outline && !dark(pixel));
    const [r, g, b] = row[inside] ?? [0, 0, 0];
    expect(r! > 220 && g! > 220 && b! > 220, `white seam at width ${width}: rgb(${r}, ${g}, ${b})`).toBe(false);
  }
  if (original) await phone.setViewportSize(original);
}

test("two phones play a question from the lobby to the reveal", { tag: ["@R1", "@R2", "@R6", "@Q1", "@Q3", "@Q4"] }, async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await expect(bob.getByText(t("room.waitOwner"))).toBeVisible();
  await expect(bob.getByTestId("start")).toHaveCount(0); // only the owner can start
  await expect(bob.getByTestId("close-room")).toHaveCount(0);
  await expect(alice.getByTestId("localhost-warning")).toBeVisible(); // the tests run on localhost
  // The owner picks the game; everyone else sees which one comes next. Quiz is the default.
  await expect(alice.getByTestId("game-quiz")).toHaveAttribute("aria-pressed", "true");
  await expect(bob.getByTestId("selected-game")).toHaveText(t("game.quiz"));
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("1-lobby.png"), fullPage: true });

  await alice.getByTestId("start").click();
  for (const phone of [alice, bob]) await expect(phone.getByTestId("quiz-prepare")).toBeVisible();

  for (const phone of [alice, bob]) await expect(phone.getByTestId("quiz-answer")).toBeVisible({ timeout: 10_000 });
  await expectTimerBarHasNoSeam(alice);
  await alice.getByTestId("option-0").click();
  await expect(bob.getByText(t("quiz.answered", { answered: 1, online: 2 }))).toBeVisible();
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("2-answered.png"), fullPage: true });

  await bob.getByTestId("option-1").click();
  for (const phone of [alice, bob]) {
    await expect(phone.getByTestId("quiz-reveal")).toBeVisible();
    await expect(phone.getByTestId("leaderboard").getByRole("listitem")).toHaveCount(2);
    // One stamp marks the correct option, and each option shows how many chose it: Alice took A, Bob took B.
    await expect(phone.getByTestId("stamp-correct")).toHaveCount(1);
    await expect(phone.getByTestId("count-0")).toHaveText(t("quiz.count", { n: 1 }));
    await expect(phone.getByTestId("count-1")).toHaveText(t("quiz.count", { n: 1 }));
    await expect(phone.getByTestId("ahead")).toBeVisible();
  }
  await expectFitsScreen(bob);
  await bob.screenshot({ path: info.outputPath("3-reveal.png"), fullPage: true });
  await expect(alice.getByText(t("quiz.question", { n: 2, total: 10 }))).toBeVisible({ timeout: 10_000 });
});
