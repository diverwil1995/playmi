import { isMessageKey, t } from "@/lib/i18n";

// Default avatars: eight shapes drawn in SVG. The server stores only the name, such as "shape-3", so replacing
// these with pictures later changes this file alone.

type Shape = { color: string; draw: React.ReactNode };

const SHAPES: Record<string, Shape> = {
  "shape-1": {
    color: "#0f766e",
    draw: <path d="M20 30.5s-10.5-6.3-10.5-13A5.8 5.8 0 0 1 20 14a5.8 5.8 0 0 1 10.5 3.5c0 6.7-10.5 13-10.5 13Z" />,
  },
  "shape-2": { color: "#b45309", draw: <rect x="11" y="11" width="18" height="18" rx="3" /> },
  "shape-3": { color: "#be185d", draw: <path d="M20 9 31 29H9Z" /> },
  "shape-4": { color: "#4338ca", draw: <path d="M20 8 32 20 20 32 8 20Z" /> },
  "shape-5": {
    color: "#a16207",
    draw: <path d="m20 8 3.5 7.6 8.3.9-6.2 5.6 1.7 8.2L20 26.2l-7.3 4.1 1.7-8.2-6.2-5.6 8.3-.9Z" />,
  },
  "shape-6": { color: "#15803d", draw: <path d="M20 9.5 29.5 15v10L20 30.5 10.5 25V15Z" /> },
  "shape-7": {
    color: "#7c3aed",
    draw: <circle cx="20" cy="20" r="8.5" fill="none" stroke="white" strokeWidth="5" />,
  },
  "shape-8": { color: "#c2410c", draw: <path d="M16.5 9h7v7.5H31v7h-7.5V31h-7v-7.5H9v-7h7.5Z" /> },
};

export const AVATARS = Object.keys(SHAPES);
export const DEFAULT_AVATAR = "shape-1";

/** avatarLabel names an avatar for screen readers. */
export function avatarLabel(id: string): string {
  const key = `avatar.${id}`;
  return isMessageKey(key) ? t(key) : "";
}

/** Avatar draws the avatar named id, or the default one for a name this version does not know. */
export function Avatar({ id, size = 36 }: { id: string; size?: number }) {
  const shape = SHAPES[id] ?? SHAPES[DEFAULT_AVATAR]!;
  return (
    <svg viewBox="0 0 40 40" width={size} height={size} aria-hidden="true" className="shrink-0">
      <circle cx="20" cy="20" r="20" fill={shape.color} />
      <g fill="white">{shape.draw}</g>
    </svg>
  );
}
