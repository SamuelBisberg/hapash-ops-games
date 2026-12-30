# 05: Settings dialog with Profile

**What to build:** A logged-in Player opens a settings dialog built from `sidebar-13` over the current page, from a button in the top bar, from the avatar menu, or with Ctrl/Cmd + `,`, and changes their Nickname and email in its Profile section.

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] Profile is listed down the side of the dialog, and the breadcrumb follows the selected section; later tickets add Security and Appearance
- [ ] Sections can still be switched on a narrow screen
- [ ] Guests see no settings button and the shortcut does nothing for them
- [ ] A saved change is confirmed, and errors show without the dialog closing
- [ ] Nickname follows the signup rule, and keeping your own (including changing only its capitals) is allowed
- [ ] Changing the email stores it lowercase and marks it unconfirmed
- [ ] Demo content from the block is removed
- [ ] Feature tests cover updates, validation, the unconfirmed email and refusal of Guests
