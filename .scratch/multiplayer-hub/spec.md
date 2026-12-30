# Games on the Hub, Rooms, Matches and Live Now

Status: ready-for-agent

## Problem Statement

The Hub is empty. A Player with a few minutes to spare has nothing to play, alone or with colleagues, no way to gather a group around a Game, and no way to see that others are playing. Nothing records what was played.

## Solution

The Hub lists the Games in two sections, Single-player and Multiplayer. A Host creates a Room, others join with a short code or a link, they press Ready in the Lobby and the Host starts a Match. The Room stays together and can switch to another Game. A "Live now" list on the Hub shows the Matches being played, from which a Player can ask to join, and a pop-up announces each result.

The server holds all game rules and state. The browser only sends a Player's choices and shows what that Player may see. Every Match is recorded.

## User Stories

### The Hub

1. As a Player, I want the Games split into Single-player and Multiplayer sections, so that I can find the kind of break I want.
2. As a Player, I want each Game to show how many Players it takes and how long it lasts, so that I can pick one that fits.
3. As a Player, I want Games that aren't built yet marked as coming soon, so that I don't try to open them.
4. As a Player, I want to type a Room code on the Hub, so that I can join a colleague who told me the code.

### Single-player

5. As a Player, I want to play Memory Match without an Account or a Nickname, so that I can start at once.
6. As a Player, I want to see my moves and time when I finish, so that I know how I did.
7. As a Player, I want a refresh to keep my Memory Match where it was.

### Rooms and the Lobby

8. As a Player, I want to create a Room for a Multiplayer Game, so that I can gather people around it.
9. As a Guest, I want to create or join a Room with only a Nickname.
10. As a Player, I want a clear message when a code is wrong or the Room is closed or full.
11. As a Player, I want to see who is in the Room and who is ready, without refreshing.
12. As a Host, I want to start once enough Players are there and ready.
13. As a Host, I want to set the time limit and what running out costs, so that the Match suits the group.
14. As a Player, I want to see those settings before I press Ready.
15. As a Host, I want to switch the Room to another Game, so that we don't need a new Room.
16. As a Host with more Players than the Game takes, I want to pick who plays.
17. As a Host, I want to remove a Player.
18. As a Player, I want to leave, and the Host role to pass on if the Host leaves.

### Late arrivals

19. As a late arrival, I want to ask to join while a Match is running and play the next one.
20. As a Host, I want to be told about a Join Request wherever I am in the Room, and to accept or decline it.
21. As a Player in a Room, I want to see who joins the next Match.
22. As a late arrival who is declined, I want to be told.

### Matches

23. As a Player, I want to see whose Turn it is, or that a Round is open, and how much time is left.
24. As a Player, I want the server to refuse a choice that isn't allowed, so that nobody can cheat from the browser.
25. As a Player, I want my secret pick hidden until the Round ends.
26. As a Player, I want a refresh or a dropped connection to put me back in my place.
27. As a Player, I want to see the result and return to the Lobby for a rematch.

### Seeing what is being played

28. As a Player on the Hub, I want a list of the Matches being played, with the Players and the score so far.
29. As a Player, I want to ask to join one of them, so that I don't need the code.
30. As a Host, I want to hide my Room from that list, so that we can play privately.
31. As a Player on the Hub, I want a pop-up when a Match ends.
32. As a Player, I want one switch that hides the list and the pop-ups, so that the Hub stays quiet when I want it to.

### Records and operation

33. As the product owner, I want every Match recorded, so that stats and leaderboards can be built later.
34. As a Player who deletes my Account, I want my name removed from past Matches.
35. As the operator, I want one setting that turns sockets on.
36. As the operator, I want everything self-hosted or standard AWS.

## Implementation Decisions

### Games

The list of Games lives in code. Each entry has a permanent ID, name, section, minimum and maximum Players, duration, whether it requires sockets, and whether it is playable. An ID is stored in records, so it is never renamed or reused.

| Game | Section | Players | Duration | This build |
| --- | --- | --- | --- | --- |
| Memory Match | Single-player | 1 | 2 min | Playable |
| Code Breaker | Single-player | 1 | | Coming soon |
| Tic-Tac-Toe | Multiplayer | 2 | 1 min | Playable |
| Lowest Unique Number | Multiplayer | 3–15 | 3 min | Playable |
| Chess | Multiplayer | 2 | | Coming soon |

None of them requires sockets.

### Rules on the server

- Each playable Game implements one server-side contract: begin with the given seats, apply a seat's choice, apply an expired time limit, remove a seat, give one seat's view, give the public summary for the live list, and report results. It knows nothing about HTTP, the database or how updates reach browsers.
- A browser never receives the stored state. Hidden cards and others' picks of an open Round are in no view.
- The state refers to Players by seat number, never by Nickname.
- A choice is applied in a database transaction that locks the Match.

### Data

| Table | One row per | What it holds |
| --- | --- | --- |
| `rooms` | Room | code, Game ID, Host, time limit, penalty, shown on the live list, whether the Host left a place open, last activity, when closed |
| `room_players` | Player in a Room | Account or Guest key, Nickname, status (requested, member, declined, lapsed, left, removed), ready, picked to play, joined, last seen |
| `matches` | Match | Game ID, Room (empty for Single-player), state as JSON, time limit, penalty, deadline, started, ended, finished or abandoned |
| `match_players` | Player in a Match | Account (empty for a Guest), Guest key, Nickname at the time, seat, score, won, lost or draw |

- Records are never deleted when a Room closes.
- A Player is recognised by their Account when logged in, and otherwise by a random key in their session.
- No migrations that add or alter columns: a column goes into the migration that creates its table, and a development database is rebuilt with `migrate:fresh`. A new table gets its own create migration.

### Rooms

- A Room holds up to 15 Players, whatever Game is chosen.
- A code is 5 characters without look-alikes, accepted in any case, unique among open Rooms. Wrong-code attempts are throttled.
- A Nickname follows the Account rules (2 to 24 characters, compared ignoring case). A Guest can't take an Account's Nickname.
- Only the Host switches Game, between Matches, and only to a playable Game that is offered.
- When the Room has more members than the Game takes, the Host picks who plays. Those waiting longest are preselected. A place the Host leaves open stays open.
- Start needs at least the Game's minimum, and every Player who will play must be ready. Ready resets after each Match, and when the Game, time limit or penalty changes.
- A Player has gone after pressing Leave, or after about 2 minutes without their browser checking in.
- When the Host goes, the Player who has been in the Room longest becomes Host.
- A Room closes after an hour in which no Player did anything. Automatic check-ins don't count.

### Join Requests

- Between Matches, someone with the code or link joins straight away.
- While a Match is running, joining creates a Join Request, from the code, the link or the live list. The Host accepts or declines. An accepted Player waits in the Room and plays from the next Match. There are no spectators.
- The Host sees requests everywhere in the Room, in a Match too, whatever their Live Now switch says. A new Host inherits pending requests. When no member is left they lapse, and their Players are told.
- Members see who joins the next Match.

### Time limit and penalty

- The Host chooses 15, 30 or 60 seconds per Turn or Round, and the penalty: lose, or no penalty. The default is 30 seconds, with lose for Tic-Tac-Toe and no penalty for Lowest Unique Number.
- Lose: the Player is out of the Match.
- No penalty: Tic-Tac-Toe passes the Turn, Lowest Unique Number skips the pick.
- Leaving or going silent mid-Match loses, whatever the penalty.
- Single-player Games have no time limit.
- No queue worker or scheduler is needed. The server applies whatever is overdue before it reads or changes a Room, and the browser checks back when its countdown ends. The browser is told the seconds remaining.

### Game rules

- **Memory Match:** 16 cards, 8 pairs, laid out by the server. A move is two flips. A pair that doesn't match stays visible until the next flip. Fewer moves is better, then less time.
- **Tic-Tac-Toe:** a random Player starts the first Match between two Players, and they alternate on rematches. Draws are allowed.
- **Lowest Unique Number:** 5 Rounds. Each Player secretly picks 1 to 30. A Round ends when all have picked or time runs out. The lowest number picked by exactly one Player scores a point. Most points wins, ties are shared, and a Match with no points is a draw.

### Live Now

- "Live now" lists the running Matches of Rooms that are shown: Game, Players, progress and score. For Tic-Tac-Toe the score is the two Players' wins in that Room so far. For Lowest Unique Number it is the Round and the leader.
- A Room is shown unless its Host hides it. A hidden Room's results are not announced either, and neither, ever, is a Match that ended while its Room was hidden.
- "Ask to join" creates a Join Request. A request from the live list to a Room that is hidden, full or between Matches is refused.
- The list and the pop-ups never carry a Room code.
- A pop-up on the Hub announces each finished Match, such as "Dana won Tic-Tac-Toe" or "Noa finished Memory Match in 12 moves". Abandoned Matches are not announced.
- One switch in the top bar hides the list and the pop-ups. It is for Guests too and is remembered in the browser.

### Updates

- See the ADR on live updates. Polling is the default: a Room every 1 to 2 seconds, the Hub every 30 seconds.
- `SOCKETS_ENABLED` is the switch. Sockets are on only when it is enabled and the Reverb ID, key and secret are set; a missing one is logged by name. The framework's feature flag package is not used, because it stores the first answer in the database.
- With sockets on, an update on a public channel says only that something changed, for a Room and for the Hub. It is sent at once, after the change is saved, without the queue. A failure to send doesn't fail the request.
- A browser whose socket isn't connected polls until it is.

### Accounts

- Deleting an Account removes its link from its records and renames them "Deleted Player". Nobody can take that name.

### Frontend

- Load the shadcn skill before designing or building a screen.
- Hub layout, top to bottom: the top bar with the room-code field, the Live Now switch and the account controls; Single-player cards; Multiplayer cards; "Live now". One column on a phone.
- Card for Games, Badge for Player counts and "Coming soon", Switch for showing Live Now, Sonner for pop-ups.

## Testing Decisions

- The main seam is HTTP feature tests through the framework's test client against a real refreshed database, as the existing tests do.
- Each Game's rules are also tested directly through the Game contract.
- A good test checks what a Player would notice: the page and its props, errors, redirects, the records that matter and the updates broadcast.
- Time limits and departures are tested by moving the test client's clock, so the app reads time from the framework's clock. Broadcasts are tested with the broadcast fake.
- No browser tests are added. Screens are checked with the type check, lint and build, and by running the app with two browsers.

## Out of Scope

- Playing Code Breaker or Chess.
- Screens for history, personal bests, streaks and leaderboards.
- Games that depend on reflexes or fast movement.
- Spectators and chat.
- Sockets on a serverless deployment, and a socket server across several machines.
- Replaying a Match move by move.

## Further Notes

These were filled in while writing and were not discussed, so change any that are wrong:

- With more members than the Game takes, only the Players picked to play need to be ready. Pressing Start counts as the Host being ready.
- Switching Game puts the time limit and penalty back to that Game's defaults.
- With no penalty, three Tic-Tac-Toe Turns in a row without a choice end the Match as a draw, so that it can't run for ever.
- Lowest Unique Number continues while at least 2 Players remain; a last one wins. If all remaining Players are put out in the same Round, it is a draw.
- A removed Player can't rejoin that Room or ask to.
- Starting a new Memory Match abandons the unfinished one.
- Room codes have 5 characters, and wrong guesses are throttled.
- A hidden Room is also left out of the pop-ups.
