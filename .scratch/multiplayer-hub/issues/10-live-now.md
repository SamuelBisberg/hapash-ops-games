# 10: The Live now list

**What to build:** The Hub lists the Matches being played, and a Player can ask to join one. A Host can hide their Room, and any Player can switch the list off.

**Blocked by:** 09

**Status:** resolved

- [x] Running Matches of shown Rooms appear with Game, Players, progress and score
- [ ] Tic-Tac-Toe shows the two Players' wins in that Room; Lowest Unique Number shows the Round and leader
- [x] The list carries no Room code and nothing secret
- [x] "Ask to join" creates a Join Request; a Guest gives a Nickname first
- [x] A request for a hidden, full or idle Room is refused, however it is sent
- [x] A Room is shown unless its Host hides it
- [x] A switch in the top bar, for Guests too, hides the list and is remembered in the browser
- [x] The Hub checks every 30 seconds
- [x] Feature tests cover what is listed, hidden Rooms and every refusal

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.

## Comments

The one box left open is half met: Tic-Tac-Toe shows its wins, and Lowest Unique Number's Round and leader wait for its rules (07).

For later tickets:

- **Lowest Unique Number (07):** `State.Summary()` now returns `games.Summary`, and the list takes everything Game-specific from it. Set `Progress` ("Round 2 of 5"), `Leaders` (the seats ahead, none while nobody has scored) and `Points`, and leave `RoomWins` false. Nothing in the Hub or its screen needs to change. The list names every seat of the Match, including any that are out.
- **Domain:** `actions/livenow.go` has `LiveNow`, `AskFromList`, `CheckRequest` and `SetListed`. `JoinRoom` and `AskFromList` share `actions.arrive`.
- **Asking from the list:** it goes by Room ID at `/live/{room}/join-request`, and its asker isn't told the code until the Host lets them in, or they could walk in between Matches. So they wait at that URL, not at `/rooms/{code}`. `rooms/Waiting.tsx` takes either `code` or `room`.
- **Hidden Rooms (11):** the column is `rooms.hidden`, false by default, so run `migrate:fresh`. The Lobby prop is `listed`.
- **Up to date (11):** `LiveNow` brings every listed Room with a running Match up to date, which can finish Matches. Call it before looking for new results.
- **The switch (11):** `useLiveView()` in `hooks/use-live-view.ts`. The Hub's 30-second poll is in `components/live-now.tsx`, which is only mounted while the switch is on, and reloads only `live`.
- **Flash:** a poll drops flash data, so `AppLayout` now holds on to the `notice` while the Player stays on the page. Errors from the list are under `live`.
- **Tests:** `liveRoom`, `liveNow`, `onlyLive` and `setListed` are in `tests/feature/live_now_test.go`, `askToJoin` and `liveRequestPath` in `live_requests_test.go`.
