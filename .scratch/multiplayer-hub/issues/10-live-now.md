# 10: The Live now list

**What to build:** The Hub lists the Matches being played, and a Player can ask to join one. A Host can hide their Room, and any Player can switch the list off.

**Blocked by:** 09

**Status:** ready-for-agent

- [ ] Running Matches of shown Rooms appear with Game, Players, progress and score
- [ ] Tic-Tac-Toe shows the two Players' wins in that Room; Lowest Unique Number shows the Round and leader
- [ ] The list carries no Room code and nothing secret
- [ ] "Ask to join" creates a Join Request; a Guest gives a Nickname first
- [ ] A request for a hidden, full or idle Room is refused, however it is sent
- [ ] A Room is shown unless its Host hides it
- [ ] A switch in the top bar, for Guests too, hides the list and is remembered in the browser
- [ ] The Hub checks every 30 seconds
- [ ] Feature tests cover what is listed, hidden Rooms and every refusal

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
