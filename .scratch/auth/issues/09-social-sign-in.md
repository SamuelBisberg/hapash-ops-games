# 09: Social sign-in for new and returning Players

**What to build:** A Guest continues with Google, GitHub or Microsoft from the login or signup page. A first-time Player chooses a Nickname, prefilled with their provider name, before the Account is created. A returning Player is logged straight in.

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] Each provider has `SOCIAL_<NAME>_ENABLED`, `SOCIAL_<NAME>_CLIENT_ID` and `SOCIAL_<NAME>_SECRET`, plus `SOCIAL_MICROSOFT_TENANT` (default `common`)
- [ ] A provider is on only when enabled with both client ID and secret; off means no button and a 404 on its routes; enabled with something missing logs a warning naming the variable
- [ ] With no provider on, the "Or continue with" divider is hidden
- [ ] The password becomes optional and the Account records the provider and provider ID, through a new forward-only migration
- [ ] The confirmed profile is held in the server-side session, and the Nickname step is unreachable without it; leaving creates nothing
- [ ] Returning Players are matched by provider ID, even after their email changed at the provider
- [ ] An email the provider hasn't confirmed is refused with a message
- [ ] A confirmed email that already has an Account is refused with a message to log in with password (ticket 10 replaces this)
- [ ] Cancelling returns to login without an error page
- [ ] Social sign-in keeps the Player logged in
- [ ] The environment example lists every variable, the callback addresses and the Microsoft `xms_edov` note
- [ ] Feature tests cover each provider state, first and returning sign-in, cancel and unconfirmed email
