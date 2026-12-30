# 03: Create and join a Room

**What to build:** A Player picks a Multiplayer Game, gets a Room with a code and a link, and others join it. The Lobby updates by polling.

**Blocked by:** 01

**Status:** ready-for-agent

- [ ] The creator is Host; a Room holds up to 15 Players
- [ ] Joining works by link and by typing the code on the Hub, in any case
- [ ] A Guest is asked for a Nickname, remembered for the session; an Account uses its own
- [ ] An Account's Nickname (for a Guest) and one already in the Room are refused, ignoring case
- [ ] Codes have 5 characters without look-alikes; wrong-code attempts are throttled
- [ ] Wrong code, closed Room and full Room each give a clear message
- [ ] A refresh puts a Player back without joining twice
- [ ] The Lobby shows Players, Host, code and link, and updates every 1 to 2 seconds
- [ ] Feature tests cover joining and every refusal

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
