# The games table holds metadata, and code holds the rules

The Hub has to search, filter and sort Games, and an admin panel will later edit how they are presented, but a Game's rules are Go code and can't live in a row. Code stays the source of which Games exist, and a seeder copies each one into a `games` table, linked to its rules by its permanent ID. We rejected keeping the list only in code (nothing to search or edit) and defining Games only in the database (a row could promise a Game that no code can run).

## Consequences

- Each column has one owner. Type, minimum and maximum Players, whether sockets are required and whether it is playable follow code, and every seeding overwrites them. Name, description, length and picture are seeded once and then belong to the table, so seeding never undoes an edit. A length of 0 means it isn't known, so seeding fills it in once code has one.
- Changing a seeded name, description, length or picture in code has no effect on an existing database, apart from giving a length to a Game that had none.
- A new Game still needs a release. The admin panel can't create one.
