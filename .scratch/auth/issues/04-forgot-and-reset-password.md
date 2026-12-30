# 04: Forgot and reset password

**What to build:** A Player who forgot their password follows the link on the login page, requests a reset link, and sets a new password from it. With the current mail setting the link appears in the log.

**Blocked by:** 03

**Status:** resolved

- [x] The request answers the same way for known and unknown emails
- [x] Repeated requests are limited
- [x] A successful reset sends the Player to login with a message
- [x] An expired, used or bad link shows that it is invalid
- [x] Both pages match the style of the login page
- [x] Feature tests cover known and unknown emails, a successful reset and a bad token

## Comments

Built. Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. Also run against the app with a queue worker, in headless Chromium: the link from login, the request, the link from the log, a mismatched password (also narrow and dark), the reset and login, a used link, and a link that died while its form was open.

For later tickets:

- **Routes:** `GET /forgot-password` (named `password.request`), `POST /forgot-password`, `GET /reset-password/{token}` (named `password.reset`) and `POST /reset-password`, in the guest-only group.
- **Handlers:** `handlers/passwordresetlinks` and `handlers/passwordresets`.
- **Limits:** one link per Account per minute (the framework's, silent), and 5 requests per minute per client, shown as an error on `email`. Everyone behind one office address, or one untrusted proxy, shares that client limit.
- **Status messages:** flash `status` with `inertia.Flash` and show it with `components/status-alert.tsx` (`StatusAlert`). The login page already does.
- **Model:** `models.User` now has `MailAddress()`.
- **Not verified:** that a reset gives a password to an Account without one (spec story 27), as passwords aren't optional yet (09).

Since the code review: the reset is `actions.ResetPassword`. For an Account whose email was never confirmed it also removes the provider link, marks the email confirmed, and says so in the status message if there was a link. See ADR 0001.
