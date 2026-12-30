# 02: Memory Match and Match records

**What to build:** A Player plays Memory Match from the Hub and sees their moves and time. The server holds the layout and records the Match.

**Blocked by:** 01

**Status:** resolved

- [x] Playable by a Guest without a Nickname and by an Account
- [x] The browser never receives the faces of hidden cards
- [x] Flipping a matched or open card is refused, and two flips arriving together can't overwrite each other
- [x] A refresh shows the same Match; a new Match abandons the unfinished one
- [x] `matches` and `match_players` each have a create-table migration
- [x] Deleting an Account unlinks its records and renames them "Deleted Player", a name nobody can take
- [x] Feature tests and rules tests cover the above

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
- This ticket introduces the Game contract in the spec. Keep HTTP and database code out of the rules.
- Read time from the framework's clock, so tests can move it.

## Comments

For later tickets:

- **Game contract:** `games.Rules` and `games.State` are in `support/games/rules.go`. A Game's rules are the `Rules` field of its catalog entry, so set it when writing them. A choice is one number. `Refusal` is the error for a choice that isn't allowed, worded for the Player.
- **Matches:** `actions/matches.go`. `actions.Choose` locks the Match, applies the choice and records the results, and `actions.MatchView` gives a seat's view. `startMatch` seats any number of Players in the order given.
- **Columns still to add** to `2026_12_30_000010_create_matches_table`: the Room (05), then time limit, penalty and deadline (06). Then run `migrate:fresh`.
- **Account deletion:** `actions.DeleteAccount` locks the Account, renames its records to `models.DeletedPlayer` and deletes it in one transaction. Rename other tables' records there, before the delete. `rules.Nickname` already refuses the name.
- **Records:** `match_players` holds either `user_id` or `guest_key`. A Guest's Memory Match records the Nickname their session holds, if any, unless an Account has taken it since. None is ever asked for.
- **Flips:** the cards of a pair that didn't match count as open, so they are refused until another card has been flipped.
- **Tests:** `withAnUnshuffledDeck` (in `tests/feature/memory_match_test.go`) lays the cards out in pairs. It replaces `services.From(client.Context()).Games`, as `withASocketGame` does, so only the latter of the two calls holds.
- **Review fixes:** `CurrentMatchPlayer` is gone. `actions.CurrentSinglePlayerMatch` and `StartSinglePlayerMatch` take an `actions.Player`, and `actions.OnlySeat` is their seat. Who a place or seat belongs to is `models.Identity`. `factories.Match` and `factories.MatchPlayer` exist.
