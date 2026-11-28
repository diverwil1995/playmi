import { expect, test, type Browser, type Page, type TestInfo } from "@playwright/test";
import { t } from "../lib/i18n";

// Each phone is its own browser context, so it has its own cookies, like separate phones at a party. Text is
// looked up through the translation file, so the tests do not repeat user-facing strings.

async function newPhone(browser: Browser, info: TestInfo): Promise<Page> {
  const { viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL } = info.project.use;
  const context = await browser.newContext({ viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL });
  return context.newPage();
}

/** fillProfile completes the join form that a phone sees on entering a room it is not a member of. */
async function fillProfile(phone: Page, name: string, avatar = "shape-3") {
  await expect(phone.getByTestId("join-title")).toBeVisible();
  await phone.getByTestId("name").fill(name);
  await phone.getByTestId(`avatar-${avatar}`).click();
  await phone.getByTestId("join").click();
  await expect(phone.getByTestId("room-code")).toBeVisible();
}

async function createRoom(phone: Page, name: string): Promise<string> {
  await phone.goto("/");
  await phone.getByTestId("create").click();
  await expect(phone).toHaveURL(/\/play\?code=\d{4}$/);
  await fillProfile(phone, name, "shape-5");
  return new URL(phone.url()).searchParams.get("code") ?? "";
}

/** joinByQR opens the link the QR code holds. */
async function joinByQR(phone: Page, code: string, name: string) {
  await phone.goto(`/play?code=${code}`);
  await fillProfile(phone, name);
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
  await expect(bob.getByTestId("close-room")).toHaveCount(0);
  await expect(alice.getByTestId("localhost-warning")).toBeVisible(); // the tests run on localhost
  await alice.screenshot({ path: info.outputPath("1-lobby.png"), fullPage: true });

  await alice.getByTestId("start").click();
  for (const phone of [alice, bob]) await expect(phone.getByTestId("quiz-prepare")).toBeVisible();

  for (const phone of [alice, bob]) await expect(phone.getByTestId("quiz-answer")).toBeVisible({ timeout: 10_000 });
  await alice.getByTestId("option-0").click();
  await expect(bob.getByText(t("quiz.answered", { answered: 1, online: 2 }))).toBeVisible();
  await alice.screenshot({ path: info.outputPath("2-answered.png"), fullPage: true });

  await bob.getByTestId("option-1").click();
  for (const phone of [alice, bob]) {
    await expect(phone.getByTestId("quiz-reveal")).toBeVisible();
    await expect(phone.getByTestId("leaderboard").getByRole("listitem")).toHaveCount(2);
  }
  await bob.screenshot({ path: info.outputPath("3-reveal.png"), fullPage: true });
  await expect(alice.getByText(t("quiz.question", { n: 2, total: 10 }))).toBeVisible({ timeout: 10_000 });
});

test("a typed room code leads to the same join form as the QR code", async ({ browser }, info) => {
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

test("the next room remembers the nickname and avatar", async ({ browser }, info) => {
  const alice = await newPhone(browser, info);
  await createRoom(alice, "Alice");
  await alice.goto("/");
  await alice.getByTestId("create").click();
  await expect(alice.getByTestId("name")).toHaveValue("Alice");
  await expect(alice.getByTestId("avatar-shape-5")).toHaveAttribute("aria-pressed", "true");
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

test("a taken nickname is explained", async ({ browser }, info) => {
  const { code } = await twoPhonesInARoom(browser, info);
  const carol = await newPhone(browser, info);
  await carol.goto(`/play?code=${code}`);
  await carol.getByTestId("name").fill("ALICE");
  await carol.getByTestId("join").click();
  await expect(carol.getByTestId("error")).toHaveText(t("error.name_taken"));
});

test("leaving takes the phone home and out of the room", async ({ browser }, info) => {
  const { alice, bob, code } = await twoPhonesInARoom(browser, info);
  await bob.getByTestId("leave").click();
  await expect(bob.getByTestId("leave")).toHaveText(t("room.confirm")); // the first tap only asks
  await bob.getByTestId("leave").click();

  await expect(bob).toHaveURL(/\/$/);
  await expect(alice.getByTestId("members").getByRole("listitem")).toHaveCount(1);
  await bob.goto(`/play?code=${code}`);
  await expect(bob.getByTestId("join-title")).toBeVisible(); // the old cookie no longer works
});

test("the owner removes a player", async ({ browser }, info) => {
  const { alice, bob } = await twoPhonesInARoom(browser, info);
  await expect(bob.getByTestId("kick-Alice")).toHaveCount(0); // only the owner sees it
  await alice.getByTestId("kick-Bob").click();
  await alice.getByTestId("kick-Bob").click();

  await expect(bob.getByTestId("ended")).toHaveText(t("conn.removed"));
  await expect(alice.getByTestId("members").getByRole("listitem")).toHaveCount(1);
});

test("the owner closes the room for everyone", async ({ browser }, info) => {
  const { alice, bob, code } = await twoPhonesInARoom(browser, info);
  await alice.getByTestId("close-room").click();
  await alice.getByTestId("close-room").click();

  for (const phone of [alice, bob]) await expect(phone.getByTestId("ended")).toHaveText(t("conn.closed"));
  await bob.goto(`/play?code=${code}`);
  await expect(bob.getByTestId("ended")).toHaveText(t("conn.notFound"));
});

test("a closed or unknown room says so", async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/play?code=0000");
  await expect(phone.getByTestId("ended")).toHaveText(t("conn.notFound"));
});

test("the changelog link is marked until the changelog has been opened", async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/");
  await expect(phone.getByTestId("changelog-new")).toBeVisible();
  await phone.getByTestId("changelog-link").click();
  await expect(phone.getByTestId("changelog").getByRole("listitem").first()).toBeVisible();
  await phone.screenshot({ path: info.outputPath("changelog.png"), fullPage: true });
  await phone.goto("/");
  await expect(phone.getByTestId("changelog-link")).toBeVisible();
  await expect(phone.getByTestId("changelog-new")).toHaveCount(0);

  await phone.getByTestId("privacy-link").click();
  await expect(phone.getByTestId("privacy").getByRole("heading", { level: 1 })).toBeVisible();
  await phone.screenshot({ path: info.outputPath("privacy.png"), fullPage: true });
});
