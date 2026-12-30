# 05: Play Tic-Tac-Toe in a Room

**What to build:** Two Players press Ready, the Host starts, they play in Turns, see the result and return to the Lobby.

**Blocked by:** 02, 03

**Status:** ready-for-agent

- [ ] Players set and unset Ready; Start counts as the Host's Ready
- [ ] Only the Host starts, with 2 Players, both ready
- [ ] The server decides Turns, wins and draws, and refuses a choice out of Turn, on a taken square or from someone not in the Match
- [ ] A random Player starts first, and two Players alternate on rematches
- [ ] The result is shown and recorded, and Ready resets
- [ ] Feature tests and rules tests cover a win, a draw and every refusal

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
