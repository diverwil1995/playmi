# Mascot prompts

Prompts for drawing new animal mascots and player avatars in Gemini with the saved custom style `@playmi_sticker`,
so every animal matches the duck. The poses mirror the duck pictures in `docs/design.md`.

## Creating the style (once, done)

In a new chat, upload the duck's six pose pictures (`wave.webp` and the others in `frontend/public/mascot/duck/`) and paste:

```
Create an illustration style from these images and name it playmi_sticker.

Rules:
- Lines: thick, hand-drawn outlines in #24133F (dark purple), even weight, rounded ends
- Fill: soft flat color with a light watercolor wash; no gradient shading, no realistic texture
- Face: big round black eyes with one white highlight; pink blush #F7A8A8 on both cheeks
- Body: round and chubby, big head and small body, short rounded limbs
- Ground: a light lilac oval shadow #D8CEE6 under the character, and no other background
- Emotion marks: simple line symbols; yellow #FFC83D for joy or surprise (short lines, four-pointed stars),
  purple #7B3FE4 for confusion or dizziness (question mark, spiral)
- Always a plain white background, the character centered with space around it

Palette: outline #24133F, blush #F7A8A8, shadow #D8CEE6, joy marks #FFC83D, confusion marks #7B3FE4.
Confirm you have saved these rules; apply them whenever I use @playmi_sticker.
```

`#24133F`, `#FFC83D` and `#7B3FE4` are the interface tokens ink, sun and grape, so the mascots match the buttons and
text. When the style drifts, add the best new picture to it: "Add this image to the playmi_sticker style's
references."

## One animal

Use one new chat per animal. Send the character sheet first, changing only `[yellow bearded dragon]`; once it looks
right, send the seven prompts below in the same chat, one at a time and unchanged. To fix a picture, reply in the
chat with what to change; if a pose drifts from the sheet, reply "Keep the colors and features of the character
sheet and draw it again", or upload the sheet again.

### Character sheet

```
@playmi_sticker Draw a character sheet for a new character.

Character: [yellow bearded dragon]

Design the character yourself: choose its main color, two or three features that make it recognizable at a glance,
and the color details. Its body and head-to-body ratio match the duck in the references: round, chubby and cute.
Layout: the same character standing twice side by side, front view and side view facing left, relaxed with a calm
expression, on a plain white background.

After drawing, list the character's design in text: main color (hex), secondary colors, and each feature. I will ask
you to draw this character in many poses next, and every picture must match this design exactly.
```

### wave: home page and lobby

```
@playmi_sticker Draw the character from the sheet we settled on in this pose, keeping its colors, features and
proportions exactly the same:

Body turned sideways, walking toward the left, one front limb raised high and waving hello, mouth open in a smile,
one foot stepping forward.
Three short yellow lines in the top left corner, like a burst of excitement.
A light lilac oval shadow under the feet, plain white background, only this one character.
```

### stand: question announcement

```
@playmi_sticker Draw the character from the sheet we settled on in this pose, keeping its colors, features and
proportions exactly the same:

Standing sideways facing left, a calm and slightly curious expression, as if listening closely.
Two short purple lines in front of its mouth.
A light lilac oval shadow under the feet, plain white background, only this one character.
```

### peek: answer phase

```
@playmi_sticker Draw the character from the sheet we settled on in this pose, keeping its colors, features and
proportions exactly the same:

The character peeks up from behind a table: only the top half of its head and the tips of both front limbs show,
the limbs resting on the table edge, eyes looking up, curious.
The bottom of the picture is one straight horizontal line (the table edge); nothing is drawn below it, and the body
is cut off at that line.
A purple question mark in the top right corner.
No ground shadow, plain white background, only this one character.
```

The straight bottom edge matters: on screen the picture sits on the top edge of the question card.

### cheer: correct answer

```
@playmi_sticker Draw the character from the sheet we settled on in this pose, keeping its colors, features and
proportions exactly the same:

Facing the front, both front limbs raised high above the head in a cheer, eyes closed in two upward curves, mouth
wide open, both feet slightly off the ground in a jump.
A few short yellow sparkle lines in the top right corner.
A light lilac oval shadow under the feet, plain white background, only this one character.
```

### dizzy: wrong or no answer, ended screens

```
@playmi_sticker Draw the character from the sheet we settled on in this pose, keeping its colors, features and
proportions exactly the same:

The character has fainted: its whole body flopped forward on the ground, chin on the floor, front limbs spread at
its sides, eyes drawn as two X marks.
A purple spiral above its head.
A light lilac shadow under the body, plain white background, only this one character.
```

### crown: final results, first place

```
@playmi_sticker Draw the character from the sheet we settled on in this pose, keeping its colors, features and
proportions exactly the same:

A small yellow crown on its head, both front limbs spread wide, jumping happily, eyes closed in two upward curves,
looking proud.
Two yellow four-pointed stars on the left side.
A light lilac oval shadow under the feet, plain white background, only this one character.
```

### Avatar

```
@playmi_sticker Draw a player avatar of the character from the sheet we settled on, keeping its colors and features
exactly the same:

Framed like the attached avatar, a portrait photo: the head, the neck, the shoulders and the top of the chest,
facing the viewer, a happy expression.
The body ends across the chest in one gently rounded edge drawn with the same dark outline, so the bust is closed.
The whole character inside the picture, nothing touching any edge, with white space all around and below the chest.
No ground shadow, no emotion marks, no accessories.
A simple, clear silhouette that is still recognizable as this animal when shrunk to about 36px.
Square picture, plain white background.
```

Attach `frontend/public/mascot/bearded-dragon/avatar.webp` with the prompt: its framing is the one every avatar
follows, so the bust is cut at the same place on every animal. The outline along the chest keeps a white chest from
being removed with the background. The background stays white because `frontend/app/avatar.tsx` draws a colored
circle behind each animal; `scripts/make-mascot.py` fits the whole bust inside that circle and stops when the
character touches the picture's edge.

## After downloading

- Before downloading, turn off the visible watermark in Gemini under Settings > Media Watermark; the invisible
  SynthID mark stays and does not matter here
- Check each animal in Gemini: outline color and weight match the duck, blush and eye highlights are there, and the
  six poses keep the same colors and features
- Hand the downloads to Claude: the `mascot-assets` skill sorts them and runs `scripts/make-mascot.py`, which removes
  the white background and writes 360px WebP poses and pairs, 96px WebP avatars and the cards, plus a preview

## Pairs

Quack & Cluck shows two mascots together: the main animal (the duck) and a partner (the chick). Draw the pairs in the
same chat as the main animal, after its poses, so its character sheet is already there. If you start a new chat,
upload both character sheets first.

### Partner character sheet

Send one of the two. For a new partner, change only `[orange hamster]`:

```
@playmi_sticker Draw a character sheet for a partner to the character we settled on.

Partner: [orange hamster]

Design the partner yourself: choose its main color and two or three recognizable features, with colors that stand
apart from the main character so the two never blend together. It is a little smaller than the main character, with
the same round, chubby proportions.
Layout: the main character and the partner standing side by side, main character on the left, both in front view,
relaxed, on a plain white background.

After drawing, list the partner's design in text: main color (hex), secondary colors, and each feature. Every
picture of the two together must match both designs exactly.
```

For an animal you have already drawn, upload its character sheet and send:

```
@playmi_sticker The uploaded picture is the partner for the character we settled on in this chat. Draw the two
standing side by side, main character on the left, both in front view, relaxed, on a plain white background, keeping
both characters' colors, features and proportions exactly the same.
```

### Pair poses

Send these one at a time and unchanged. "The main character" and "the partner" refer to the two sheets.

#### pair-talk: rules screen

```
@playmi_sticker Draw the main character and the partner together, keeping both characters' colors, features and
proportions exactly as in their sheets:

The two stand back to back, turned away from each other, each looking off to its own side with a stubborn look.
Each has a white speech bubble above it with a different simple picture inside (no letters or words), so they are
clearly saying different things. The main character is on the left.
A purple question mark between the two bubbles, short yellow lines at the outer edges.
A light lilac oval shadow under them, plain white background, only these two characters.
```

#### pair-peek: answer phase

```
@playmi_sticker Draw the main character and the partner together, keeping both characters' colors, features and
proportions exactly as in their sheets:

A large blank white card stands upright in the middle: a rounded rectangle with the same thick outline and one short
purple horizontal line in its center. The main character hides behind its left edge, only one side of its face and
one front limb showing, peeking out. The partner stands to the right of the card, frowning and thinking hard.
A purple question mark and short yellow lines above the partner.
A light lilac oval shadow under them, plain white background, only these two characters.
```

#### pair-cheer: matched exactly one other player

```
@playmi_sticker Draw the main character and the partner together, keeping both characters' colors, features and
proportions exactly as in their sheets:

A high five: the two jump toward each other and slap their raised front limbs together above their heads, eyes
closed in upward curves, mouths wide open laughing. The main character is on the left.
Short yellow burst lines above the spot where their limbs meet.
A light lilac oval shadow under each one, plain white background, only these two characters.
```

#### pair-crowd: matched in a group of three or more

```
@playmi_sticker Draw three copies of the main character, without the partner, keeping its colors, features and
proportions exactly as in its sheet:

The three are packed close together, one in front in the middle and two behind it on each side, all with
half-closed, bored eyes and flat mouths, unimpressed to be in such a big group.
Three dark purple dots in a row above them, like a pause in a conversation.
A light lilac oval shadow under them, plain white background, only these three characters.
```

#### pair-dizzy: lone answer or no answer

```
@playmi_sticker Draw the main character and the partner together, keeping both characters' colors, features and
proportions exactly as in their sheets:

The partner is on the left, squawking loudly: eyes squeezed shut like > and <, mouth wide open, one front limb
raised. The main character is on the right, baffled: round open eyes, one front limb touching its cheek, not sure
what just happened.
Short yellow lines in the top left corner, next to the partner.
A light lilac oval shadow under each one, plain white background, only these two characters.
```

#### pair-hug: end screen, best partners

```
@playmi_sticker Draw the main character and the partner together, keeping both characters' colors, features and
proportions exactly as in their sheets:

The two stand cheek to cheek in a hug, front limbs around each other, eyes closed in happy upward curves, smiling.
The main character is on the left.
A pink heart above them, between their heads, and a few yellow four-pointed stars around them.
A light lilac oval shadow under them, plain white background, only these two characters.
```

Scale the pairs to 360px wide like the duck and chick pictures, and name them `pair-talk.webp` and so on, in the main
animal's folder.

## Deja Poke cards

The jack, queen and king, and the ace of spades, show the main animal in costume. Like printed face cards, each
picture is two-headed: the top half is the character from the chest up and the bottom half is the same half turned
180 degrees. Image models rarely draw that symmetry cleanly, so ask only for the top half; `scripts/make-mascot.py`
turns a copy and joins the two, which keeps both halves identical. Draw the cards in the same chat as the main
animal.

The frontend draws the rank and suit in the corners, so the pictures carry no frame, corner marks, letters or suits.

#### card-jack: every jack

```
@playmi_sticker Draw the character we settled on as the jack of a deck of cards, keeping its colors, features and
proportions exactly the same:

Chest-up portrait facing the front (head, shoulders and upper chest only), dressed as a royal page: a red and purple cap with a big white feather, a red
jacket with purple trim and one gold button. One front limb raised to its cheek, a cheerful face.
The picture is cut off by one straight horizontal line at the chest, with nothing below it.
No frame, no letters, no card suits, no ground shadow, plain white background, only this one character.
```

#### card-queen: every queen

```
@playmi_sticker Draw the character we settled on as the queen of a deck of cards, keeping its colors, features and
proportions exactly the same:

Chest-up portrait facing the front (head, shoulders and upper chest only), wearing a crown of small pink and white flowers with green leaves, and a pink
ribbon bow at the neck with a round red jewel in its center. One front limb raised to its cheek, a gentle smile.
The picture is cut off by one straight horizontal line at the chest, with nothing below it.
No frame, no letters, no card suits, no ground shadow, plain white background, only this one character.
```

#### card-king: every king

```
@playmi_sticker Draw the character we settled on as the king of a deck of cards, keeping its colors, features and
proportions exactly the same:

Chest-up portrait facing the front (head, shoulders and upper chest only), wearing a gold crown with a red jewel and a red royal cape with a white ermine
collar with black spots, fastened with a gold brooch. One front limb raised to its cheek, a proud, dignified face.
The picture is cut off by one straight horizontal line at the chest, with nothing below it.
No frame, no letters, no card suits, no ground shadow, plain white background, only this one character.
```

#### card-ace-spades: the ace of spades only

```
@playmi_sticker Draw the character we settled on as the ace of spades of a deck of cards, keeping its features and
proportions exactly the same but recoloring its body in a dark charcoal black, as a black knight:

Chest-up portrait facing the front (head, shoulders and upper chest only), wearing a silver knight's helmet with the visor open so the face shows, a big
purple plume on the helmet and a purple cape. One front limb holds a small silver sword upright, a brave face.
The picture is cut off by one straight horizontal line at the chest, with nothing below it.
No frame, no letters, no card suits, no ground shadow, plain white background, only this one character.
```

Download the four halves as they are, line included, and run the script; its header says how. It cuts off the line,
removes the white background, joins each half with a copy turned 180 degrees, and writes 240px tall, 256-color
pictures named `card-jack.png` and so on, plus a preview with the duck cards above the new ones. Check
the preview before using the pictures: the script stops or warns when a picture is not what it expects, but only
the preview shows whether the character looks right.

## Continuing in a new chat

None of the pose, pair or card prompts names the animal: each refers to the character sheet earlier in the chat. To
continue an animal in a new chat, upload its character sheet and send this first, then any of the prompts above:

```
@playmi_sticker The uploaded picture is the character sheet of the character we settled on. Every picture I ask for
next shows this character, keeping its colors, features and proportions exactly the same.
```
