import { useSyncExternalStore } from "react";

// The mascot theme this phone chose in the footer, kept on the phone like the language. A theme is named by its
// main animal: its poses and Deja Poke cards show that animal, and its pair pictures show it with its partner (the
// duck with the chick, the bearded dragon with the leopard gecko), so the pictures in app/mascots.ts carry it all.

export const THEMES = ["duck", "bearded-dragon"] as const;
export type Theme = (typeof THEMES)[number];
export const DEFAULT_THEME: Theme = "duck";

const STORAGE_KEY = "playmi.theme";

// Read on first use rather than at import, since the static export imports this file where there is no storage.
let current: Theme | null = null;
const listeners = new Set<() => void>();

function saved(): Theme {
  try {
    const value = localStorage.getItem(STORAGE_KEY);
    if (THEMES.some((theme) => theme === value)) return value as Theme;
  } catch {
    // Private browsing may refuse storage; use the default.
  }
  return DEFAULT_THEME;
}

/** theme is the mascot theme in use. */
export function theme(): Theme {
  return (current ??= saved());
}

/** chooseTheme switches every mascot on the page and remembers the choice on this phone. Unlike the language it
 * remounts nothing, so a room page keeps its connection. */
export function chooseTheme(next: Theme) {
  try {
    localStorage.setItem(STORAGE_KEY, next);
  } catch {
    // Remembering is only a convenience.
  }
  current = next;
  listeners.forEach((notify) => notify());
}

function subscribe(notify: () => void): () => void {
  listeners.add(notify);
  return () => listeners.delete(notify);
}

/** useTheme is the mascot theme in use, and redraws the component when the phone picks another. */
export function useTheme(): Theme {
  return useSyncExternalStore(subscribe, theme, () => DEFAULT_THEME);
}
