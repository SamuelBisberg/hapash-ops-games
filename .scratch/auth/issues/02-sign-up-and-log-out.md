# 02: Sign up with email, and log out

**What to build:** A Guest creates an Account with a Nickname, email and password on a page built from `signup-04`, is logged in, and sees their initials avatar in the top bar. The avatar menu shows their Nickname and email and lets them log out.

**Blocked by:** 01

**Status:** ready-for-agent

- [ ] Nicknames are trimmed, 2 to 24 characters in any script, and unique ignoring case, enforced by the database as well as validation
- [ ] Emails are stored lowercase and must be unused; passwords are confirmed and at least 8 characters
- [ ] Errors show next to their fields, keeping Nickname and email
- [ ] The signup page has no social buttons yet, no Terms or Privacy line, and no demo content
- [ ] Logged-in Players are sent from signup to the Hub
- [ ] A Guest sees a log in link in the top bar; a logged-in Player sees the avatar menu instead
- [ ] Only safe Account fields reach the browser
- [ ] History encryption is on and history is cleared at logout
- [ ] Feature tests cover signup, the Nickname clash, the taken email and logout
