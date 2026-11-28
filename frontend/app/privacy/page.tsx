import privacy from "../../messages/privacy.zh-TW.json" with { type: "json" };
import { BackLink } from "../ui";

// The policy must describe what the server actually does. When data handling changes (for example storage,
// logging or hosting), update messages/privacy.zh-TW.json in the same change.
export default function PrivacyPage() {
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
