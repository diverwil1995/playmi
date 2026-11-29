import en from "../messages/en.json" with { type: "json" };
import zh from "../messages/zh-TW.json" with { type: "json" };

// Every user-facing string lives in messages/ (decision 11); code refers to it by key. The whole interface is in
// one language at a time: Traditional Chinese unless the phone chose English in the footer.

export const LANGUAGES = ["zh-TW", "en"] as const;
export type Language = (typeof LANGUAGES)[number];
export const DEFAULT_LANGUAGE: Language = "zh-TW";

export type MessageKey = keyof typeof zh;

/** Both languages have exactly the same keys, so a string missing from either fails the typecheck. */
type SameKeys<A, B> = [Exclude<keyof A, keyof B>, Exclude<keyof B, keyof A>] extends [never, never] ? true : false;
export const TRANSLATIONS_MATCH: SameKeys<typeof zh, typeof en> = true;

const MESSAGES: Record<Language, Record<MessageKey, string>> = { "zh-TW": zh, en };
const STORAGE_KEY = "playmi.language";

let current: Language = DEFAULT_LANGUAGE;
const listeners = new Set<(language: Language) => void>();

/** language is the interface language in use. */
export function language(): Language {
  return current;
}

/** translate returns the message for key in a language, with each {name} replaced by vars[name]. */
export function translate(lang: Language, key: MessageKey, vars: Record<string, string | number> = {}): string {
  return MESSAGES[lang][key].replace(/\{(\w+)\}/g, (whole, name: string) => String(vars[name] ?? whole));
}

/** t translates into the language in use. */
export function t(key: MessageKey, vars: Record<string, string | number> = {}): string {
  return translate(current, key, vars);
}

/** isMessageKey reports whether a string received from the server names a message. */
export function isMessageKey(key: string): key is MessageKey {
  return Object.hasOwn(zh, key);
}

/** savedLanguage is the language this phone chose before, or the default. */
export function savedLanguage(): Language {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (LANGUAGES.some((l) => l === saved)) return saved as Language;
  } catch {
    // Private browsing may refuse storage; use the default.
  }
  return DEFAULT_LANGUAGE;
}

/** applyLanguage makes lang the language in use without remembering it, for a saved choice. */
export function applyLanguage(lang: Language) {
  current = lang;
  document.documentElement.lang = lang;
  listeners.forEach((notify) => notify(lang));
}

/** chooseLanguage switches the interface and remembers the choice on this phone. */
export function chooseLanguage(lang: Language) {
  try {
    localStorage.setItem(STORAGE_KEY, lang);
  } catch {
    // Remembering is only a convenience.
  }
  applyLanguage(lang);
}

export function onLanguageChange(notify: (language: Language) => void): () => void {
  listeners.add(notify);
  return () => listeners.delete(notify);
}
