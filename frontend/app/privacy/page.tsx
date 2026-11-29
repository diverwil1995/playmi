"use client";

import en from "../../messages/privacy.en.json" with { type: "json" };
import zh from "../../messages/privacy.zh-TW.json" with { type: "json" };
import { language } from "@/lib/i18n";
import { BackLink } from "../ui";

// A client page, like every page that shows text: a server component would be rendered once at build time, in
// the default language, and never follow the phone's choice.
//
// The policy must describe what the server actually does. When data handling changes (for example storage,
// logging or hosting), update both messages/privacy.*.json in the same change.
export default function PrivacyPage() {
  const privacy = language() === "en" ? en : zh;
  return (
    <>
      <BackLink />
      <article className="flex flex-col gap-6 leading-relaxed" data-testid="privacy">
        <header>
          <h1 className="text-3xl font-black">{privacy.title}</h1>
          <p className="mt-1 text-sm text-muted tabular-nums">{privacy.updated.replaceAll("-", "/")}</p>
        </header>
        <p>{privacy.intro}</p>
        {privacy.sections.map((section) => (
          <section key={section.title} className="flex flex-col gap-2">
            <h2 className="text-lg font-bold">{section.title}</h2>
            <ul className="list-disc space-y-1.5 pl-5">
              {section.items.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          </section>
        ))}
      </article>
    </>
  );
}
