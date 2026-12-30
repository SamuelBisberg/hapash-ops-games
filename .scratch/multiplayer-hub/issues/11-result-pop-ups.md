# 11: Pop-ups when a Match ends

**What to build:** Players on the Hub see a short pop-up for each finished Match.

**Blocked by:** 10

**Status:** resolved

- [x] A finished Room Match and a finished Memory Match are each announced once per open Hub
- [x] Abandoned Matches and hidden Rooms are not announced
- [x] Results from before the Hub was opened don't pop up
- [x] The live switch turns pop-ups off
- [x] Feature tests cover what the Hub is given

## Notes

- Load the shadcn skill first. Add components with `bunx --bun shadcn@latest add`.
- Use Sonner. Check that the added component follows the app's appearance hook, not `next-themes`.

## Comments

For later tickets:

- **Domain:** `actions/results.go` has `ResultsToAnnounce`, the Matches that finished in the last 15 minutes. `handlers/hub/results.go` words them from the recorded outcomes and scores, so a new Game needs nothing. A Single-player Game sets `ScoreUnit` in the catalog to have its score said.
- **Hidden Rooms:** `matches.hidden` is set only when a Match ends in a hidden Room, and keeps that result back for good. While a Room is hidden none of its results are announced; showing it again brings back the ones that ended while it was shown, if still within the 15 minutes, so they can pop up late. It is in the create migration, so run `migrate:fresh`.
- **Sockets (12):** `components/live-now.tsx` fetches `live` and `results` together with the options in `check`. A reload on a Hub update must use them too, `onSuccess` included, or nothing pops up.
- **Client:** `hooks/use-result-pop-ups.tsx` takes the first answer it is handed as old news, which is the reload on arriving, and pops up each later id once. The `Toaster` is inside `LiveNow`, so the switch takes it away.
- **Tests:** `assertAnnounced` is in `tests/feature/result_pop_ups_test.go`. The client's part (once, nothing from before, the switch) has no tests; it was checked in a browser.
- **shadcn:** `sonner` is added, following `useAppearance`. `next-themes` is not installed.
