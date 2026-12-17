# Site

The pages around the rooms: the home page footer switches the language and the mascot theme, and links to the changelog and the
privacy policy, and to the game rules (D8 in deja-poke.md). Each choice and "seen" mark is kept on the phone.

## Sub-features

- S1 Traditional Chinese by default; the footer switches the whole interface to English, and the phone keeps the choice (decision 11)
- S2 The changelog link is marked until the changelog has been opened
- S3 The privacy policy page, in the chosen language
- S4 The duck theme by default; the footer switches every mascot picture and the Deja Poke cards to the bearded
  dragon and back, and the phone keeps the choice. The button shows the animal it switches to

## How to get to it (player's view)

- S1: home footer `language`
- S2: home footer `changelog-link`, marked with `changelog-new`
- S3: home footer `privacy-link`
- S4: home footer `theme`, its `data-theme` the theme it switches to

## Driving it

Preconditions: a new phone.

- S1: home -> `create` is `t("home.create.button")`, `html[lang=zh-TW]` -> `language` -> `create` is
  `translate("en", "home.create.button")`, `html[lang=en]` -> reload, still English -> `language` again, back to Chinese
- S2: `changelog-new` visible -> `changelog-link` -> `changelog` list has items -> home -> `changelog-new` gone
- S3: `privacy-link` -> `privacy` has an h1; in English its text is `privacy.en.json` `title`
- S4: home wave picture is `/mascot/duck/` -> `theme` -> `/mascot/bearded-dragon/` -> reload, still the dragon ->
  `theme` again, back to the duck

## Gotchas

- The language, the theme and the changelog mark live in the phone's storage: each test starts from a new context, so a
  check that passes only after another test ran is wrong
- Every string exists in both languages, but quiz questions are Chinese only for now; that is not a mixed interface
