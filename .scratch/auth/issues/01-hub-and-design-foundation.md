# 01: Hub and design foundation

**What to build:** A Guest opens the app and sees an empty Hub with a top bar showing the app name, in place of the framework's welcome page. The frontend has shadcn set up with its default neutral theme in CSS variables, and the app name, taglines and auth page image come from one configuration module.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [x] The root renders the Hub for Guests, and its route is named as the home for logged-in Players
- [x] The welcome page, its assets and its test are gone
- [x] shadcn is set up following the project's shadcn skill, using Bun only
- [x] Colours, fonts and corner radius are CSS variables, with light and dark values
- [x] App name `HapashOps` (with `Ops` emphasised), both taglines ("Mission-critical procrastination." / "הפסקה מבצעית. תפוקה מינימלית.") and the auth page image are set in one place
- [x] The error page still works and fits the new theme
- [x] Tests, type check, lint and build pass

## Comments

Built; uncommitted. `go test`, `go vet`, `gofmt`, type check, `vp lint` and build pass. `bun run check` still fails only on the formatting of compose.yaml, package.json and skills-lock.json, as before.

For later tickets:

- **Brand:** `support/brand/brand.go` (`brand.App`), shared to every page as the `brand` prop (typed in `resources/js/types/inertia.ts`). `configure` in `bootstrap/app.go` sets `App.Name` from it, so `APP_NAME` no longer changes the app name; it is set to `HapashOps` in the env files for what is built from it, such as `MAIL_FROM_NAME`. The auth image is `public/images/auth.svg`. Give the element showing `hebrew_tagline` `dir="auto"`, or its final full stop lands on the wrong side.
- **Layout:** `resources/js/layouts/app-layout.tsx` is the top bar and content; a page opts in with `Page.layout = AppLayout` (persistent across visits). Log in link, settings button and avatar menu go at the right of its header. Auth pages don't use it. `components/wordmark.tsx` draws the name.
- **Shared props:** add new ones (such as `auth.user`) to `share` in `bootstrap/app.go` and to `resources/js/types/inertia.ts`.
- **shadcn:** style `radix-nova`, neutral, lucide icons; only `button` and `empty` are added. Run `bunx --bun shadcn@latest add <name>`, then `bunx --bun vp check --fix <the new files>`, because the generated code doesn't match the project's formatting.
- **Theme:** all in `resources/css/app.css`. The font is Geist (self-hosted) and replaces Instrument Sans/Serif; it has no Hebrew glyphs, so Hebrew uses the system font. Dark values are under `.dark`, which nothing sets yet (ticket 07). The `@source inline` line is for the framework's pagination links.
- **Routes:** the Hub is `home`. `client.Route("home")` has no path (`http://localhost:8000`) and the test client gets a 404 for it, so append `/` before requesting it (see `tests/feature/hub_test.go`). `AssertRedirectToRoute("home")` hasn't been tried.
