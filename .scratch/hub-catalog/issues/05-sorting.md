# 05: Sort by Popular, Newest or Recently played

**What to build:** A Player chooses the order of the grid beside the Filters button.

**Blocked by:** 04

**Status:** resolved

- [x] A `Select` offers Popular (default), Newest and Recently played
- [x] Starting a Match, Single-player or in a Room, updates the Game's times played and last played in the same transaction
- [x] Every sort puts playable Games first and has a stable tie-break
- [x] Never-played Games come last under Recently played, checked on PostgreSQL
- [x] The sort is kept in the query string; reset keeps it, and it doesn't hide Live Now
- [x] Tests cover each sort and both ways of starting a Match

## Answer

Built on `feature/hub-catalog` in c22d437. The `ever_played` column was later moved into the games create migration.
