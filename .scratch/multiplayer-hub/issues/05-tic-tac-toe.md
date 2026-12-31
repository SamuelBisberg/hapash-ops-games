# 05: Play Tic-Tac-Toe in a Room

**What to build:** Two Players press Ready, the Host starts, they play in Turns, see the result and return to the Lobby.

**Blocked by:** 02, 03

**Status:** resolved

- [x] Players set and unset Ready; Start counts as the Host's Ready
- [x] Only the Host starts, with 2 Players, both ready
- [x] The server decides Turns, wins and draws, and refuses a choice out of Turn, on a taken square or from someone not in the Match
- [x] A random Player starts first, and two Players alternate on rematches
- [x] The result is shown and recorded, and Ready resets
- [x] Feature tests and rules tests cover a win, a draw and every refusal

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.

## Comments

For later tickets:

- **Domain:** `actions/roommatches.go` has `SetReady`, `StartRoomMatch`, `ChooseInRoom`, `RoomMatch` (the latest that isn't abandoned), `Playing` (who of the members plays) and `CheckStart` (why Start is refused). `actions.members` is now `membersOf`.
- **Player activity (04):** Ready, start and choice are Player actions, so they must count against the hour of idleness. A Player who rejoins should come back with `ready` false.
- **Who plays (08):** `Playing` takes the longest in the Room, by `room_players` ID. Make it read the Host's pick. Ready is reset when a Match starts, and can't be set while one is running.
- **Turn order:** seats are in Turn order, so seat 0 starts (and is X). `orderTurns` handles any two-Player Match.
- **Time limit (06):** `ticTacToeState.Expire` does nothing yet. `ticTacToeState.Remove` already gives the Match to the other seat, but nothing calls it: leaving mid-Match has to. `actions.Choose` locks only the Match.
- **Matches:** `matches.room_id` is in the create migration, so run `migrate:fresh`.
- **Screens:** `rooms/Show.tsx` shows `room.match` until the Player presses "Back to Lobby" (not remembered across a refresh), and only Tic-Tac-Toe's board so far: pick the board by `match.game` when adding one (07). `components/next-match.tsx` has Ready and Start.
- **Refusals:** `rooms.TurnedAway` sends a Player who can't get into a Room to the Hub. Errors are keyed `ready`, `start` and `choice`.
- **Tests:** `ticTacToeRoom`, `newMatch`, `takeInTurns` and `matchIn` are in `tests/feature/room_matches_test.go`.
