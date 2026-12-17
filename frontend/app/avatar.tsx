import { isMessageKey, t } from "@/lib/i18n";
import { picture } from "./mascots";

// Avatars: one mascot animal each, its 96px picture on a circle of the animal's token color. The server stores only
// the name, such as "duck", so adding an animal changes this file, mascots.ts, its pictures and its names in
// messages/.

const COLORS: Record<string, string> = {
  duck: "bg-sky",
  chick: "bg-grape",
  "bearded-dragon": "bg-mint",
  "leopard-gecko": "bg-pop",
};

export const AVATARS = Object.keys(COLORS);
export const DEFAULT_AVATAR = "duck";

/** avatarLabel names an avatar for screen readers. */
export function avatarLabel(id: string): string {
  const key = `avatar.${id}`;
  return isMessageKey(key) ? t(key) : "";
}

/** Avatar draws the avatar named id, or the default one for a name this version does not know, such as "shape-3". */
export function Avatar({ id, size = 36 }: { id: string; size?: number }) {
  const known = Object.hasOwn(COLORS, id) ? id : DEFAULT_AVATAR;
  return (
    <span
      aria-hidden="true"
      className={`block shrink-0 overflow-hidden rounded-full ${COLORS[known]}`}
      style={{ width: size, height: size }}
    >
      {/* A plain img: the static export has no image optimizer, and the pictures are already small. */}
      <img src={picture(known, "avatar").src} alt="" width={size} height={size} draggable={false} />
    </span>
  );
}
