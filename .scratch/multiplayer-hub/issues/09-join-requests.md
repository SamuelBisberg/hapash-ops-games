# 09: Join Requests during a Match

**What to build:** Someone arriving while a Match is running asks the Host to join, and plays the next one if accepted.

**Blocked by:** 04, 05

**Status:** ready-for-agent

- [x] By code or link during a Match, a Join Request is created instead of joining
- [x] The Host is shown the request wherever they are in the Room, and accepts or declines
- [x] An accepted Player waits and plays from the next Match; members see that they join
- [x] A declined Player is told
- [x] A full Room and a removed Player are refused
- [x] A new Host inherits pending requests, and a request lapses when its Player goes
- [x] Feature tests cover each outcome, and that only the Host can answer

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.

## Comments

For later tickets:

- **Statuses:** `requested` and `declined` are new. `actions.inOrWaiting` (members and requesters) is who checks in, lapses when silent and holds a Nickname. A requester takes no place in the Room; capacity is checked again on accept.
- **Joining:** `actions.JoinRoom` makes a Join Request while a Match is running and somebody is in the Room, and otherwise a member. `actions/joinrequests.go` has the rest. Accepting sets `joined_at` then, so the Player is the newest in the Room.
- **Ask to join (10):** `JoinRoom` lets a Player straight in between Matches, so the list's request has to refuse that (and a hidden Room) under the same Room lock. Full Rooms and removed Players are already refused.
- **Mid-Match (06):** someone who leaves and returns while the Match still runs now makes a Join Request, but `ChooseInRoom` doesn't check membership, so their seat can still choose until leaving takes it out.
- **Emptied Room:** when no member is left, the pending requests lapse (status `lapsed`) and each requester is told, on `rooms/Join` or, from the list, on the Hub. Nobody comes in without a Host's answer. A lapsed Player can join or ask again.
- **Screens (06, 07):** the match branch of `rooms/Show.tsx` is now a fragment: the board, then `Newcomers` and the Host's `JoinRequests`, below so the board doesn't move. `rooms/Waiting.tsx` is what a requester polls.
- **Tests:** `lateArrival`, `answer`, `requestPath`, `assertRequests` and `playOut` are in `tests/feature/room_join_requests_test.go`.
- **Flaky order:** on the WSL development machine the wall clock steps back about 1.5 s every 30 s, so a test that lists a Lobby in joining order now and then fails.
- **Review fixes:** a Player who left a running Match and was accepted back holds no seat in it, so they are listed as joining the next one.
