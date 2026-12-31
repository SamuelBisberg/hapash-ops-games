# 04: Filters under the app bar

**What to build:** A Player opens a Filters button under the app bar and narrows the grid by type, number of Players and length.

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] Type (Single-player or Multiplayer), number of Players (a range within 1 to 15) and length (up to 2 min, up to 5 min, any) combine with each other and with the search
- [ ] A length filter leaves out Games whose length is unknown
- [ ] The panel is closed by default: an `Accordion` on desktop, a `Drawer` on a phone
- [ ] The button shows how many filters are active
- [ ] Filters are kept in the query string, and unknown values fall back to the defaults
- [ ] Reset clears the search and filters
- [ ] Live Now is hidden while a filter is active
- [ ] Tests cover each filter, a combination and an unknown value
