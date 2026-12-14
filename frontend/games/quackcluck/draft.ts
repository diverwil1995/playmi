// The answer being typed stays on the phone until it is submitted (the rulebook's Draft row), so a reload or a
// reconnect restores it. Only one draft is kept: the next round's replaces it, so nothing piles up.

const KEY = "playmi.quackcluck.draft";

/** draftKey names one round of one room. The prompt is part of it because room codes are reused once a room
 * closes, and a new room's round 1 must not show an old room's draft. */
export function draftKey(room: string, round: number, before: string, after: string): string {
  return JSON.stringify([room, round, before, after]);
}

export function loadDraft(key: string): string {
  try {
    const saved = JSON.parse(localStorage.getItem(KEY) ?? "null") as { key?: unknown; text?: unknown } | null;
    if (saved?.key === key && typeof saved.text === "string") return saved.text;
  } catch {
    // Private browsing may refuse storage, and a damaged entry is no draft.
  }
  return "";
}

export function saveDraft(key: string, text: string) {
  try {
    localStorage.setItem(KEY, JSON.stringify({ key, text }));
  } catch {
    // Without storage the draft lives only as long as the page.
  }
}

export function clearDraft() {
  try {
    localStorage.removeItem(KEY);
  } catch {
    // Nothing was saved.
  }
}
