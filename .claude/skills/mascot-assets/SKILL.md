---
name: mascot-assets
description: Turn the maintainer's Gemini pictures of a mascot animal (poses, avatar, pairs, Deja Poke card halves) into the files playmi serves, with scripts/make-mascot.py. Use whenever the maintainer hands over or points to generated mascot pictures for playmi, such as "here are the new pictures" or a folder of Gemini_Generated_Image files.
---

# Mascot assets

The maintainer draws each animal in Gemini with the prompts in `docs/mascot-prompts.md` and judges the style
themselves. This skill does the rest: sorts the pictures, processes them, and shows the result.

## 1. Sort the pictures

Downloads are named `Gemini_Generated_Image_<id>.jpeg` and say nothing about what they show, and the folder often
holds other projects' pictures too. Make one labeled contact sheet of the candidates (newest first, about 220px
each, file name under each) and read it. Then, for each picture, decide:

- which animal it is, and its NAME from the prompts: `wave`, `stand`, `peek`, `cheer`, `dizzy`, `crown`, `avatar`,
  `pair-talk` and the other pairs, or `jack`, `queen`, `king`, `ace-spades` (chest-up halves above a line)
- skip character sheets (two standing views side by side), pictures for other projects, and photos

When two pictures could be the same NAME, or an animal has no agreed name yet, list them and ask instead of
choosing. Animal names in file names are lowercase English with hyphens, such as `bearded-dragon`.

## 2. Process

One run per animal, into a folder in the scratchpad, never straight into `frontend/public/`:

```bash
uv run scripts/make-mascot.py <scratch> <animal> wave=<file> stand=<file> ... jack=<file>
```

Quote arguments whose file names have spaces, such as `"cheer=Gemini_Generated_Image_x (1).jpeg"`. The script's
header lists what it does to each kind of picture.

## 3. Check

Read `<animal>-preview.png`: each duck picture sits above the new one, on lilac so holes in a white character show. Look for
holes or leftover white around the outline, a line left at a card's seam, a card cut so high that its costume is
gone (rerun that card as `jack:1.2=<file>`), an avatar not cut at the chest like the bearded dragon's or whose chest
shows the circle through it, and an avatar that cannot be told apart at 36px.

- What the picture shows is wrong (colors, features, pose): the maintainer asks Gemini again; do not repaint it
- The script stops with a message: pass the message on, it says what to ask Gemini for
- Gemini changed how it draws something the script relies on: fix the script, so the next animal works too

## 4. Report

Show the preview and list each output file with its size. Copying the files into `frontend/public/mascot/<animal>/`, with their sizes in `frontend/app/mascots.ts`, and
wiring them into the games is a separate change; ask before doing it.
