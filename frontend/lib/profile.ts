// The nickname and avatar this phone used last, kept on the phone so the next room starts filled in.

const KEY = "playmi.profile";

export type Profile = { name: string; avatar: string };

export function loadProfile(): Profile | null {
  try {
    const saved = JSON.parse(localStorage.getItem(KEY) ?? "null") as Partial<Profile> | null;
    if (typeof saved?.name === "string" && typeof saved.avatar === "string") return { name: saved.name, avatar: saved.avatar };
  } catch {
    // Private browsing may refuse storage, or an old value may not parse; start empty.
  }
  return null;
}

export function saveProfile(profile: Profile) {
  try {
    localStorage.setItem(KEY, JSON.stringify(profile));
  } catch {
    // Remembering is only a convenience.
  }
}
