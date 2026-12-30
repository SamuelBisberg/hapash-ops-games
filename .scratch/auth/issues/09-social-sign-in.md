# 09: Social sign-in for new and returning Players

**What to build:** A Guest continues with Google, GitHub or Microsoft from the login or signup page. A first-time Player chooses a Nickname, prefilled with their provider name, before the Account is created. A returning Player is logged straight in.

**Blocked by:** 03

**Status:** resolved

- [x] Each provider has `SOCIAL_<NAME>_ENABLED`, `SOCIAL_<NAME>_CLIENT_ID` and `SOCIAL_<NAME>_SECRET`, plus `SOCIAL_MICROSOFT_TENANT` (default `common`)
- [x] A provider is on only when enabled with both client ID and secret; off means no button and a 404 on its routes; enabled with something missing logs a warning naming the variable
- [x] With no provider on, the "Or continue with" divider is hidden
- [x] The password becomes optional and the Account records the provider and provider ID, through a new forward-only migration
- [x] The confirmed profile is held in the server-side session, and the Nickname step is unreachable without it; leaving creates nothing
- [x] Returning Players are matched by provider ID, even after their email changed at the provider
- [x] An email the provider hasn't confirmed is refused with a message
- [x] A confirmed email that already has an Account is refused with a message to log in with password (ticket 10 replaces this)
- [x] Cancelling returns to login without an error page
- [x] Social sign-in keeps the Player logged in
- [x] The environment example lists every variable, the callback addresses and the Microsoft `xms_edov` note
- [x] Feature tests cover each provider state, first and returning sign-in, cancel and unconfirmed email

## Comments

Built. Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. Also run in headless Chromium against a stand-in GitHub (`GITHUB_URL` pointed at a local script): the three buttons, cancel, the Nickname step, returning sign-in, both refusals, and the signup page at narrow width in dark.

Not verified: no sign-in against the real Google, GitHub or Microsoft, as there are no credentials yet. So the callback addresses and the Microsoft `xms_edov` claim are untried.

For later tickets:

- **Reset:** a password reset gives an Account without one a password and keeps its provider link (tested, spec story 27).
- **Password:** `models.User.Password` is now `*string`, nil for an Account made through a provider; `AuthPassword()` is then `""`, so password login and `auth.CheckPassword` fail for it. `Provider` and `ProviderID` are not sent to the browser, and no "has password" prop exists yet (11).
- **`support/signin`:** `Answer(r, profile)` decides what happens to a profile: log in the linked Account, refuse it, or (nil) allow a new one. The callback and the Nickname submit both call it. Ticket 10 replaces its "already an Account with this email" refusal; `profile.Email` is lowercase, and empty unless the provider confirmed it. `LogIn(r, &user)` logs in, remembered, and goes to the intended page.
- **That refusal** says "Log in with your password" even when the Account was made with another provider and has none. Ticket 10 removes it.
- **Ending sessions (10):** an Account that had no password still has none after its sign-in methods are removed, so its sessions don't end by themselves. Clear `remember_token` and call `r.Session().DestroyOtherSessions(...)`; the latter needs `SESSION_DRIVER=database` in tests.
- **Password change and deletion (06, 08):** an Account without a password is told "The password is incorrect." and nothing changes, until ticket 11 gives it its own forms.
- **Login page:** `StatusAlert` now also shows a flashed `error`, in the destructive style, which is how a refusal is sent. Buttons are `components/social-buttons.tsx`, fed by the `providers` prop of the login and signup pages.
- **Tests:** `switchedOn("google")`, `googleProfile()`, `arriveFromGoogle(client, profile)` and `playerWhoSignedUpWithGoogle(client)` in `tests/feature/social_*_test.go`. `tests/tests.go` turns every provider off, whatever `.env` says.

Since the code review: `signin.Answer` and `signin.LogIn` are now `actions.LogInToExistingAccount` and `actions.LogInFromProvider`, and `support/signin` holds the providers, the `Profile` and the pending one. The pending profile lasts 10 minutes and is forgotten when the login or signup page is shown. A password reset keeps the provider link only of an Account whose email is confirmed.
