// Every mascot animal and the pictures it has in public/mascot/<animal>/, with their pixel sizes so the browser
// reserves the space before they load. Poses and pairs are <name>.webp, cards <name>.png. An animal ships with
// whatever pictures are ready, the avatar at least; a picture it lacks is the duck's.

/** An animal alone in a pose; the names starting with "pair-" show it with its partner (the duck with the chick),
 * and "pair-crowd" three of it. */
export type Pose =
  | "wave"
  | "stand"
  | "peek"
  | "cheer"
  | "dizzy"
  | "crown"
  | "pair-talk"
  | "pair-peek"
  | "pair-cheer"
  | "pair-crowd"
  | "pair-dizzy"
  | "pair-hug";

type CardPicture = "card-jack" | "card-queen" | "card-king" | "card-ace-spades";

export type PictureName = Pose | CardPicture | "avatar";

type Sizes = Partial<Record<PictureName, [number, number]>>;

const DUCK = {
  avatar: [96, 96],
  wave: [398, 380],
  stand: [260, 248],
  peek: [252, 208],
  cheer: [268, 247],
  dizzy: [284, 224],
  crown: [262, 269],
  "pair-talk": [360, 264],
  "pair-peek": [360, 245],
  "pair-cheer": [360, 305],
  "pair-crowd": [360, 227],
  "pair-dizzy": [360, 239],
  "pair-hug": [360, 291],
  "card-jack": [136, 240],
  "card-queen": [140, 240],
  "card-king": [118, 240],
  "card-ace-spades": [167, 240],
} satisfies Record<PictureName, [number, number]>;

const ANIMALS: Record<string, Sizes> = {
  duck: DUCK,
  chick: { avatar: [96, 96] },
  "bearded-dragon": {
    avatar: [96, 96],
    wave: [347, 360],
    stand: [351, 360],
    peek: [360, 279],
    cheer: [302, 360],
    dizzy: [360, 264],
    crown: [304, 360],
    "pair-talk": [360, 340],
    "pair-peek": [360, 256],
    "pair-cheer": [360, 234],
    "pair-crowd": [360, 295],
    "pair-dizzy": [360, 226],
    "pair-hug": [360, 305],
    "card-jack": [120, 240],
    "card-queen": [120, 240],
    "card-king": [108, 240],
    "card-ace-spades": [120, 240],
  },
  "leopard-gecko": {
    avatar: [96, 96],
    wave: [340, 360],
    stand: [358, 360],
    peek: [360, 206],
    cheer: [308, 360],
    dizzy: [360, 230],
    crown: [309, 360],
  },
};

/** picture gives the animal's picture called name, or the duck's when the animal has none. */
export function picture(animal: string, name: PictureName): { src: string; width: number; height: number } {
  const own = Object.hasOwn(ANIMALS, animal) ? ANIMALS[animal]![name] : undefined;
  const from = own ? animal : "duck";
  const [width, height] = own ?? DUCK[name];
  return { src: `/mascot/${from}/${name}.${name.startsWith("card-") ? "png" : "webp"}`, width, height };
}
