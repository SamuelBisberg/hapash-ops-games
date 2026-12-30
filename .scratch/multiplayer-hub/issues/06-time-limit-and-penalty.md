# 06: Time limit, penalty and leaving mid-Match

**What to build:** The Host sets how long a Turn or Round lasts and what running out costs. A Match can't be stalled.

**Blocked by:** 04, 05

**Status:** ready-for-agent

- [ ] In the Lobby the Host picks 15, 30 or 60 seconds, and lose or no penalty; others see both
- [ ] Defaults are 30 seconds, and lose for Tic-Tac-Toe; changing either resets Ready
- [ ] The Match shows the seconds remaining
- [ ] Lose: running out loses the Tic-Tac-Toe Match
- [ ] No penalty: the Turn passes; three Turns in a row without a choice end in a draw
- [ ] Leaving or going silent mid-Match loses, whatever the penalty
- [ ] Overdue limits are applied before a Room is read or changed, and late choices are refused
- [ ] A Match that everyone left is abandoned
- [ ] Feature tests move the clock to cover each case
