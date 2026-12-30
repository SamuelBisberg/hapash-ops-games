# 11: Settings for Accounts without a password

**What to build:** A Player without a password can set one in Security, and can delete their Account by typing their Nickname.

**Blocked by:** 04, 06, 08, 09

**Status:** resolved

- [x] Security offers "set a password" with no current password when there is none, and the usual change form afterwards
- [x] Delete account asks for the Nickname when there is no password, and for the password otherwise
- [x] A password reset gives a social Player a password
- [x] Feature tests cover setting a password, both deletion paths and the reset

## Comments

Built. Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. The dialog was also driven in headless Chromium against a stand-in GitHub: setting a password (a mismatch, then success and the change form in its place), a wrong Nickname, deletion by Nickname, the password dialog afterwards, and narrow and dark with a Hebrew Nickname.

For later tickets:

- **Has a password:** `models.User.HasPassword()`, sent to pages as `auth.has_password` (false for Guests). Both sections read it, so ticket 10 has nothing to add for its "you can set a new one" message.
- **Set:** the same `PUT /settings/password`, which asks for `current_password` only when there is one, and flashes "Password set." Setting one logs out the other devices, as a change does (tested).
- **Delete:** `DELETE /settings/account` takes `nickname` instead of `password` when there is no password. Upper and lower case are ignored, as for Nickname uniqueness.
- **Reset:** already gave a social Player a password (tested in 09); the test now also checks `auth.has_password`.
- **Tests:** `tests/feature/passwordless_settings_test.go`, with `logInWithGoogle(client)`. `playerWhoSignedUpWithGoogle` now has the Nickname "Dana".

Anyone at an unlocked desk can set a password on an Account that has none, as there is no current one to ask for.
