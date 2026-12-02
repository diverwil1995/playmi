import { expect, test } from "@playwright/test";
import { t } from "../lib/i18n";
import { createRoom, fillProfile, newPhone, twoPhonesInARoom } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/room.md. Creating a room, joining by the QR link
// and the lobby (R1, R2, R6) are driven at the start of quiz.spec.ts.

test("a typed room code leads to the same join form as the QR code", { tag: "@R3" }, async ({ browser }, info) => {
  const alice = await newPhone(browser, info);
  const code = await createRoom(alice, "Alice");
  const bob = await newPhone(browser, info);
  await bob.goto("/");
  await bob.getByTestId("code").fill(code);
  await bob.getByTestId("enter").click();
  await expect(bob.getByTestId("join-title")).toBeVisible();
  await bob.screenshot({ path: info.outputPath("join-form.png"), fullPage: true });
  await fillProfile(bob, "Bob");
  await expect(alice.getByText(t("room.members", { online: 2 }))).toBeVisible();
});

test("the next room remembers the nickname and avatar", { tag: "@R4" }, async ({ browser }, info) => {
  const alice = await newPhone(browser, info);
  await createRoom(alice, "Alice");
  await alice.goto("/");
  await alice.getByTestId("create").click();
  await expect(alice.getByTestId("name")).toHaveValue("Alice");
  await expect(alice.getByTestId("avatar-shape-5")).toHaveAttribute("aria-pressed", "true");
});

test("a taken nickname is explained", { tag: "@R5" }, async ({ browser }, info) => {
  const { code } = await twoPhonesInARoom(browser, info);
  const carol = await newPhone(browser, info);
  await carol.goto(`/play?code=${code}`);
  await carol.getByTestId("name").fill("ALICE");
  await carol.getByTestId("join").click();
  await expect(carol.getByTestId("error")).toHaveText(t("error.name_taken"));
});

test("a reloaded phone comes back as the same player in the middle of a question", { tag: ["@R7", "@Q2"] }, async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await alice.getByTestId("start").click();
  await expect(bob.getByTestId("quiz-answer")).toBeVisible({ timeout: 10_000 });
  await bob.getByTestId("option-2").click();
  await expect(bob.getByTestId("option-2")).toHaveAttribute("aria-pressed", "true");

  await bob.reload();

  await expect(bob.getByTestId("quiz-answer")).toBeVisible();
  await expect(bob.getByTestId("option-2")).toHaveAttribute("aria-pressed", "true"); // the answer survived
  await expect(alice.getByText(t("quiz.answered", { answered: 1, online: 2 }))).toBeVisible();
});

test("opening the room in a second tab ends the first without a reconnect loop", { tag: "@R8" }, async ({ browser }, info) => {
  const { bob, code } = await twoPhonesInARoom(browser, info);
  const secondTab = await bob.context().newPage();
  await secondTab.goto(`/play?code=${code}`);
  await expect(secondTab.getByTestId("room-code")).toHaveText(code);

  await expect(bob.getByTestId("ended")).toHaveText(t("conn.replaced"));
  await bob.waitForTimeout(2_000); // long enough for a reconnect attempt, which must not happen
  await expect(secondTab.getByTestId("room-code")).toHaveText(code);
  await expect(bob.getByTestId("ended")).toBeVisible();
});

test("leaving takes the phone home and out of the room", { tag: "@R9" }, async ({ browser }, info) => {
  const { alice, bob, code } = await twoPhonesInARoom(browser, info);
  await bob.getByTestId("leave").click();
  await expect(bob.getByTestId("leave")).toHaveText(t("room.confirm")); // the first tap only asks
  await bob.screenshot({ path: info.outputPath("leave-armed.png"), fullPage: true });
  await bob.getByTestId("leave").click();

  await expect(bob).toHaveURL(/\/$/);
  await expect(alice.getByTestId("members").getByRole("listitem")).toHaveCount(1);
  await bob.goto(`/play?code=${code}`);
  await expect(bob.getByTestId("join-title")).toBeVisible(); // the old cookie no longer works
});

test("the owner removes a player", { tag: "@R10" }, async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await expect(bob.getByTestId("kick-Alice")).toHaveCount(0); // only the owner sees it
  await alice.getByTestId("kick-Bob").click();
  await alice.getByTestId("kick-Bob").click();

  await expect(bob.getByTestId("ended")).toHaveText(t("conn.removed"));
  await expect(alice.getByTestId("members").getByRole("listitem")).toHaveCount(1);
});

test("the owner closes the room for everyone", { tag: ["@R11", "@R12"] }, async ({ browser }, info) => {
  const { alice, bob, code } = await twoPhonesInARoom(browser, info);
  await alice.getByTestId("close-room").click();
  await alice.getByTestId("close-room").click();

  for (const phone of [alice, bob]) await expect(phone.getByTestId("ended")).toHaveText(t("conn.closed"));
  await bob.screenshot({ path: info.outputPath("closed.png"), fullPage: true });
  await bob.goto(`/play?code=${code}`);
  await expect(bob.getByTestId("ended")).toHaveText(t("conn.notFound"));
});

test("a closed or unknown room says so", { tag: "@R12" }, async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/play?code=0000");
  await expect(phone.getByTestId("ended")).toHaveText(t("conn.notFound"));
});
