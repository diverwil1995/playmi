import { picture } from "@/app/mascots";
import { useTheme, type Theme } from "@/lib/theme";
import type { Card } from "./views";

// Number cards are drawn here rather than taken from any card artwork. Rank marks are the same in every language,
// so they are not translated.
export const RANKS = ["", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"];

/** cardPictures are the theme animal's cards, the maintainer's pictures: one per court rank, shared by all four
 * suits, and the ace of spades. */
export function cardPictures(theme: Theme) {
  return {
    jack: picture(theme, "card-jack").src,
    queen: picture(theme, "card-queen").src,
    king: picture(theme, "card-king").src,
    aceOfSpades: picture(theme, "card-ace-spades").src,
  };
}

function cardPicture(card: Card, theme: Theme): string | null {
  const pictures = cardPictures(theme);
  if (card.rank === 11) return pictures.jack;
  if (card.rank === 12) return pictures.queen;
  if (card.rank === 13) return pictures.king;
  if (card.rank === 1 && card.suit === "spades") return pictures.aceOfSpades;
  return null;
}

/** Face is a face-up card. A large card is laid out like a printed one: the rank with its suit under it in the top
 * left corner, the same index turned upside down in the bottom right, and in the middle the theme's picture, one big
 * suit for an ace, or as many suit pips as the rank in the usual pattern, so the rank and suit read at a glance.
 * Faces carry no grid letter: the letters label the face-down cards, and a face is recognised by the card itself.
 * Small cards are too small for a second index or a picture, so they show the rank and the suit only. */
export function Face({ card, small = false }: { card: Card; small?: boolean }) {
  const theme = useTheme();
  const red = card.suit === "hearts" || card.suit === "diamonds";
  const color = { color: red ? "var(--color-bad)" : "var(--color-ink)" };
  if (small) {
    return (
      <div className="relative aspect-[5/7] w-full rounded-lg border-2 border-ink bg-card" style={color} data-card={`${card.rank}-${card.suit}`}>
        <span className="absolute top-0.5 left-1 font-display text-sm font-bold leading-none">{RANKS[card.rank]}</span>
        <SuitIcon suit={card.suit} className="absolute inset-0 m-auto size-1/2 translate-y-1" />
      </div>
    );
  }
  const src = cardPicture(card, theme);
  return (
    <div
      className="relative aspect-[5/7] w-full overflow-hidden rounded-lg border-[3px] border-ink bg-card"
      style={color}
      data-card={`${card.rank}-${card.suit}`}
    >
      {src ? (
        <span className="absolute inset-x-[22%] inset-y-[4%]">
          <img src={src} alt="" className="pointer-events-none size-full object-contain select-none" draggable={false} />
        </span>
      ) : card.rank === 1 ? (
        <SuitIcon suit={card.suit} className="absolute inset-0 m-auto size-[45%]" />
      ) : (
        <Pips card={card} />
      )}
      <Index card={card} />
      <Index card={card} flipped />
    </div>
  );
}

// Pip centres for each rank as [column, row]: columns are left, middle and right, rows run from 0 (top) to 6
// (bottom) in sixths, as on printed cards. Pips below the middle row are drawn upside down.
const PIPS: Record<number, [number, number][]> = {
  2: [[1, 0], [1, 6]],
  3: [[1, 0], [1, 3], [1, 6]],
  4: [[0, 0], [2, 0], [0, 6], [2, 6]],
  5: [[0, 0], [2, 0], [1, 3], [0, 6], [2, 6]],
  6: [[0, 0], [2, 0], [0, 3], [2, 3], [0, 6], [2, 6]],
  7: [[0, 0], [2, 0], [1, 1.5], [0, 3], [2, 3], [0, 6], [2, 6]],
  8: [[0, 0], [2, 0], [1, 1.5], [0, 3], [2, 3], [1, 4.5], [0, 6], [2, 6]],
  9: [[0, 0], [2, 0], [0, 2], [2, 2], [1, 3], [0, 4], [2, 4], [0, 6], [2, 6]],
  10: [[0, 0], [2, 0], [1, 1], [0, 2], [2, 2], [0, 4], [2, 4], [1, 5], [0, 6], [2, 6]],
};

// Where the pip columns and the top and bottom rows sit, in percent of the card, clear of the corner indices.
const PIP_X = [38, 50, 62];
const PIP_TOP = 16;
const PIP_BOTTOM = 84;

function Pips({ card }: { card: Card }) {
  return (PIPS[card.rank] ?? []).map(([column, row], i) => (
    <SuitIcon
      key={i}
      suit={card.suit}
      className={`absolute w-[16%] -translate-x-1/2 -translate-y-1/2 ${row > 3 ? "rotate-180" : ""}`}
      style={{ left: `${PIP_X[column]}%`, top: `${PIP_TOP + ((PIP_BOTTOM - PIP_TOP) * row) / 6}%` }}
    />
  ));
}

/** Index is a corner mark: the rank with the suit under it. The flipped one sits in the opposite corner upside down,
 * so the card reads the same either way up. */
function Index({ card, flipped = false }: { card: Card; flipped?: boolean }) {
  return (
    <span className={`absolute flex flex-col items-center gap-0.5 ${flipped ? "right-1 bottom-1 rotate-180" : "top-1 left-1"}`}>
      <span className="font-display text-base font-bold leading-none tracking-tighter">{RANKS[card.rank]}</span>
      <SuitIcon suit={card.suit} className="size-2.5" />
    </span>
  );
}

/** Back is a face-down card showing its grid letter. */
export function Back({ label, chosen }: { label: string; chosen: boolean }) {
  return (
    <div
      className={`grid aspect-[5/7] w-full place-items-center rounded-lg border-[3px] border-ink ${
        chosen ? "bg-sun shadow-[0_3px_0_var(--color-ink)]" : "bg-grape"
      }`}
      style={chosen ? undefined : { backgroundImage: "radial-gradient(var(--color-lilac-deep) 1.5px, transparent 1.5px)", backgroundSize: "10px 10px" }}
    >
      <span className="ink-text-sm font-display text-2xl font-bold text-card">{label}</span>
    </div>
  );
}

function SuitIcon({ suit, className, style }: { suit: Card["suit"]; className: string; style?: React.CSSProperties }) {
  return (
    <svg viewBox="0 0 100 100" className={className} style={style} fill="currentColor" aria-hidden>
      {suit === "diamonds" && <path d="M50 4 L88 50 L50 96 L12 50 Z" />}
      {suit === "hearts" && (
        <path d="M50 90 C22 68 6 52 6 32 C6 17 17 7 30 7 C39 7 46 12 50 20 C54 12 61 7 70 7 C83 7 94 17 94 32 C94 52 78 68 50 90 Z" />
      )}
      {suit === "spades" && (
        <path d="M50 4 C78 28 94 44 94 60 C94 74 84 82 72 82 C64 82 57 78 53 72 C54 82 58 90 65 96 L35 96 C42 90 46 82 47 72 C43 78 36 82 28 82 C16 82 6 74 6 60 C6 44 22 28 50 4 Z" />
      )}
      {suit === "clubs" && (
        <>
          <circle cx="50" cy="28" r="20" />
          <circle cx="27" cy="58" r="20" />
          <circle cx="73" cy="58" r="20" />
          <path d="M45 55 C45 74 41 87 33 96 L67 96 C59 87 55 74 55 55 Z" />
        </>
      )}
    </svg>
  );
}

/** parseCards reads cards written as in examples.json and the Go tests: a rank (A, 2-9, T, J, Q, K) then a suit
 * (c, d, h, s), separated by spaces. */
export function parseCards(text: string): Card[] {
  const suits = { c: "clubs", d: "diamonds", h: "hearts", s: "spades" } as const;
  return text.split(" ").map((card) => ({
    rank: "A23456789TJQK".indexOf(card.charAt(0)) + 1,
    suit: suits[card.charAt(1) as keyof typeof suits],
  }));
}
