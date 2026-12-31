# 01: Games from a table, in one grid

**What to build:** A Player opens the Hub and sees every Game in one grid of cards with a picture, a description and icons, below Live Now. The cards come from a seeded `games` table.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] A `games` table and model hold the columns in the spec, linked to the catalog in code by permanent ID
- [x] The catalog in code gains a description and an original SVG illustration for each of the five Games
- [x] The seeder creates missing Games with their pictures, overwrites only the columns code owns, and is safe to run again
- [x] One grid replaces the two sections, with playable Games first
- [x] Cards show the picture, name, description, and icons for Players, length and a need for sockets; Coming soon Games are marked and can't be opened
- [x] Games that require sockets are left off while sockets are off
- [x] Live Now is a compact strip above the grid, and its switch and pop-ups work as before
- [x] Tests cover the list, and that a second seeding keeps an edited name and restores a changed player count

## Notes

- Read ADR 0003 first.
- Restore the shadcn skill (listed in `skills-lock.json`) and load it before building screens.
- Follow the Avatar seeder and `models/avatar.go` for the picture.
- Existing tests need the Games seeded. `theFiveGames` in `games_test.go` and `withASocketGame` in `sockets_test.go` rely on the catalog in code.

## Answer

Built on `feature/hub-catalog` in 9108131.
