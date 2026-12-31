# The Hub catalog: search, filters, sorting and Favorites

Status: ready-for-agent

## Problem Statement

The Hub lists every Game in two fixed sections. A Player can't search for a Game, narrow the list to what fits their group and their spare time, see what others play most, or mark the Games they come back to. A card shows little and has no picture.

## Solution

The Hub becomes one grid of Game cards with pictures. A search bar sits in the app bar. Directly under it, a row holds a Filters button and a sort choice. The grid loads more Games as the Player scrolls. A Player with an Account marks Favorites with a heart, filters to them, and manages them in Settings.

## User Stories

### Cards

1. As a Player, I want each Game to have a picture and a one-line description, so that I can tell them apart.
2. As a Player, I want icons for the number of Players, the length and a need for sockets, so that I can compare Games at a glance.
3. As a Player, I want Coming soon Games marked and listed after the playable ones.

### Search

4. As a Player, I want to search by name or description from the app bar.
5. As a Player, I want the grid to follow what I type after a short pause, without pressing anything.
6. As a Player, I want to clear the search in one press.

### Filters and sort

7. As a Player, I want to filter by Single-player or Multiplayer.
8. As a Player, I want to filter to Games that work for a range of numbers of Players.
9. As a Player, I want to filter by length: up to 2 minutes, up to 5 minutes, or any.
10. As a Player, I want filters to combine.
11. As a Player, I want filters closed until I ask for them, with the number of active ones on the button.
12. As a Player on a phone, I want the filters in a drawer.
13. As a Player, I want to sort by Popular, Newest or Recently played.
14. As a Player, I want a clear message, and a way to reset, when nothing matches.
15. As a Player, I want a refresh or a shared link to show the same search, filters and sort.
16. As a Player, I want more Games to load as I scroll.

### Favorites

17. As a Player with an Account, I want to add and remove a Favorite with a heart on the card.
18. As a Player with an Account, I want to show only my Favorites.
19. As a Player with an Account, I want a Favorites section in Settings where I can remove them.
20. As a Guest who presses the heart, I want to be invited to log in or sign up.

### Live Now

21. As a Player, I want Live Now above the grid, so that an endless grid never pushes it out of reach.
22. As a Player who is searching or filtering, I want Live Now out of the way.

## Implementation Decisions

This replaces two decisions in the multiplayer spec: that the list of Games lives only in code, and its Hub layout.

### Data

See ADR 0003.

| Table | One row per | What it holds |
| --- | --- | --- |
| `games` | Game | permanent ID (unique), name, description, section, minimum and maximum Players, minutes, requires sockets, playable, times played, last played, timestamps |
| `favorites` | Account and Game | Account, Game; unique together |

- Both are new tables with their own create migrations.
- The catalog in code gains a description and a picture for each Game, used only to seed.
- A seeder, safe to run on each release as the Avatar seeder is, creates missing Games and overwrites only the columns code owns.
- The picture is stored with the media library, as Avatar pictures are, and added only to a Game that has none. Draw an original SVG illustration for each of the five Games.
- Deleting an Account deletes its Favorites.

### Search, filters and sort

- The model is searchable through the framework's search package with the `database` engine. Name and description are the searched text.
- Games that require sockets are left out of the query while sockets are off.
- Number of Players is a range. A Game matches if it takes any number in it: its minimum is at most the upper end and its maximum at least the lower end.
- A length filter leaves out Games whose length is unknown.
- "Needs sockets" is shown on the card and is not a filter.
- Every sort puts playable Games first, then orders by the chosen value, then by a stable tie-break.
- **Popular** (default): Matches ever started, by anyone, abandoned ones included.
- **Newest**: most recently added to the app.
- **Recently played**: latest Match start by anyone. Never-played Games come last; check this on PostgreSQL, which puts empty values first in a descending order.
- Times played and last played are updated in the same transaction that starts a Match.
- Search, filters and sort are in the query string. Unknown values fall back to the defaults.

### Infinite scroll

- `inertia.Scroll` over the search's simple pagination, 12 Games a page, with Inertia's `InfiniteScroll` component. Search has no cursor pagination.
- Changing the search, a filter or the sort starts again from the first page.
- The Hub's checks for news reload only the live list and results, and must not reset the loaded pages.
- With five Games, nothing scrolls yet. Test paging with made-up Games.

### Screen

- Restore the shadcn skill (listed in `skills-lock.json`) and load it first.
- Order: app bar with search, room-code field and account controls; the Filters and sort row; Live Now; the grid.
- The search shows only on the Hub. On a phone it takes its own row in the app bar.
- The search is debounced.

| Part | Component |
| --- | --- |
| Search | `InputGroup` with a search icon and a clear button |
| Filters, desktop | `Accordion` (add), closed by default, with Reset on the header row |
| Filters, phone | `Drawer` (add), closed by default |
| Sort | `Select` (add) |
| Filter choices | `ToggleGroup`; a two-thumb `Slider` for the number of Players, from 1 to 15 |
| Favorite | `Toggle` with a heart icon |
| Card | `Card` and `Badge` with lucide icons |
| Nothing found, loading | `Empty`, `Spinner` |

- Live Now is a compact strip. It is hidden while a search or filter is active; the sort doesn't count. Result pop-ups and checks for news carry on while it is hidden.
- The Live Now switch works as before.
- Settings gains a Favorites section listing them, each with a remove button. Adding happens on the Hub.

## Testing Decisions

- HTTP feature tests against a real refreshed database, checking what a Player would notice: the props for each search, filter and sort, the pages, and who may add or remove a Favorite.
- Test the seeder: a second run keeps an edited name and restores a changed player count.
- No browser tests. Check screens with the type check, lint and build, and by running the app at desktop and phone widths.

## Out of Scope

- The admin panel.
- Public likes or like counts.
- Popularity over a recent period.
- Another search engine.
- New Games.

## Further Notes

These were filled in while writing and were not discussed, so change any that are wrong:

- Wherever the app shows a Game's name or length (Rooms, Live Now, pop-ups), it reads the table, so that a later edit shows everywhere.
- A Coming soon Game can be a Favorite.
- "Number of Players" offers a range within 1 to 15; the full range means any.
- The filter by Favorites is not offered to Guests.
- A reset clears the search and filters and keeps the sort.
