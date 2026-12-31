# 03: Search from the app bar

**What to build:** A Player types in the app bar and the grid narrows to the Games whose name or description matches.

**Blocked by:** 01

**Status:** resolved

- [x] The model is searchable with the `database` engine over name and description
- [x] The search shows only on the Hub, with an icon and a clear button, and takes its own row on a phone
- [x] The grid follows the typing after a short pause
- [x] The search is kept in the query string, through a refresh or a shared link
- [x] Games that require sockets stay out of results while sockets are off
- [x] Nothing found shows a message and a way to reset
- [x] Live Now is hidden while a search is active; pop-ups and checks for news carry on
- [x] The Hub's checks for news keep the search
- [x] Tests cover matching by name and by description, no match, and sockets off

## Answer

Built on `feature/hub-catalog` in b185467.
