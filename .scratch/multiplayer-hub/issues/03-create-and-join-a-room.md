# 03: Create and join a Room

**What to build:** A Player picks a Multiplayer Game, gets a Room with a code and a link, and others join it. The Lobby updates by polling.

**Blocked by:** 01

**Status:** resolved

- [x] The creator is Host; a Room holds up to 15 Players
- [x] Joining works by link and by typing the code on the Hub, in any case
- [x] A Guest is asked for a Nickname, remembered for the session; an Account uses its own
- [x] An Account's Nickname (for a Guest) and one already in the Room are refused, ignoring case
- [x] Codes have 5 characters without look-alikes; wrong-code attempts are throttled
- [x] Wrong code, closed Room and full Room each give a clear message
- [x] A refresh puts a Player back without joining twice
- [x] The Lobby shows Players, Host, code and link, and updates every 1 to 2 seconds
- [x] Feature tests cover joining and every refusal

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.

## Comments

For later tickets:

- **Domain:** `actions/rooms.go` has `CurrentPlayer(r)` (who the request is from), `FindRoom(r, code)` (throttled; returns whether the Player is in it), `JoinRoom`, `RoomPlayers` and the `Refusal` messages. Only `status = member` counts as being in a Room.
- **Identity:** `actions.CurrentMatchPlayer` now builds on `CurrentPlayer`, so an Account or else the Guest key is decided in one place.
- **Rejoining:** `room_players` is unique on Room and Account, and on Room and Guest key. A Player who left and comes back needs their row updated, which `JoinRoom` doesn't do yet. A removed Player needs refusing there too.
- **Columns:** only those this ticket reads exist. Add the rest (ready, picked, joined, last seen, last activity, time limit, penalty, shown) to the two create migrations. `rooms.host_id` is a `room_players` ID without a foreign key, and `closed_at` already works: a closed Room turns everyone away.
- **Joining:** `GET /rooms/{code}` never joins, so a poll can't put back a Player who has gone. It shows the Lobby to members and `rooms/Join` to everyone else.
- **Lobby:** `pages/rooms/Show.tsx` polls the `room` prop every 1.5 s, in background tabs too. Each Player has an `id` (the `room_players` ID), `host` and `you`.
- **Tests:** `createRoom`, `joinRoom`, `typeCode` and `assertLobby` are in `tests/feature/rooms_test.go`; `roomWithCode`, `closedRoom`, `fill` and `assertSentToTheHub` in `room_refusals_test.go`. Factories: `factories.Room`, `factories.RoomPlayer`.
- **Built assets:** once `public/build` exists, tests of a page missing from its manifest fail with a 500. Run `bun run build` again after adding or merging a page.
