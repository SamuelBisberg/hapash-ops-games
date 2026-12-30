# 01: Games on the Hub

**What to build:** A Player opens the Hub and sees the Games as cards in Single-player and Multiplayer sections.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] A catalog in code holds each Game's permanent ID, name, section, minimum and maximum Players, duration, whether it requires sockets and whether it is playable
- [ ] Guests and logged-in Players see the five Games in the spec's table
- [ ] Coming-soon Games are marked and can't be opened
- [ ] `SOCKETS_ENABLED` is read at startup; a missing Reverb credential is logged by name; the environment example lists it
- [ ] A Game that requires sockets is left off while sockets are off
- [ ] Tests cover the list and the switch in each state

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
- No real Game requires sockets, so test the filtering with a made-up entry.
- Turn the switch off in `tests/tests.go`, whatever `.env` says.
