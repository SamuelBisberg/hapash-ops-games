# 06: Change password

**What to build:** The Security section of the settings dialog lets a logged-in Player change their password by giving the current one.

**Blocked by:** 05

**Status:** resolved

- [x] The current password is required and checked; the new one is confirmed and at least 8 characters
- [x] This device stays logged in and other sessions end
- [x] Success is confirmed, and errors show without the dialog closing
- [x] Feature tests cover success, a wrong current password and refusal of Guests

## Comments

Built. The dialog was also driven in headless Chromium: a wrong current password, a mismatch and two changes in a row with the dialog staying open and the fields cleared, a second browser logged out by the change, and a narrow window.

For later tickets:

- **Route:** `PUT /settings/password` (named `password.update`), handler `handlers/passwords`. `auth.UpdatePassword` keeps this device logged in (remember cookie too) and ends the others.
- **Section:** `components/settings/security-section.tsx`, which is just the change form.
- **Set a password (11):** this form asks for the current password, so for an Account without one it always fails with "The password is incorrect." Show the set form instead when there is no password. `UpdatePassword` changes the password hash, but see ticket 09 on whether that is enough to end the sessions of an Account that had none.
- **Tests:** `passwordChange(url.Values{...})` in `tests/feature/password_change_test.go`.

Not covered: wrong current passwords are not throttled, unlike wrong logins, so someone at an unlocked desk can keep guessing. The ticket didn't ask for a limit.

Since the code review: wrong current passwords are throttled (`rules.CurrentPassword`, 5 a minute per Account and client, counted together with account deletion).
