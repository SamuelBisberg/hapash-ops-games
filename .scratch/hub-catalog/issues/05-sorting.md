# 05: Sort by Popular, Newest or Recently played

**What to build:** A Player chooses the order of the grid beside the Filters button.

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] A `Select` offers Popular (default), Newest and Recently played
- [ ] Starting a Match, Single-player or in a Room, updates the Game's times played and last played in the same transaction
- [ ] Every sort puts playable Games first and has a stable tie-break
- [ ] Never-played Games come last under Recently played, checked on PostgreSQL
- [ ] The sort is kept in the query string; reset keeps it, and it doesn't hide Live Now
- [ ] Tests cover each sort and both ways of starting a Match
