# 11: Pop-ups when a Match ends

**What to build:** Players on the Hub see a short pop-up for each finished Match.

**Blocked by:** 10

**Status:** ready-for-agent

- [ ] A finished Room Match and a finished Memory Match are each announced once per open Hub
- [ ] Abandoned Matches and hidden Rooms are not announced
- [ ] Results from before the Hub was opened don't pop up
- [ ] The live switch turns pop-ups off
- [ ] Feature tests cover what the Hub is given

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
- Use Sonner. Check that the added component follows the app's appearance hook, not `next-themes`.
