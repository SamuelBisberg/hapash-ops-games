# 05: Settings dialog with Profile

**What to build:** A logged-in Player opens a settings dialog built from `sidebar-13` over the current page, from a button in the top bar, from the avatar menu, or with Ctrl/Cmd + `,`, and changes their Nickname and email in its Profile section.

**Blocked by:** 02

**Status:** resolved

- [x] Profile is listed down the side of the dialog, and the breadcrumb follows the selected section; later tickets add Security and Appearance
- [x] Sections can still be switched on a narrow screen
- [x] Guests see no settings button and the shortcut does nothing for them
- [x] A saved change is confirmed, and errors show without the dialog closing
- [x] Nickname follows the signup rule, and keeping your own (including changing only its capitals) is allowed
- [x] Changing the email stores it lowercase and marks it unconfirmed
- [x] Demo content from the block is removed
- [x] Feature tests cover updates, validation, the unconfirmed email and refusal of Guests

## Comments

Built. Go tests, vet, gofmt, type check, `vp lint`, `vp fmt --check` on the frontend and the build pass. The dialog was also driven in headless Chromium: the three ways to open it, nothing for Guests or after logout, an error and a save with the dialog staying open, focus, a narrow and a short window, and dark values. Section switching was tried on wide and narrow with a temporary second section, as Profile is the only one so far.

For later tickets:

- **Adding a section (06, 07):** a component in `resources/js/components/settings/` that takes `user`, and an entry in `sections` in `settings-dialog.tsx`. The sidebar, the narrow-screen switcher and the breadcrumb follow the list.
- **Delete account (08):** goes in the Profile section, `settings/profile-section.tsx`, which is now just the one `<Form>`.
- **Forms in the dialog:** follow `profile-section.tsx`. The handler calls `inertia.Flash(r, "status", "…")` and `web.Back()`; the form keeps the message from `onSuccess`, so it doesn't show up in another section. Errors stay on the form that was submitted. Prefix input ids with the section's name.
- **Routes:** `PATCH /settings/profile` (named `profile.update`), handler `handlers/profiles`. Settings has no page of its own.
- **Top bar:** `components/account-controls.tsx` holds the settings button, the avatar menu, the shortcut and the dialog, and renders only for a logged-in Player.
- **Rules:** `rules.FailedUserWrite` now takes the same owner as `Nickname` and `Email`. "Log in instead." is added to the email message only when there is no owner.

Not verified: the shortcut is matched on the typed character, so on a keyboard layout whose comma key types something else (Hebrew, for one) `Ctrl/Cmd` + that key does nothing. It was tried on a US layout only.

Since the code review: a new form in the dialog uses `settings/settings-form.tsx` (`SettingsForm`), which draws the submit button and the confirmation. `rules.FailedUserWrite` is now `rules.UserWriteError`. The shortcut also matches the comma key's place (`event.code`), so it works on a Hebrew layout.
