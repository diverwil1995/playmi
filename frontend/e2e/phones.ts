import { test as base, expect, type Browser, type Page, type TestInfo } from "@playwright/test";
import { t } from "../lib/i18n";

export { expect };

/** test is Playwright's test that closes every phone when it ends. Phones are contexts of the browser, which
 * outlives each test: left open, earlier tests' phones kept their pages and WebSockets running, and WebKit slowed
 * down until opening a new page hung, failing whichever test came later. */
export const test = base.extend<{ closePhones: void }>({
  closePhones: [
    async ({ browser }, use) => {
      await use();
      await Promise.all(browser.contexts().map((context) => context.close()));
    },
    { auto: true },
  ],
});

// Each phone is its own browser context, so it has its own cookies, like separate phones at a party. Text is
// looked up through the translation file, so the tests do not repeat user-facing strings.

export async function newPhone(browser: Browser, info: TestInfo): Promise<Page> {
  const { viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL } = info.project.use;
  const context = await browser.newContext({ viewport, userAgent, deviceScaleFactor, isMobile, hasTouch, baseURL });
  return context.newPage();
}

/** expectFitsScreen fails when anything makes the page wider than the screen: phone browsers then zoom out and
 * taps land in the wrong place. Stickers that overhang their cards caused this twice. */
export async function expectFitsScreen(phone: Page) {
  const { scroll, client } = await phone.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    client: document.documentElement.clientWidth,
  }));
  expect(scroll, "the page is wider than the screen").toBeLessThanOrEqual(client);
}

/** fillProfile completes the join form that a phone sees on entering a room it is not a member of. */
export async function fillProfile(phone: Page, name: string, avatar = "chick") {
  await expect(phone.getByTestId("join-title")).toBeVisible();
  await phone.getByTestId("name").fill(name);
  await phone.getByTestId(`avatar-${avatar}`).click();
  await phone.getByTestId("join").click();
  await expect(phone.getByTestId("room-code")).toBeVisible();
}

export async function createRoom(phone: Page, name: string): Promise<string> {
  await phone.goto("/");
  await phone.getByTestId("create").click();
  await expect(phone).toHaveURL(/\/play\?code=\d{4}$/);
  await fillProfile(phone, name, "bearded-dragon");
  return new URL(phone.url()).searchParams.get("code") ?? "";
}

/** joinByQR opens the link the QR code holds. */
export async function joinByQR(phone: Page, code: string, name: string) {
  await phone.goto(`/play?code=${code}`);
  await fillProfile(phone, name);
}

export async function twoPhonesInARoom(browser: Browser, info: TestInfo) {
  const alice = await newPhone(browser, info);
  const bob = await newPhone(browser, info);
  const code = await createRoom(alice, "Alice");
  await joinByQR(bob, code, "Bob");
  await expect(alice.getByText(t("room.members", { online: 2 }))).toBeVisible();
  return { alice, bob, code };
}

/** threePhonesInARoom adds Carol to twoPhonesInARoom, for games that need three players. */
export async function threePhonesInARoom(browser: Browser, info: TestInfo) {
  const { alice, bob, code } = await twoPhonesInARoom(browser, info);
  const carol = await newPhone(browser, info);
  await joinByQR(carol, code, "Carol");
  await expect(alice.getByText(t("room.members", { online: 3 }))).toBeVisible();
  return { alice, bob, carol, code };
}
