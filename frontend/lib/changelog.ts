"use client";

import { useSyncExternalStore } from "react";
import en from "../messages/changelog.en.json" with { type: "json" };
import zh from "../messages/changelog.zh-TW.json" with { type: "json" };
import { language, type Language } from "./i18n";

// The changelog is for players: only changes they can see, newest first. Its text lives in messages/ with the
// rest of the user-facing text (decision 11). A dot marks the link until this phone has opened the page.

export type Release = { version: string; date: string; items: string[] };

const CHANGELOGS: Record<Language, Release[]> = { "zh-TW": zh, en };

/** changelog is the changelog in the language in use. Both languages list the same versions (archtest checks it). */
export function changelog(): Release[] {
  return CHANGELOGS[language()];
}

export const LATEST_VERSION = zh[0]?.version ?? "";

const SEEN_KEY = "playmi.changelogSeen";
const listeners = new Set<() => void>();

function readSeen(): string {
  try {
    return localStorage.getItem(SEEN_KEY) ?? "";
  } catch {
    return LATEST_VERSION; // storage refused: never show a dot that cannot be cleared
  }
}

export function markChangelogSeen() {
  try {
    localStorage.setItem(SEEN_KEY, LATEST_VERSION);
  } catch {
    // Remembering is only a convenience.
  }
  listeners.forEach((notify) => notify());
}

export function useHasUnseenChangelog(): boolean {
  const seen = useSyncExternalStore(
    (notify) => {
      listeners.add(notify);
      return () => listeners.delete(notify);
    },
    readSeen,
    () => LATEST_VERSION, // the static HTML shows no dot
  );
  return seen !== LATEST_VERSION;
}
