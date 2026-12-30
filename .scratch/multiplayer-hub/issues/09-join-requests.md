# 09: Join Requests during a Match

**What to build:** Someone arriving while a Match is running asks the Host to join, and plays the next one if accepted.

**Blocked by:** 04, 05

**Status:** ready-for-agent

- [ ] By code or link during a Match, a Join Request is created instead of joining
- [ ] The Host is shown the request wherever they are in the Room, and accepts or declines
- [ ] An accepted Player waits and plays from the next Match; members see that they join
- [ ] A declined Player is told
- [ ] A full Room and a removed Player are refused
- [ ] A new Host inherits pending requests, and a request lapses when its Player goes
- [ ] Feature tests cover each outcome, and that only the Host can answer

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
