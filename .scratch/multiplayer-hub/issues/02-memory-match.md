# 02: Memory Match and Match records

**What to build:** A Player plays Memory Match from the Hub and sees their moves and time. The server holds the layout and records the Match.

**Blocked by:** 01

**Status:** ready-for-agent

- [ ] Playable by a Guest without a Nickname and by an Account
- [ ] The browser never receives the faces of hidden cards
- [ ] Flipping a matched or open card is refused, and two flips arriving together can't overwrite each other
- [ ] A refresh shows the same Match; a new Match abandons the unfinished one
- [ ] `matches` and `match_players` are added by forward-only migrations
- [ ] Deleting an Account unlinks its records and renames them "Deleted Player", a name nobody can take
- [ ] Feature tests and rules tests cover the above

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
- This ticket introduces the Game contract in the spec. Keep HTTP and database code out of the rules.
- Read time from the framework's clock, so tests can move it.
