import privacyEn from "../messages/privacy.en.json" with { type: "json" };
import { t, translate } from "../lib/i18n";
import { expect, test, newPhone } from "./phones";

// Tags are the sub-feature IDs in .claude/skills/verify/features/site.md.

test("the changelog link is marked until the changelog has been opened", { tag: ["@S2", "@S3"] }, async ({ browser }, info) => {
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

test("the interface is Chinese by default and the footer switches it to English for good", { tag: "@S1" }, async ({ browser }, info) => {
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

test("the mascot is the duck by default and the footer switches it to the bearded dragon for good", { tag: "@S4" }, async ({ browser }, info) => {
  const phone = await newPhone(browser, info);
  await phone.goto("/");
  const mascot = phone.locator('img[src$="/wave.webp"]');
  await expect(mascot).toHaveAttribute("src", "/mascot/duck/wave.webp");
  await expect(phone.getByTestId("theme")).toHaveAccessibleName(t("footer.theme.bearded-dragon"));

  await phone.getByTestId("theme").click();
  await expect(mascot).toHaveAttribute("src", "/mascot/bearded-dragon/wave.webp");
  await expect(phone.getByTestId("theme")).toHaveAccessibleName(t("footer.theme.duck"));
  await phone.screenshot({ path: info.outputPath("home-bearded-dragon.png"), fullPage: true });

  await phone.reload(); // the phone remembers the choice
  await expect(mascot).toHaveAttribute("src", "/mascot/bearded-dragon/wave.webp");
  await phone.getByTestId("theme").click();
  await expect(mascot).toHaveAttribute("src", "/mascot/duck/wave.webp");
});
