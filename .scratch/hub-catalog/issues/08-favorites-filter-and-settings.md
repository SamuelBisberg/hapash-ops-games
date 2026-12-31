# 08: Show and manage Favorites

**What to build:** A Player with an Account filters the Hub to their Favorites, and removes them in Settings.

**Blocked by:** 04, 07

**Status:** resolved

- [x] "Favorites only" is among the filters, counted as active and kept in the query string
- [x] It doesn't change the sort order, and isn't offered to Guests
- [x] Settings has a Favorites section listing them, each with a remove button, and a message when there are none
- [x] The section works on a phone
- [x] Tests cover the filter, a Guest asking for it by URL, and removing from Settings

## Answer

Built on `feature/hub-catalog` in 78749f4.
