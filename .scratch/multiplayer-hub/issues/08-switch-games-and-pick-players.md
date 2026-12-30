# 08: Switch Games and pick who plays

**What to build:** The Host changes the Room's Game between Matches, and picks who plays when there are more members than the Game takes.

**Blocked by:** 07

**Status:** ready-for-agent

- [ ] Only the Host switches, between Matches, to a playable Game that is offered
- [ ] Switching resets Ready and puts time limit and penalty to the new Game's defaults
- [ ] With more members than the maximum, the Host picks who plays; those waiting longest are preselected
- [ ] Start needs the Players picked to be ready, not the others
- [ ] With fewer than the minimum, Start is unavailable and the reason is shown
- [ ] The others see that they wait for the next Match, and don't see the board
- [ ] Feature tests cover switching both ways and picking

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
