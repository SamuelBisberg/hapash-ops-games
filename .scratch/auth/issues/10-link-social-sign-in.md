# 10: Link social sign-in to an existing Account

**What to build:** A Player whose provider confirms the email of an existing Account reaches that Account, following ADR 0001 (social sign-in removes unconfirmed sign-in methods).

**Blocked by:** 05, 09

**Status:** resolved

- [x] If the Account's email was never confirmed: its password and any previous provider link are removed, all its earlier sessions and remember cookies stop working (also when it had no password), the email is marked confirmed, and the Player is told and told how to set a new password
- [x] If the Account's email is already confirmed: nothing is removed
- [x] Email matching uses only an address the provider confirmed
- [x] Feature tests cover both cases, showing the old password, old provider link and old sessions no longer work

## Comments

Built in `support/signin` (`linkByEmail`, `AsLoaded`, `Users`). Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. Also run against a stand-in GitHub in headless Chromium: the link and its message, the previous holder's session and remember cookie, and a link started while an email change was still uncommitted (it waits for the row lock).

A confirmed Account without a provider link is linked to the one it arrives with; one that has a link keeps it.

For later tickets:

- **`AuthPassword()`** is no longer `""` without a password: it is `provider:provider_id`, so that replacing the link ends sessions and remember cookies on every session store. Test `user.Password == nil` to ask whether an Account has a password.
- **Writes by a logged-in Player** go through `signin.AsLoaded(user)`, so that a request in flight during a link changes nothing. Password writes already do, through `signin.Users`, when made with `auth.UpdatePassword`. Deleting an Account does too.
- **A new way of signing in** (passkeys, API tokens, two-factor) must also be removed by `linkByEmail`.
- **Message:** flashed as `notice` and shown by `AppLayout`. It sends the Player to Settings, Security to set a password (ticket 11).

Not verified: no sign-in against the real providers. The Account keeps the Nickname its previous holder chose.

Since the code review: the linking is in `actions/accounts.go`, and `AsLoaded` and `Users` are in `models/user.go`. A new way of signing in must be removed by `actions.claim`, which linking and password reset share.
