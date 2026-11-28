"use client";

import { useSyncExternalStore } from "react";
import changelog from "../messages/changelog.zh-TW.json" with { type: "json" };

// The changelog is for players: only changes they can see, newest first. Its text lives in messages/ with the
// rest of the user-facing text (decision 11). A dot marks the link until this phone has opened the page.

export type Release = { version: string; date: string; items: string[] };

export const CHANGELOG: Release[] = changelog;
export const LATEST_VERSION = CHANGELOG[0]?.version ?? "";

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
