"use client";

import { useEffect } from "react";
import { CHANGELOG, markChangelogSeen } from "@/lib/changelog";
import { t } from "@/lib/i18n";
import { BackLink } from "../ui";

// Opening this page counts as having seen the latest version, which clears the dot on the footer link.
export default function ChangelogPage() {
  useEffect(markChangelogSeen, []);
  return (
    <>
      <BackLink />
      <h1 className="text-3xl font-black">{t("footer.changelog")}</h1>
      <ol className="flex flex-col gap-8 border-l-2 border-line pl-5" data-testid="changelog">
        {CHANGELOG.map((release, i) => (
          <li key={release.version} className="relative">
            <span
              aria-hidden="true"
              className={`absolute top-2 -left-[27px] size-3 rounded-full ring-4 ring-paper ${i === 0 ? "bg-accent" : "bg-line"}`}
            />
            <h2 className="flex items-baseline gap-2">
              <span className="text-lg font-bold">{release.version}</span>
              <span className="text-sm text-muted tabular-nums">{release.date.replaceAll("-", "/")}</span>
            </h2>
            <ul className="mt-2 list-disc space-y-1.5 pl-5 leading-relaxed">
              {release.items.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          </li>
        ))}
      </ol>
    </>
  );
}
