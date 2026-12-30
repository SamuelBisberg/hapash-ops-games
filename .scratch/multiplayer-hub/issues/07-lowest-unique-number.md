# 07: Lowest Unique Number

**What to build:** 3 to 15 Players play 5 Rounds, picking in secret, and see who won.

**Blocked by:** 06

**Status:** resolved

- [x] One pick from 1 to 30 per Player per Round; a second pick or one outside the range is refused
- [x] No view carries another Player's pick while the Round is open
- [x] A Round ends when all have picked or time runs out, then shows the picks
- [x] The lowest number picked by exactly one Player scores
- [x] Most points wins, ties are shared, and no points is a draw
- [x] The default penalty is none; with lose, running out puts a Player out
- [x] The Match continues while 2 or more remain; a last one wins; all put out at once is a draw
- [x] Feature tests and rules tests cover scoring, hidden picks, both penalties and departures

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.

## Comments

For later tickets:

- **Rules:** `support/games/lowestuniquenumber.go`. A choice is the number picked, 1 to 30. A seat that is out (by time or by leaving) stays in the Match, can't pick, loses, and sees it through.
- **Screens (08):** `rooms/Show.tsx` picks the board by `match.game`, typed as `AnyMatch`. A new Game's board goes there.
- **Picking who plays (08):** Start needs 3, so a Room of 1 or 2 shows "Lowest Unique Number needs 3 Players." Up to 15 play, which is the Room's capacity.
- **Results (11):** more than one seat can have `won`, and in a Match that put everyone left out at once, those who went before have `lost` while the rest have `draw`. A drawn Match has no `won` seat.
- **Tests:** `lowestUniqueRoom`, `startLowestUnique`, `pickAll` and `boardOf` are in `tests/feature/lowest_unique_number_test.go`, `lowestUnique` and `pickRound` in `lowest_unique_number_rules_test.go`.
- **shadcn:** `table` is added.
