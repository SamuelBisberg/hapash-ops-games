# 10: Link social sign-in to an existing Account

**What to build:** A Player whose provider confirms the email of an existing Account reaches that Account, following ADR 0001 (social sign-in removes unconfirmed sign-in methods).

**Blocked by:** 05, 09

**Status:** ready-for-agent

- [ ] If the Account's email was never confirmed: its password and any previous provider link are removed, all its earlier sessions and remember cookies stop working (also when it had no password), the email is marked confirmed, and the Player is told and told how to set a new password
- [ ] If the Account's email is already confirmed: nothing is removed
- [ ] Email matching uses only an address the provider confirmed
- [ ] Feature tests cover both cases, showing the old password, old provider link and old sessions no longer work
