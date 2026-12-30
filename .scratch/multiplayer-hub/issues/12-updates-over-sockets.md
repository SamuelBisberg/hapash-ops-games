# 12: Live updates over sockets

**What to build:** With sockets on, Rooms and the Hub change as soon as someone acts, served by this app's own Reverb server.

**Blocked by:** 08, 11

**Status:** ready-for-agent

- [ ] Every change to a Room, its Match or the live list sends an update that says only that something changed
- [ ] Updates are sent at once after the change is saved, without the queue; a failure doesn't fail the request
- [ ] The browser connects only when sockets are on, and fetches its own view on an update
- [ ] A browser whose socket isn't connected polls; a connected one still checks in often enough not to count as gone
- [ ] With sockets off, no Room of a Game that requires them can be created or opened
- [ ] `reverb:start` has its own dev script, and the README and environment example explain running it on the server
- [ ] Feature tests cover what is broadcast and that nothing secret is in it

## Notes

- Read the ADR on live updates first.
- `laravel-echo` and `pusher-js` are only the client libraries for the protocol. They must connect to our own server.
- The browser should learn whether sockets are on from the server, so one build works either way.
- Don't add `reverb:start` to the existing `dev` script: it exits without credentials, which stops every process.
