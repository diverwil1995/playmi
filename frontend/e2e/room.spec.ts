import { expect, test, type Browser, type Page, type TestInfo } from "@playwright/test";
import { t } from "../lib/i18n";

// Each phone is its own browser context, so it has its own cookies, like separate phones at a party. Text is
// looked up through the translation file, so the tests do not repeat user-facing strings.

async function newPhone(browser: Browser, info: TestInfo): Promise<Page> {
  const { viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL } = info.project.use;
  const context = await browser.newContext({ viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL });
  return context.newPage();
}

async function createRoom(phone: Page, name: string): Promise<string> {
  await phone.goto("/");
  await phone.getByTestId("name").fill(name);
  await phone.getByTestId("create").click();
  await expect(phone).toHaveURL(/\/play\?code=\d{4}$/);
  const code = await phone.getByTestId("room-code").textContent();
  if (!code) throw new Error("no room code shown");
  return code.trim();
}

/** joinByQR opens the link the QR code holds, which fills in the room code. */
async function joinByQR(phone: Page, code: string, name: string) {
  await phone.goto(`/?code=${code}`);
  await expect(phone.getByTestId("code")).toHaveValue(code);
  await phone.getByTestId("name").fill(name);
  await phone.getByTestId("join").click();
  await expect(phone).toHaveURL(new RegExp(`/play\\?code=${code}$`));
}

async function twoPhonesInARoom(browser: Browser, info: TestInfo) {
  const alice = await newPhone(browser, info);
  const bob = await newPhone(browser, info);
  const code = await createRoom(alice, "Alice");
  await joinByQR(bob, code, "Bob");
  await expect(alice.getByText(t("room.members", { online: 2 }))).toBeVisible();
  return { alice, bob, code };
}

test("two phones play a question from the lobby to the reveal", async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await expect(bob.getByText(t("room.waitOwner"))).toBeVisible();
  await expect(bob.getByTestId("start")).toHaveCount(0); // only the owner can start
  await alice.screenshot({ path: info.outputPath("1-lobby.png") });

  await alice.getByTestId("start").click();
  for (const phone of [alice, bob]) await expect(phone.getByTestId("quiz-prepare")).toBeVisible();
  await alice.screenshot({ path: info.outputPath("2-prepare.png") });

  for (const phone of [alice, bob]) await expect(phone.getByTestId("quiz-answer")).toBeVisible({ timeout: 10_000 });
  await alice.getByTestId("option-0").click();
  await expect(alice.getByText(t("quiz.answered", { answered: 1, online: 2 }), { exact: false })).toBeVisible();
  await expect(bob.getByText(t("quiz.answered", { answered: 1, online: 2 }))).toBeVisible();
  await alice.screenshot({ path: info.outputPath("3-answered.png") });

  await bob.getByTestId("option-1").click();
  for (const phone of [alice, bob]) {
    await expect(phone.getByTestId("quiz-reveal")).toBeVisible();
    await expect(phone.getByTestId("outcome")).toBeVisible();
    await expect(phone.getByTestId("leaderboard").getByRole("listitem")).toHaveCount(2);
  }
  await bob.screenshot({ path: info.outputPath("4-reveal.png") });

  // After the reveal the next question is announced.
  await expect(alice.getByText(t("quiz.question", { n: 2, total: 10 }))).toBeVisible({ timeout: 10_000 });
});

test("a reloaded phone comes back as the same player in the middle of a question", async ({ browser }, info) => {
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

test("opening the room in a second tab ends the first without a reconnect loop", async ({ browser }, info) => {
  const { bob, code } = await twoPhonesInARoom(browser, info);
  const secondTab = await bob.context().newPage();
  await secondTab.goto(`/play?code=${code}`);
  await expect(secondTab.getByTestId("room-code")).toHaveText(code);

  await expect(bob.getByTestId("ended")).toHaveText(t("conn.replaced"));
  await bob.waitForTimeout(2_000); // long enough for a reconnect attempt, which must not happen
  await expect(secondTab.getByTestId("room-code")).toHaveText(code);
  await expect(bob.getByTestId("ended")).toBeVisible();
});

test("join errors are shown in words", async ({ browser }, info) => {
  const { code } = await twoPhonesInARoom(browser, info);
  const carol = await newPhone(browser, info);

  await carol.goto(`/?code=${code}`);
  await carol.getByTestId("name").fill("ALICE");
  await carol.getByTestId("join").click();
  await expect(carol.getByTestId("error")).toHaveText(t("error.name_taken"));

  await carol.goto("/?code=0000");
  await carol.getByTestId("name").fill("Carol");
  await carol.getByTestId("join").click();
  await expect(carol.getByTestId("error")).toHaveText(t("error.room_not_found"));
});

test("a phone without a cookie for the room is asked to join", async ({ browser }, info) => {
  const { alice, code } = await twoPhonesInARoom(browser, info);
  const carol = await newPhone(browser, info);
  await carol.goto(`/play?code=${code}`);
  await expect(carol.getByTestId("rejoin")).toBeVisible();

  await carol.getByTestId("name").fill("Carol");
  await carol.getByTestId("join").click();
  await expect(carol.getByTestId("room-code")).toHaveText(code);
  await expect(alice.getByText(t("room.members", { online: 3 }))).toBeVisible();
});

test("a closed or unknown room says so", async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/play?code=0000");
  await expect(phone.getByTestId("ended")).toHaveText(t("conn.notFound"));
});
