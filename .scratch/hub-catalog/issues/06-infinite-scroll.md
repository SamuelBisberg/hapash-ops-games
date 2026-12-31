# 06: Infinite scroll

**What to build:** The grid loads 12 Games at a time, and more as the Player scrolls.

**Blocked by:** 05

**Status:** ready-for-agent

- [ ] `inertia.Scroll` over the search's simple pagination, with `InfiniteScroll` and a `Spinner` while loading
- [ ] Changing the search, a filter or the sort starts again from the first page
- [ ] The Hub's checks for news don't reset the loaded pages
- [ ] Tests page through made-up Games, keeping the search, filters and sort

## Notes

- Five Games never fill a page, so check the scrolling by hand with extra rows in a development database.
