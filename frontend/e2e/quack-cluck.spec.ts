import type { Page } from "@playwright/test";
import { t } from "../lib/i18n";
import { MAX_ANSWER_LEN } from "../games/quackcluck/views";
import { expect, test, expectFitsScreen, newPhone, threePhonesInARoom } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/quack-cluck.md.

/** answer submits text; the last player to answer ends the phase at once, so only the others see "sent". */
async function answer(phone: Page, text: string, last = false) {
  await phone.getByTestId("answer").fill(text);
  await phone.getByTestId("submit").click();
  if (!last) await expect(phone.getByTestId("sent")).toBeVisible();
}

async function readReveal(phones: Page[]) {
  for (const phone of phones) await phone.getByTestId("read").click();
  for (const phone of phones) await expect(phone.getByTestId("quackcluck-reveal")).toHaveCount(0, { timeout: 3_000 });
}

test("three phones play a match of Quack & Cluck", { tag: ["@C1", "@C2", "@C3", "@C4", "@C5", "@C6", "@C7", "@C8"] }, async ({ browser }, info) => {
  test.setTimeout(120_000);
  const { alice, bob, carol } = await threePhonesInARoom(browser, info);
  const phones = [alice, bob, carol];
  await alice.getByTestId("game-quackcluck").click();
  await expect(bob.getByTestId("selected-game")).toHaveText(t("game.quackcluck"));
  await alice.getByTestId("setting-rounds-5").click();
  await alice.getByTestId("setting-spicy-true").click();
  // Everyone sees the choices; only the owner sees the alternatives.
  await expect(bob.getByTestId("setting-rounds-5")).toBeVisible();
  await expect(bob.getByTestId("setting-spicy-true")).toBeVisible();
  await expect(bob.getByTestId("setting-rounds-10")).toHaveCount(0);
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("quack-1-lobby.png"), fullPage: true });

  // The rules open over the lobby and close back to it, without leaving the room.
  await bob.getByTestId("rules-open").click();
  await expect(bob.getByTestId("rules-quackcluck")).toBeVisible();
  await expect(bob.getByTestId("rules-points").getByRole("listitem")).toHaveCount(3);
  await bob.screenshot({ path: info.outputPath("quack-1-rules.png"), fullPage: true });
  await bob.getByTestId("rules-close").click();
  await expect(bob.getByTestId("selected-game")).toBeVisible();

  await alice.getByTestId("start").click();
  for (const phone of phones) await expect(phone.getByTestId("round")).toHaveText(t("quackcluck.round", { n: 1, total: 5 }));
  await expect(alice.getByTestId("rules-open")).toHaveCount(0);

  // Submit stays disabled for nothing, only punctuation, or more than the maximum length.
  const submit = carol.getByTestId("submit");
  await expect(submit).toBeDisabled();
  for (const text of ["   ", "!?", "x".repeat(MAX_ANSWER_LEN + 1)]) {
    await carol.getByTestId("answer").fill(text);
    await expect(submit).toBeDisabled();
  }
  // A draft stays on the phone through a reload, and nobody else sees it.
  await carol.getByTestId("answer").fill("Chick");
  await expect(submit).toBeEnabled();
  await carol.reload();
  await expect(carol.getByTestId("answer")).toHaveValue("Chick");
  await expectFitsScreen(carol);
  await carol.screenshot({ path: info.outputPath("quack-2-answer.png"), fullPage: true });

  // Who has submitted is shown, never what.
  await answer(alice, "Mallard");
  await expect(bob.getByTestId("submitted-count")).toHaveText(t("quackcluck.submitted", { n: 1, online: 3 }));
  await expect(bob.getByTestId("submitted")).toContainText("Alice");
  await expect(bob.getByText("Mallard")).toHaveCount(0);
  await bob.screenshot({ path: info.outputPath("quack-3-submitted.png"), fullPage: true });

  // Answers that differ only in case and punctuation are the same; the group shows the earliest one's spelling.
  await answer(bob, "mallard!");
  await carol.getByTestId("submit").click();

  for (const phone of phones) await expect(phone.getByTestId("quackcluck-reveal")).toBeVisible();
  const pair = alice.getByTestId("group").first();
  await expect(pair).toHaveAttribute("data-size", "2");
  await expect(pair).toHaveAttribute("data-mine", "true");
  await expect(pair).toContainText("Mallard");
  // The answer is shown inside the prompt, as on Alice's own prompt card.
  await expect(pair.getByTestId("group-word")).toHaveText((await alice.getByTestId("prompt").textContent()) ?? "");
  await expect(alice.getByTestId("outcome")).toHaveText(t("quackcluck.outcome.pair", { name: "Bob", points: 3 }));
  await expect(carol.getByTestId("outcome")).toHaveText(t("quackcluck.outcome.lone"));
  await expect(carol.getByTestId("group").last()).toHaveAttribute("data-mine", "true");
  await expect(carol.getByTestId("standings").getByRole("listitem")).toHaveCount(3);
  await carol.waitForTimeout(3_000); // the groups take up to 3 seconds to appear
  await expectFitsScreen(alice);
  await alice.screenshot({ path: info.outputPath("quack-4-reveal.png"), fullPage: true });

  // Once everyone has read the reveal, the next round starts without waiting for the reveal time.
  await alice.getByTestId("read").click();
  await expect(bob.getByTestId("read-count")).toHaveText(t("reveal.readCount", { read: 1, online: 3 }));
  await readReveal([bob, carol]);

  for (let round = 2; round <= 5; round++) {
    for (const phone of phones) await expect(phone.getByTestId("round")).toHaveText(t("quackcluck.round", { n: round, total: 5 }));
    await answer(alice, "Mallard");
    await answer(bob, "Mallard");
    await answer(carol, `Chick${round}`, true);
    for (const phone of phones) await expect(phone.getByTestId("quackcluck-reveal")).toBeVisible();
    if (round < 5) await readReveal(phones);
    else for (const phone of phones) await phone.getByTestId("read").click();
  }

  for (const phone of phones) await expect(phone.getByTestId("quackcluck-finished")).toBeVisible();
  await expect(alice.getByTestId("your-place")).toHaveText(t("quackcluck.yourPlace", { n: 1 }));
  await expect(carol.getByTestId("your-place")).toHaveText(t("quackcluck.yourPlace", { n: 3 }));
  await expect(carol.getByTestId("final").getByRole("listitem")).toHaveCount(3);
  await expect(carol.getByTestId("best-partners")).toHaveText(t("quackcluck.bestPartners.pair", { a: "Alice", b: "Bob", n: 5 }));
  await expectFitsScreen(carol);
  await carol.screenshot({ path: info.outputPath("quack-5-final.png"), fullPage: true });
});

test("the rules page explains Quack & Cluck", { tag: "@C8" }, async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/");
  await phone.getByTestId("rules-link").click();
  await phone.getByTestId("rules-quackcluck").click();
  await expect(phone.getByTestId("rules-title")).toHaveText(t("rules.title", { game: t("game.quackcluck") }));
  await expect(phone.getByTestId("rules-points").getByRole("listitem")).toHaveCount(3);
  await expectFitsScreen(phone);
  await phone.screenshot({ path: info.outputPath("quack-rules-page.png"), fullPage: true });
});
