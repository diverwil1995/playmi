# Room

A room is where friends gather: the owner creates it and shows the QR code, everyone else joins with a nickname
and an avatar, the owner picks a game in the lobby and starts it. Players return as the same player after a
reload or a dropped connection, and the room outlives any match.

## Sub-features

- R1 Create a room: home, create, profile form, lobby with the room code and the QR code
- R2 Join with the link the QR code holds (`/play?code=<code>`)
- R3 Join by typing the room code on the home page
- R4 The next room remembers the nickname and avatar
- R5 A nickname already in the room (ignoring case) is explained
- R6 Lobby: the owner picks the game, everyone sees the choice; only the owner can start, remove and close
- R7 A reloaded phone returns as the same player, also in the middle of a match
- R8 Opening the room in a second tab ends the first tab, which does not try to reconnect
- R9 Leaving: two taps, back home, out of the room for good (decision 13)
- R10 The owner removes a player, who sees why
- R11 The owner closes the room for everyone
- R12 A closed or unknown room code says so
- R13 After a match the owner starts the next one or returns everyone to the lobby. Not driven: a whole match takes minutes; backend/internal/room tests cover the lobby rule.
- R14 A phone that joins during a match watches as a spectator and plays from the next one (decision 10). Not driven: no test written yet.
- R15 The owner role passes on after 60 seconds offline or at once on leaving (decision 12). Not driven: the 60 second grace; backend/internal/room owner tests cover it.

## How to get to it (player's view)

- R1: home `create`
- R2: scan the QR code (`qr`) on the owner's lobby, which opens `/play?code=<code>`
- R3: home `code` field and `enter`
- R4: create or join a second room on the same phone
- R6: the lobby, after joining
- R9 to R11: the bottom of the lobby: `leave`, `kick-<name>` beside each member (owner only), `close-room` (owner only)
- R12: a link to a room that is gone

## Driving it

Preconditions: none for R1 to R5 and R12; the rest need `twoPhonesInARoom` (Alice owns, Bob joined).

- R1: `create` -> URL `/play?code=dddd` -> `join-title`; fill `name`, pick `avatar-<animal>` (such as `avatar-chick`), `join` -> `room-code`, `qr`
- R2: open `/play?code=<code>` -> same join form -> owner sees `t("room.members", { online: 2 })`
- R3: `code` filled, `enter` -> `join-title` -> as R1
- R4: after R1, home `create` again -> `name` already filled, the same `avatar-<animal>` has `aria-pressed=true`
- R5: join with "ALICE" when Alice is in -> `error` is `t("error.name_taken")`
- R6: owner has `game-<id>` buttons (`aria-pressed` on the chosen one), `start`, `close-room`; others see
  `selected-game`, `t("room.waitOwner")` and none of those controls. On localhost the owner sees `localhost-warning`
- R7: during a quiz question, Bob picks `option-2`, reloads -> `quiz-answer` again, `option-2` still pressed,
  Alice still sees `t("quiz.answered", { answered: 1, online: 2 })`
- R8: a second page in Bob's context opens the room -> it shows `room-code`; the first shows `ended` =
  `t("conn.replaced")` and still does after 2 seconds
- R9: `leave` -> text becomes `t("room.confirm")` -> `leave` again -> URL `/`; owner's `members` has one item;
  reopening the link shows `join-title`
- R10: Bob has no `kick-Alice`; Alice taps `kick-Bob` twice -> Bob's `ended` = `t("conn.removed")`
- R11: `close-room` twice -> every phone `ended` = `t("conn.closed")`; reopening shows `t("conn.notFound")`
- R12: `/play?code=0000` -> `ended` = `t("conn.notFound")`
- R13: after a match ends, the owner sees `start` and `lobby` under the final ranking

## Gotchas

- Bob is a separate browser context; a second page in the same context shares his cookie (that is how R8 works)
- Codes start at 1000, so 0000 is never a room; R12 relies on that
- The localhost warning is expected in tests; on a LAN address it must not appear
- Leaving frees the nickname and kills the cookie: after R9 the same phone joins as a new member
