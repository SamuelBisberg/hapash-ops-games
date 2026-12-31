# HapashOps Games

An internal office gaming app for quick individual breaks and team play.

## Language

**Player**:
Anyone playing in the app, with or without an Account.
_Avoid_: User

**Guest**:
A Player without an Account, known only by a Nickname. A Guest can browse and play everything.
_Avoid_: Anonymous user, visitor

**Account**:
A lasting identity that anyone can sign up for, which keeps a Player's stats, streaks, leaderboard places and Favorites.
_Avoid_: Profile, membership

**Nickname**:
The name a Player is shown by. No two Accounts share one, ignoring upper and lower case. A Guest can't take an Account's Nickname, and no two Players in a Room share one.
_Avoid_: Username, display name

**Avatar**:
The picture a Player is shown by, chosen from a set the app provides. Every Player has one: an Account keeps it, and a Guest has it for the visit.
_Avoid_: Profile picture, photo

**Hub**:
The home of the app, where Players find games.
_Avoid_: Dashboard, lobby

**Game**:
Something that can be played from the Hub. It is either a Single-player Game or a Multiplayer Game.

**Favorite**:
A Game that a Player with an Account has marked to find again. It is private to that Player.
_Avoid_: Like, bookmark

**Single-player Game**:
A Game one Player plays alone.
_Avoid_: Solo game

**Multiplayer Game**:
A Game that Players play together in a Room, with a set minimum and maximum number of them.
_Avoid_: Team game

**Room**:
A group of Players gathered under a short code to play Multiplayer Games, one Game at a time. It stays together from one Match to the next.
_Avoid_: Session, party

**Lobby**:
A Room's waiting screen between Matches, where Players wait for the Host to start the next one.
_Avoid_: Waiting room

**Host**:
The Player in charge of a Room, who sets the time limit and its penalty, starts each Match and can remove Players. When the Host leaves, the Player who has been in the Room longest takes over.
_Avoid_: Owner, admin

**Join Request**:
A Player's ask to the Host to join a Room while a Match is running. An accepted Player plays from the next Match.

**Penalty**:
What running out of time costs a Player, chosen by the Host: losing the Match, or nothing.

**Live Now**:
The Hub's list of the Matches being played.
_Avoid_: Feed, live view

**Match**:
One play of a Game from start to result.
_Avoid_: Round, session

**Turn**:
One Player's chance to choose while the others wait.

**Round**:
One step of a Match in which every Player chooses at once.

**Code**:
The row of coloured pegs hidden in a Code Breaker Match, which the Player has to find.
_Avoid_: Secret, combination

**Guess**:
One row of pegs a Player tries against the Code.

**Clue**:
What a Guess reveals: how many pegs are the right colour in the right place, and how many more are the right colour in the wrong place.
_Avoid_: Feedback, hint
