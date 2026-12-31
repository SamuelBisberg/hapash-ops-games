# 06: Time limit, penalty and leaving mid-Match

**What to build:** The Host sets how long a Turn or Round lasts and what running out costs. A Match can't be stalled.

**Blocked by:** 04, 05

**Status:** resolved

- [x] In the Lobby the Host picks 15, 30 or 60 seconds, and lose or no penalty; others see both
- [x] Defaults are 30 seconds, and lose for Tic-Tac-Toe; changing either resets Ready
- [x] The Match shows the seconds remaining
- [x] Lose: running out loses the Tic-Tac-Toe Match
- [x] No penalty: the Turn passes; three Turns in a row without a choice end in a draw
- [x] Leaving or going silent mid-Match loses, whatever the penalty
- [x] Overdue limits are applied before a Room is read or changed, and late choices are refused
- [x] A Match that everyone left is abandoned
- [x] Feature tests move the clock to cover each case

## Comments

For later tickets:

- **Game contract (07):** `State` now has `Expire(penalty)` and `Step()`. `Expire` ends the Turn or Round, and `Step` must go up whenever one ends, by a choice, an expiry or `Remove`, as that is what gives the next one the full limit. `Remove` must do nothing to a seat already out, as it is called for a gone Player on every look. Lowest Unique Number's default penalty is already set in the catalog.
- **Who may choose (07):** `ChooseInRoom` refuses anyone who isn't a member, such as a leaver waiting to be let back in. One the Host accepts while that Match still runs is a member again, so after `Remove` the rules themselves must refuse the seat.
- **Screens (07):** show `<TimeLeft seconds={match.seconds_left} />`, and post `step: match.step` with a choice, or a late one counts for the next Round.
- **Settling:** `settleMatch` (`actions/match_clock.go`) applies expiries and departures under the Room lock, from `takeOut`, so from every `FindRoom`. A seat whose Player has no `member` row has gone. Both are applied in the order they happened. If every seat has gone and no limit had ended the Match before the last of them went, it is `abandoned`; one a limit did end is `finished`.
- **Switching Game (08):** the defaults are `games.DefaultTimeLimit` and `Game.DefaultPenalty`. `actions.ChangeSettings` resets Ready.
- **Across Rooms (10, 11):** a Match moves on only when its Room is looked at, so one that nobody looks at stays `playing` past its `deadline`, and its result is recorded late.
- **Matches:** columns were added to the `rooms` and `matches` create migrations, so run `migrate:fresh`.
- **Tests:** `changeSettings` is in `tests/feature/room_settings_test.go`, `timedRoom` and `takeFor` in `room_time_limit_test.go`. A Match can no longer be left running for minutes: its Turns run out. `createRoom` now stops the clock, so joins order by arrival; `Travel` before a rejoin that must be the newest.
- **Review fixes:** tests stop the clock in `tests.New`, so only `Travel` moves time. The offered limits reach the browser as `time_limits`.
