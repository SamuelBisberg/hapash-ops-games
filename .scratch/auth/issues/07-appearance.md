# 07: Appearance

**What to build:** The Appearance section of the settings dialog lets a Player choose light, dark or system, remembered in this browser.

**Blocked by:** 05

**Status:** resolved

- [x] System is the default and follows the operating system while open
- [x] The choice survives reloads and navigation, with no flash of the wrong theme
- [x] Every page built so far reads well in both themes
- [x] Type check, lint and build pass

## Comments

Built. There is no test seam for this, so it was checked in headless Chromium: the default following the operating system while open, each choice across reloads, Inertia visits and log out, the theme being right before any module script runs (also with all JavaScript blocked), blocked browser storage, keyboard use, a narrow screen, and screenshots of the Hub, auth pages, error page and settings dialog.

For later tickets:

- **Theme:** `resources/js/hooks/use-appearance.ts` puts `.dark` on `<html>`. The choice is `appearance` in `localStorage`. A short script in `resources/views/app.html` does the same before the first paint, so change the two together.
- **New pages:** use the colour tokens (`bg-background`, `text-muted-foreground`, …) and they follow the theme with nothing else to do.

Not verified: only Chromium was tried. A choice made in one tab reaches other open tabs when they next load.
