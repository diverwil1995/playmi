import { expect, test, type Browser, type Page, type TestInfo } from "@playwright/test";
import privacyEn from "../messages/privacy.en.json" with { type: "json" };
import { t, translate } from "../lib/i18n";

// Each phone is its own browser context, so it has its own cookies, like separate phones at a party. Text is
// looked up through the translation file, so the tests do not repeat user-facing strings.

async function newPhone(browser: Browser, info: TestInfo): Promise<Page> {
  const { viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL } = info.project.use;
  const context = await browser.newContext({ viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL });
  return context.newPage();
}

/** expectFitsScreen fails when anything makes the page wider than the screen: phone browsers then zoom out and
 * taps land in the wrong place. Stickers that overhang their cards caused this twice. */
async function expectFitsScreen(phone: Page) {
  const { scroll, client } = await phone.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    client: document.documentElement.clientWidth,
  }));
  expect(scroll, "the page is wider than the screen").toBeLessThanOrEqual(client);
}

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

test("two phones play a round of flag memory with the owner's settings", async ({ browser }, info) => {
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

test("two phones play a hand of Deja Poke", async ({ browser }, info) => {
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
  await bob.screenshot({ path: info.outputPath("leave-armed.png"), fullPage: true });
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
  await bob.screenshot({ path: info.outputPath("closed.png"), fullPage: true });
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
  await phone.screenshot({ path: info.outputPath("home.png"), fullPage: true });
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

test("the interface is Chinese by default and the footer switches it to English for good", async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/");
  await expect(phone.getByTestId("create")).toHaveText(t("home.create.button"));
  await expect(phone.locator("html")).toHaveAttribute("lang", "zh-TW");

  await phone.getByTestId("language").click();
  await expect(phone.getByTestId("create")).toHaveText(translate("en", "home.create.button"));
  await expect(phone.getByTestId("enter")).toHaveText(translate("en", "home.join.button"));
  await expect(phone.locator("html")).toHaveAttribute("lang", "en");
  await phone.screenshot({ path: info.outputPath("home-en.png"), fullPage: true });

  await phone.reload(); // the phone remembers the choice
  await expect(phone.getByTestId("create")).toHaveText(translate("en", "home.create.button"));
  await phone.getByTestId("privacy-link").click();
  await expect(phone.getByTestId("privacy").getByRole("heading", { level: 1 })).toHaveText(privacyEn.title);

  await phone.goto("/");
  await phone.getByTestId("language").click();
  await expect(phone.getByTestId("create")).toHaveText(t("home.create.button"));
});
