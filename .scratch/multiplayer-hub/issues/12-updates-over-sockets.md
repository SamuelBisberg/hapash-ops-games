# 12: Live updates over sockets

**What to build:** With sockets on, Rooms and the Hub change as soon as someone acts, served by this app's own Reverb server.

**Blocked by:** 08, 11

**Status:** resolved

- [x] Every change to a Room, its Match or the live list sends an update that says only that something changed
- [x] Updates are sent at once after the change is saved, without the queue; a failure doesn't fail the request
- [x] The browser connects only when sockets are on, and fetches its own view on an update
- [x] A browser whose socket isn't connected polls; a connected one still checks in often enough not to count as gone
- [x] With sockets off, no Room of a Game that requires them can be created or opened
- [x] `reverb:start` has its own dev script, and the README and environment example explain running it on the server
- [x] Feature tests cover what is broadcast and that nothing secret is in it

## Notes

- Read the ADR on live updates first.
- `laravel-echo` and `pusher-js` are only the client libraries for the protocol. They must connect to our own server.
- The browser should learn whether sockets are on from the server, so one build works either way.
- Don't add `reverb:start` to the existing `dev` script: it exits without credentials, which stops every process.

## Comments

For later work:

- **Sending:** `actions/updates.go` has `roomChanged` (the Room's screens and the Hub), `lobbyChanged` (the Room's alone) and `hubChanged`. A new action that changes anything on a screen calls one inside its transaction: it goes out on commit, and a failure is only reported. Never call one for a check-in, or browsers would make each other reload for ever.
- **Listening:** `useUpdates(channel, reloadOptions, pollEvery)` in `resources/js/hooks/use-updates.ts`. It reloads on an update, polls until the socket is subscribed and then only every 30 seconds, and runs its own reloads one at a time. The Hub passes no `pollEvery` and keeps its 30-second `usePoll`.
- **Channels:** `events.RoomChannel(id)` and `events.HubChannel`, both public, so an update carries nothing.
- **Tests:** with sockets on, call `broadcasttest.New` (or `listenForUpdates` in `tests/feature/live_updates_test.go`) before anything changes, or each change waits 2 seconds for a socket server that isn't there.
- **Socket-only Games:** `offered` in `actions/rooms.go` keeps their Rooms shut while sockets are off. None exists yet.
