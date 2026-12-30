# 03: Log in

**What to build:** A Player with an Account logs in with email and password on a page built from `login-04`, can ask to be remembered, and lands on the page they were heading to, or else the Hub.

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] The login route is named so the framework sends Guests to it
- [ ] Email is matched regardless of capitals; "remember me" works
- [ ] Wrong details give one message that doesn't say which part was wrong
- [ ] Repeated failures are throttled
- [ ] Login and signup link to each other; logged-in Players are sent to the Hub
- [ ] No social buttons yet, no Terms or Privacy line, and no demo content
- [ ] Feature tests cover success, remember me, wrong details, throttling and the intended redirect
