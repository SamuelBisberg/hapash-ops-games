# 04: Leaving, Host handover, removal and closing

**What to build:** A Player leaves or goes silent and the Room carries on. The Host can remove a Player, and idle Rooms close.

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] A Leave button takes a Player out
- [ ] About 2 minutes without the browser checking in counts as gone
- [ ] When the Host goes, the Player longest in the Room takes over
- [ ] Only the Host removes Players; a removed Player can't rejoin that Room
- [ ] A Room closes after an hour in which no Player did anything; check-ins don't count
- [ ] Deleting an Account takes it out of its Rooms and renames its records
- [ ] No queue worker or scheduler is needed
- [ ] Feature tests move the clock

## Notes

- Browsers slow timers in background tabs, sometimes to once a minute. Don't shorten the 2 minutes.
