# 08: Delete account

**What to build:** From the Profile section a Player deletes their Account after confirming with their password, and ends up on the Hub as a Guest.

**Blocked by:** 05

**Status:** resolved

- [x] Deletion needs an explicit confirmation step and the correct password
- [x] A wrong password shows an error and deletes nothing
- [x] Afterwards the Player is logged out, and the Nickname and email are free again
- [x] Feature tests cover success, a wrong password and refusal of Guests

## Comments

Built. Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. The dialogs were also driven in headless Chromium: Escape and Cancel back to Settings, a wrong password, a successful deletion, the back button, and narrow and dark.

For later tickets:

- **Routes:** `DELETE /settings/account` (named `account.destroy`), handler `handlers/accounts`.
- **UI:** `components/settings/delete-account.tsx`, shown under the Profile form. Ticket 11 swaps the password field for the Nickname when there is no password, and needs the same choice in `accounts.Deletion`.
- **Tests:** `client.Delete` takes no body, so use `deleteAccount(client, json)` in `tests/feature/delete_account_test.go`.
- **Focus:** a form with `disableWhileProcessing` is `inert` while it sends, which drops the focus. The deletion form leaves it off and focuses the password field on error.

Not covered: nothing limits how often a password can be tried here, so someone at an unlocked desk can keep guessing. The ticket and spec don't ask for a limit.

Since the code review: password guesses here are throttled, with the count shared with change password (`rules.CurrentPassword`).
