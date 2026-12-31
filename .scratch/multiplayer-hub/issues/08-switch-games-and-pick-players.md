# 08: Switch Games and pick who plays

**What to build:** The Host changes the Room's Game between Matches, and picks who plays when there are more members than the Game takes.

**Blocked by:** 07

**Status:** resolved

- [x] Only the Host switches, between Matches, to a playable Game that is offered
- [x] Switching resets Ready and puts time limit and penalty to the new Game's defaults
- [x] With more members than the maximum, the Host picks who plays; those waiting longest are preselected
- [x] Start needs the Players picked to be ready, not the others
- [x] With fewer than the minimum, Start is unavailable and the reason is shown
- [x] The others see that they wait for the next Match, and don't see the board
- [x] Feature tests cover switching both ways and picking

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.

## Comments

For later tickets:

- **Switching:** `PUT /rooms/{code}/game` calls `actions.SwitchGame`. `actions.RoomGames` is what a Room can be set to, and `room.games` sends it to the Host between Matches. The control is in `components/match-settings.tsx`.
- **Picking:** `actions/roompicks.go` has `Playing` and `PickPlayers` (`PUT /rooms/{code}/picks`, the whole list each time). `room_players.picked` is in the create migration, so run `migrate:fresh`. It is a plain yes or no, beside `rooms.picks_open`: a pick that leaves a place open sets it, and then nobody is filled in, newcomers included, so Start waits for the Host. Otherwise those who have waited longest fill any place a picked Player left. A pick is forgotten with Ready, when a Match starts or the Game changes.
- **Waiting longest:** worked out from the Room's Matches, not stored. A Player waits from coming into the Room, and again from the end of each Match they play.
- **Sockets (12):** switching and picking change the Room, as Ready does. `rooms/Waiting.tsx` now reloads `game` as well as `request`.
- **Tests:** `switchGame` is in `tests/feature/room_games_test.go`; `crowdedRoom`, `comeIn`, `pick`, `assertPlaying` and `playToTheEnd` in `room_picks_test.go`.
