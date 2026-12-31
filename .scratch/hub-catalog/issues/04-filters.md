# 04: Filters under the app bar

**What to build:** A Player opens a Filters button under the app bar and narrows the grid by type, number of Players and length.

**Blocked by:** 03

**Status:** resolved

- [x] Type (Single-player or Multiplayer), number of Players (a range within 1 to 15) and length (up to 2 min, up to 5 min, any) combine with each other and with the search
- [x] A length filter leaves out Games whose length is unknown
- [x] The panel is closed by default: an `Accordion` on desktop, a `Drawer` on a phone
- [x] The button shows how many filters are active
- [x] Filters are kept in the query string, and unknown values fall back to the defaults
- [x] Reset clears the search and filters
- [x] Live Now is hidden while a filter is active
- [x] Tests cover each filter, a combination and an unknown value

## Answer

Built on `feature/hub-catalog` in 1939dbe. Later changed at the user's request: the panel is an Accordion with a Reset on its header, and the number of Players is a range Slider.
