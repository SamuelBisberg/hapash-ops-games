# 03: Log in

**What to build:** A Player with an Account logs in with email and password on a page built from `login-04`, can ask to be remembered, and lands on the page they were heading to, or else the Hub.

**Blocked by:** 02

**Status:** ready-for-agent

- [x] The login route is named so the framework sends Guests to it
- [x] Email is matched regardless of capitals; "remember me" works
- [x] Wrong details give one message that doesn't say which part was wrong
- [x] Repeated failures are throttled
- [x] Login and signup link to each other; logged-in Players are sent to the Hub
- [x] No social buttons yet, no Terms or Privacy line, and no demo content
- [x] Feature tests cover success, remember me, wrong details, throttling and the intended redirect

## Comments

Built. Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. Also checked in headless Chromium: the links between login and signup, a wrong password and then a remembered login, the redirect from `/login` when logged in, and the page at narrow width and in dark.

For later tickets:

- **Routes:** `GET /login` (named `login`) and `POST /login`, in the guest-only group. A Guest on an `auth.Authenticate` route is now redirected there.
- **Handler:** `sessions.Create` and `sessions.Store`. `Store` ends with `auth.RedirectIntendedRoute("home")`; social sign-in should too.
- **Page:** `pages/auth/Login.tsx` and `components/login-form.tsx`. The login page has no "Forgot your password?" link yet, as there is no page for it: 04 adds it by the Password label, and shows its own status message (`usePage().flash.status`), which the page doesn't read yet. 09 adds the provider buttons after the submit button, in both forms.
- **Tests:** `login(url.Values{...})` and `playerWithAnAccount(client)` in `tests/feature/login_test.go`. The app has no protected page to head to yet, so the intended-redirect test adds one through `withAMembersOnlyPage`.
