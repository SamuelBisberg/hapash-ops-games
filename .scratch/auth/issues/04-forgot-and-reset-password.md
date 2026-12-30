# 04: Forgot and reset password

**What to build:** A Player who forgot their password follows the link on the login page, requests a reset link, and sets a new password from it. With the current mail setting the link appears in the log.

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] The request answers the same way for known and unknown emails
- [ ] Repeated requests are limited
- [ ] A successful reset sends the Player to login with a message
- [ ] An expired, used or bad link shows that it is invalid
- [ ] Both pages match the style of the login page
- [ ] Feature tests cover known and unknown emails, a successful reset and a bad token
