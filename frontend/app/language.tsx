"use client";

import { Fragment, useEffect, useState } from "react";
import { applyLanguage, onLanguageChange, savedLanguage, type Language } from "@/lib/i18n";

/**
 * LanguageProvider shows the pages once it knows the phone's language, so a phone that chose English never
 * flashes Chinese first. t() is a plain function, so a switch remounts everything under it in the new language;
 * the room page reconnects, which the server treats like any short drop.
 */
export function LanguageProvider({ children }: { children: React.ReactNode }) {
  const [lang, setLang] = useState<Language | null>(null);
  useEffect(() => {
    const stop = onLanguageChange(setLang);
    applyLanguage(savedLanguage());
    return stop;
  }, []);
  if (lang === null) return null;
  return <Fragment key={lang}>{children}</Fragment>;
}
