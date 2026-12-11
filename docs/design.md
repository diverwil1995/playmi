# Visual design

How playmi looks on a phone. Statuses follow the rulebooks: **Decided** is settled, **Default** is the value to build
with and tune after playtesting, **Open** is undecided.

## Direction

| Topic | Rule | Status |
|---|---|---|
| Style | Cartoon stickers: every shape has a thick dark outline, corners are round, colors are saturated | Decided |
| Mascot | A white duck, joined by a yellow chick in Quack & Cluck, from the artwork the maintainer supplied; the pictures are used as they are, not redrawn | Decided |
| Backgrounds | Light: cream and lilac with a few lilac stars and yellow sparkles | Default |
| Dark mode | None: the stickers are drawn for a light background | Default |
| Language | One language across the whole interface, never mixed: Traditional Chinese by default, English when chosen in the footer; the phone remembers the choice | Decided |
| Display font | Titles, big buttons and badges use a Latin display font; Chinese display text falls back to the phone's own bold font for now | Default |
| Chinese display font | A rounded Chinese font (such as jf open huninn) subset to the characters in use | Open |
| Sound and music | See `docs/todo.md` | Open |

Every interface string lives in `frontend/messages/`, once per language (decision 11). Content is not interface
text: country names exist in both languages and the reveal shows the phone's own; quiz questions are Chinese only
for now. Nicknames are whatever players type.

## Tokens

Defined once in `frontend/app/globals.css`; components use the names, never the values.

| Name | Value | Use |
|---|---|---|
| ink | #24133F | Outlines, text, hard shadows |
| muted | #6A5A8C | Secondary text, section labels |
| cream | #FBF6EE | Page background |
| lilac | #F1E9FF | Page background, quiet surfaces |
| lilac-deep | #C9B8EF | Section label rules, stars |
| card | #FFFFFF | Cards |
| pop | #FF4F8B | Main action, option A |
| sun | #FFC83D | Question number, points, option B, first place, secondary buttons |
| mint | #2EC4A6 | Correct, timer, option C |
| sky | #4D8DFF | Option D |
| grape | #7B3FE4 | Rank badges |
| bad | #D92D4A | Errors, destructive actions |
| coral | #FF7A6B | Destructive buttons (leave, close, remove) before the confirming tap; armed, they turn bad |
| silver | #DFE6F5 | Second place |
| bronze | #F3A76F | Third place |

## Shapes

- Outline: 4px ink on cards, buttons, inputs and badges; 3px on small pills
- Corners: 28px on cards, fully round on buttons and pills
- Hard shadow: 6px straight down in ink, no blur. A pressed button sinks 4px and its shadow shrinks to 2px
- Highlight: one small white dot near the top left of a filled button
- Section labels: a short bold heading between two lilac rules, dividing a card without more boxes

## Type

| Role | Font | Notes |
|---|---|---|
| Display | Fredoka 700, self-hosted through `next/font` | White fill with an ink stroke drawn under it (`-webkit-text-stroke` with `paint-order: stroke fill`) |
| Body | System sans: PingFang TC, Noto Sans TC | Bold for questions and answers |

`next/font` downloads Fredoka at build time and serves it from playmi's own address, so phones never contact a font
service.

## Answers

Four options, each with its own color and a letter badge (A to D), so they differ by more than color. On the phone
they sit in a 2 by 2 grid in the lower half, within reach of a thumb.

## Mascot poses

Pictures live in `frontend/public/mascot/`, cut from the supplied sheet with a transparent background. They are
raster images: keep them at or below about twice their pixel size on screen.

| Picture | Screen |
|---|---|
| `duck-wave.png` | Home page and lobby, above the logo |
| `duck-stand.png` | Question announcement |
| `duck-peek.png` | Answer phase, peeking over the question card |
| `duck-cheer.png` | Reveal, correct answer |
| `duck-dizzy.png` | Reveal, wrong or no answer; ended screens |
| `duck-crown.png` | Final results, above first place |

Quack & Cluck's duck and chick come from a second sheet of six poses, cut the same way and scaled to 360px wide
for about 180px on screen. The fill started outside the outlines, so the white duck and the speech bubbles keep
their white.

| Picture | Screen |
|---|---|
| `pair-talk.png` | Home page card and rules screen: turned away from each other, each with a different speech bubble |
| `pair-peek.png` | Answer phase: the duck peeks from behind a blank card, the chick thinks |
| `pair-cheer.png` | Reveal, the viewer matched exactly one other: a high five |
| `pair-crowd.png` | Reveal, the viewer is in a group of 3 or more: three bored ducks |
| `pair-dizzy.png` | Reveal, lone or no answer: the chick squawks, the duck is baffled |
| `pair-hug.png` | End screen, best partners: cheek to cheek under a heart |

## Card pictures

Deja Poke's duck cards, cut from the maintainer's card designs: the card frame, corner marks and background were
removed so one picture serves every suit, and the frontend draws the rank and suit in two opposite corners, the bottom one upside down.
Each is 240px tall, quantized to 256 colors, for a card about 80px tall on screen.

| Picture | Card |
|---|---|
| `card-jack.png` | Every jack: a page duck with a feathered cap |
| `card-queen.png` | Every queen: a duck with a flower crown |
| `card-king.png` | Every king: a duck with a crown and ermine cape |
| `card-ace-spades.png` | The ace of spades only: a black knight duck with a sword |

## Motion

Short and only where it explains a change: a pressed button sinks, the timer bar shrinks. Everything respects
`prefers-reduced-motion`.
