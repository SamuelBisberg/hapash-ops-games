# 02: Sign up with email, and log out

**What to build:** A Guest creates an Account with a Nickname, email and password on a page built from `signup-04`, is logged in, and sees their initials avatar in the top bar. The avatar menu shows their Nickname and email and lets them log out.

**Blocked by:** 01

**Status:** resolved

- [x] Nicknames are trimmed, 2 to 24 characters in any script, and unique ignoring case, enforced by the database as well as validation
- [x] Emails are stored lowercase and must be unused; passwords are confirmed and at least 8 characters
- [x] Errors show next to their fields, keeping Nickname and email
- [x] The signup page has no social buttons yet, no Terms or Privacy line, and no demo content
- [x] Logged-in Players are sent from signup to the Hub
- [x] A Guest sees a log in link in the top bar; a logged-in Player sees the avatar menu instead
- [x] Only safe Account fields reach the browser
- [x] History encryption is on and history is cleared at logout
- [x] Feature tests cover signup, the Nickname clash, the taken email and logout

## Comments

Built. Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. Also checked in headless Chromium: signup with errors and success, the menu in light and dark, logout and the back button. Concurrent signups for one Nickname or email were run against the app: one won, the rest got the field error.

For later tickets:

- **Routes:** `/register` (named `register`) and `POST /logout` (named `logout`). Guest-only and logged-in route groups are in `routes/web.go`. There is no `login` route yet (03), so the "Log in" links give a 404 and a Guest posting to `/logout` gets a 401.
- **Handlers:** `handlers/registrations`; `handlers/sessions` has only `Destroy`, so add `Create` and `Store` there.
- **Rules:** `rules/user.go` has `Nickname(&f.Name, owner)`, `Email(&f.Email, owner)` and `NewPassword(&f.Password)`; `owner` is nil when there is no Account yet. An email field needs the `transform:"lowercase"` tag. Pass the error from a user write to `rules.FailedUserWrite`, which turns a lost race for a Nickname or email into the field error (no test covers that path).
- **Auth pages:** `Page.layout = AuthLayout` (`layouts/auth-layout.tsx`) draws the wordmark, card and image; the page gives only the form. `components/signup-form.tsx` is the model for `login-form.tsx`: add `login-04` for reference, but don't let it overwrite `ui/` files.
- **Top bar:** `layouts/app-layout.tsx` shows `components/user-menu.tsx` or the log in link. The settings button (05) goes before `UserMenu`, and the Settings item in its `DropdownMenuGroup`.
- **Props:** `auth.user` is `models.User` or null, typed as `User` in `types/inertia.ts`.
- **shadcn:** already added: alert, avatar, breadcrumb, button, card, checkbox, dialog, dropdown-menu, empty, field, input, label, separator, sheet, sidebar, skeleton, spinner, toggle, toggle-group, tooltip, and `hooks/use-mobile.ts`. Nothing wraps the app in `TooltipProvider` yet.
- **Tests:** `signup(url.Values{...})` in `tests/feature/signup_test.go` builds a valid signup form. `client.ActingAs(&user)` returns a new client, so chain from it.

Not met by this ticket, and needs a decision: **the app only works over HTTPS or on localhost.** History encryption needs the browser's `crypto.subtle`. Checked over plain HTTP on another hostname: every Inertia visit fails with "Unable to encrypt history", so links and forms do nothing.

Since the code review: `rules.FailedUserWrite` is now `rules.UserWriteError`, which returns an error for `web.Fail`, and `NewPassword` moved to `rules/password.go`. The HTTPS decision is made: history encryption stays on, and `.env.example` says so next to `APP_URL`.
