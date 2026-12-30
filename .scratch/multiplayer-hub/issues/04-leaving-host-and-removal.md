# 04: Leaving, Host handover, removal and closing

**What to build:** A Player leaves or goes silent and the Room carries on. The Host can remove a Player, and idle Rooms close.

**Blocked by:** 03

**Status:** resolved

- [x] A Leave button takes a Player out
- [x] About 2 minutes without the browser checking in counts as gone
- [x] When the Host goes, the Player longest in the Room takes over
- [x] Only the Host removes Players; a removed Player can't rejoin that Room
- [x] A Room closes after an hour in which no Player did anything; check-ins don't count
- [x] Deleting an Account takes it out of its Rooms and renames its records
- [x] No queue worker or scheduler is needed
- [x] Feature tests move the clock

## Notes

- Browsers slow timers in background tabs, sometimes to once a minute. Don't shorten the 2 minutes.

## Comments

For later tickets:

- **Up to date (06):** `bringUpToDate` in `actions/room_presence.go` applies silent Players and idle closing, under the Room lock and in its own transaction. `actions.FindRoom` calls it, so every Room request starts from it. Add overdue time limits and mid-Match departures there, locking the Room before the Match.
- **Departures (06):** leaving, going silent and removal go through `takeOut`. Deleting an Account doesn't: it marks the rows `left` and unlinks them, leaving neither Account nor Guest key on `room_players` or `match_players`. So compare a Match's seats with the Room's members rather than hooking each way of going.
- **Mid-Match (06):** until then, a running Match whose Player has gone stays `playing` and blocks Start. The Match screen has no Leave button; `components/leave-room-button.tsx` can go there. The Host can't remove from that screen either, and removal is a departure too.
- **Activity:** any request but a GET, from a member, through `FindRoom`, restarts the hour, and so does joining in `JoinRoom`. New Room actions only need to go through `FindRoom`.
- **Order (08):** `RoomPlayers`, and so `Playing` and Host handover, order by `joined_at`. A Player who comes back gets their row again, at the end of the line and not ready.
- **Statuses (09):** `member`, `left`, `removed`. `takeSeat` revives any row of the Player's, and `JoinRoom` refuses only `removed` ones first.
- **Closed Rooms (10):** a Room closes only when next looked at, and its Match may still say `playing`. A list across Rooms has to leave out idle ones itself or bring them up to date.
- **Locks:** `lockRoom` locks by ID. `lockOpenRoom` (`actions/roommatches.go`) also refuses a closed Room and lists its members.
- **Matches:** columns were added to the `rooms` and `room_players` create migrations, so run `migrate:fresh`.
- **Tests:** `playerPath` and `leave` are in `tests/feature/room_leaving_test.go`, `checkInFor` in `room_closing_test.go`. The `RoomPlayer` and `Room` factories set the times that keep them present and open.
- **Review fixes:** the Host now removes from the Match screen too, where they see the Players card (`components/room-players.tsx`) in place of `Newcomers`. The dialog warns that a playing member loses the Match.
