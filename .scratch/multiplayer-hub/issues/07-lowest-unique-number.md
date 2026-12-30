# 07: Lowest Unique Number

**What to build:** 3 to 15 Players play 5 Rounds, picking in secret, and see who won.

**Blocked by:** 06

**Status:** ready-for-agent

- [ ] One pick from 1 to 30 per Player per Round; a second pick or one outside the range is refused
- [ ] No view carries another Player's pick while the Round is open
- [ ] A Round ends when all have picked or time runs out, then shows the picks
- [ ] The lowest number picked by exactly one Player scores
- [ ] Most points wins, ties are shared, and no points is a draw
- [ ] The default penalty is none; with lose, running out puts a Player out
- [ ] The Match continues while 2 or more remain; a last one wins; all put out at once is a draw
- [ ] Feature tests and rules tests cover scoring, hidden picks, both penalties and departures

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
