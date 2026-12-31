# 01: Games on the Hub

**What to build:** A Player opens the Hub and sees the Games as cards in Single-player and Multiplayer sections.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] A catalog in code holds each Game's permanent ID, name, section, minimum and maximum Players, duration, whether it requires sockets and whether it is playable
- [x] Guests and logged-in Players see the five Games in the spec's table
- [x] Coming-soon Games are marked and can't be opened
- [x] `SOCKETS_ENABLED` is read at startup; a missing Reverb credential is logged by name; the environment example lists it
- [x] A Game that requires sockets is left off while sockets are off
- [x] Tests cover the list and the switch in each state

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
- No real Game requires sockets, so test the filtering with a made-up entry.
- Turn the switch off in `tests/tests.go`, whatever `.env` says.

## Comments

For later tickets:

- **Catalog:** `support/games` has `games.All`, a constant per ID and `Catalog.Offered(sockets)`. In the app, use `services.From(ctx).OfferedGames()`, not `games.All`, to decide what can be created or opened, and check `Playable` too.
- **Sockets:** `services.From(ctx).Sockets` is true when `SOCKETS_ENABLED` is on and the Reverb ID, key and secret are set. It doesn't change `BROADCAST_CONNECTION`.
- **Hub:** the `games` prop is typed in `resources/js/types/games.ts`. `components/game-card.tsx` has no action yet, so add one for playable Games (a `CardFooter` or similar). shadcn `badge` is added.
- **Tests:** `socketsSwitchedOn` and `withASocketGame` (a made-up Game that requires sockets) are in `tests/feature/sockets_test.go`. `withASocketGame` works by replacing `services.From(client.Context()).Games`. Adding or changing a real Game means updating `theFiveGames` in `games_test.go`.
