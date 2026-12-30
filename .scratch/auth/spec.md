# Accounts, auth pages and settings

Status: ready-for-agent

## Problem Statement

A Player has no lasting identity in HapashOps Games. There is no way to sign up, log in or log out, so a Nickname can't be reserved and there is nothing to attach stats, streaks or leaderboard places to. The app also has no home of its own yet, only the framework's welcome page, and no shared design foundation to build pages on.

## Solution

Players can create an Account with email and password, or with Google, GitHub or Microsoft when that provider is switched on. Accounts stay optional: a Guest is never stopped by a login wall.

The welcome page is replaced by an empty Hub with a top bar. A Guest sees a way to log in. A Player with an Account sees their initials avatar and a settings button, and manages their profile, security and appearance in a settings dialog that opens over the current page.

The pages are built from the shadcn blocks `signup-04`, `login-04` and `sidebar-13`, in a neutral style that can be restyled later from one place.

## User Stories

### Guests

1. As a Guest, I want to open the Hub without logging in, so that nothing stands between me and a break.
2. As a Guest, I want every page meant for playing to be open to me, so that an Account is never a requirement.
3. As a Guest, I want a visible way to log in from the Hub, so that I can reach my Account when I want it.
4. As a Guest, I want to reach signup from the login page and login from the signup page, so that picking the wrong one costs me one click.

### Signing up with email

5. As a Guest, I want to create an Account with a Nickname, email and password, so that my Nickname is mine.
6. As a Guest, I want to type my password twice, so that a typo doesn't lock me out.
7. As a Guest, I want to be told that a Nickname is taken, even when only the upper or lower case differs, so that nobody can pass as someone else.
8. As a Guest, I want to be told that an email is already in use, so that I log in and don't make a second Account.
9. As a Guest, I want each validation error shown next to its field, with my Nickname and email kept, so that I can fix it quickly.
10. As a Guest, I want to be logged in as soon as I sign up, so that I don't enter my details twice.
11. As anyone, I want to sign up with any email address, so that I don't need an invite or a company address.

### Logging in and out

12. As a Player with an Account, I want to log in with my email and password, so that I get my identity back.
13. As a Player with an Account, I want my email to work however I capitalise it, so that login doesn't fail for no reason.
14. As a Player with an Account, I want a "remember me" choice, so that I stay logged in on my own computer.
15. As a Player with an Account, I want a clear message when my details are wrong, which doesn't say which part was wrong, so that I can retry without others learning who has an Account.
16. As a Player with an Account, I want repeated failed attempts to be slowed down, so that nobody can guess my password quickly.
17. As a Player with an Account, I want to land on the page I was heading to, or else the Hub, so that logging in doesn't lose my place.
18. As a logged-in Player, I want the login and signup pages to send me to the Hub, so that I don't see forms that don't apply.
19. As a logged-in Player, I want to log out from the avatar menu, so that the next person at the desk can't act as me.
20. As a logged-in Player, I want the browser's back button to reveal nothing private after I log out, so that a shared computer is safe.

### Forgotten passwords

21. As a Player who forgot their password, I want a link to the reset page from the login page, so that I can find it.
22. As a Player who forgot their password, I want to request a reset link by email, so that I can get back in.
23. As anyone, I want the reset request to answer the same way whether or not the email has an Account, so that Accounts can't be discovered through it.
24. As anyone, I want repeated reset requests to be limited, so that nobody can flood an inbox.
25. As a Player with a reset link, I want to set a new password and then log in, so that I regain access.
26. As a Player with an expired or used link, I want to be told it's invalid, so that I know to request another.
27. As a Player who signed up through a social provider, I want a password reset to give me a password, so that I have a second way in.

### Social sign-in

28. As a Guest, I want to continue with Google, GitHub or Microsoft, so that I don't need another password.
29. As a Guest, I want to see buttons only for providers that are switched on, so that no button leads to a dead end.
30. As a Guest, I want the "Or continue with" divider hidden when no provider is on, so that the form looks complete.
31. As a first-time social Player, I want to choose my Nickname before my Account is created, prefilled with my provider name, so that I'm not stuck with a name I didn't pick.
32. As a first-time social Player who leaves before choosing a Nickname, I want no Account to have been created, so that nothing half-made is left behind.
33. As a returning social Player, I want one click to log me in, even if my email at the provider has changed, so that it keeps working.
34. As a Player who signed up with a password, I want a social sign-in with the same email to reach my existing Account, so that I don't end up with two.
35. As the owner of an email address, I want an Account someone else made with my address to lose its old sign-in methods when I prove the address is mine, so that they can't get into it.
36. As a Player whose password was removed that way, I want to be told, and told I can set a new one, so that it isn't a surprise later.
37. As a Player, I want a social sign-in whose email the provider hasn't confirmed to be refused with a clear message, so that nobody can claim my Account with an unproven address.
38. As a Guest who cancels on the provider's screen, I want to return to the login page without an error page, so that I can choose another way.

### Settings

39. As a logged-in Player, I want to open settings from a button in the top bar, so that I can find it.
40. As a logged-in Player, I want to open settings from the avatar menu, so that it's where I'd expect.
41. As a logged-in Player, I want to open settings with Ctrl/Cmd + `,`, so that I can reach it without the mouse.
42. As a logged-in Player, I want settings to open over the current page, so that closing it puts me back where I was.
43. As a logged-in Player, I want Profile, Security and Appearance listed down the side of the dialog, so that I can see what there is to change.
44. As a logged-in Player on a narrow screen, I want to still be able to switch sections, so that settings works on a phone.
45. As a logged-in Player, I want my initials shown in the avatar, so that I can tell at a glance that I'm logged in.
46. As a logged-in Player, I want the avatar menu to show my Nickname and email, so that I know which Account I'm using.
47. As a logged-in Player, I want to change my Nickname, under the same uniqueness rule as signup, so that I can rename myself.
48. As a logged-in Player, I want to change my email, so that reset links reach me.
49. As a logged-in Player, I want confirmation that a change was saved, and errors shown without the dialog closing, so that I know what happened.
50. As a logged-in Player with a password, I want to change it by giving the current one, so that someone at my unlocked desk can't.
51. As a logged-in Player, I want a password change to log out my other devices, so that a stolen session ends.
52. As a logged-in Player without a password, I want to set one, so that I don't depend on the provider.
53. As a logged-in Player, I want to delete my Account after confirming, so that I can leave.
54. As a logged-in Player, I want to choose light, dark or system appearance, so that the app suits my screen.
55. As a logged-in Player, I want my appearance choice to survive reloads in this browser, without a flash of the wrong theme, so that it feels settled.

### Running the app

56. As the operator, I want to switch each social provider on or off with its own environment variables, so that I can offer only what I've registered.
57. As the operator, I want a provider that is enabled but missing credentials to stay off and be named in the log, so that I can tell what to add.
58. As the operator, I want the environment example file to list every new variable, so that setup doesn't require reading code.
59. As the product owner, I want the app name, taglines and auth page image set in one place, so that branding can change without editing pages.
60. As the product owner, I want colours, fonts and corner radius held in CSS variables, so that I can choose the style later.

## Implementation Decisions

### Access and identity

- Accounts are optional. Only settings, logout and other Account actions require login. Login, signup, password reset and social sign-in are for Guests only.
- The existing user record is the Account. Its name field holds the Nickname.
- Nicknames are unique ignoring case. The database enforces this, not only validation. Surrounding spaces are trimmed.
- Emails are stored lowercase.
- The password becomes optional on the record, and the Account records a linked provider and the provider's ID. An Account holds at most one linked provider.
- Passwords are at least 8 characters.
- Schema changes are new, forward-only migrations.

### Email and password

- The framework's session authentication, login throttling, password reset and password update features are used. No starter kit or auth package is added.
- The login page is named so the framework redirects Guests to it, and the Hub is named as the home for logged-in Players.
- Reset emails are queued, so a queue worker must run. With the current mail setting, the link appears in the log.
- Inertia history encryption is on, and history is cleared at logout.

### Social sign-in

- Providers are Google, GitHub and Microsoft, through the framework's social login. They replace the Apple and Meta buttons in the blocks.
- Each provider has its own variables:

  | Provider | Variables |
  | --- | --- |
  | Google | `SOCIAL_GOOGLE_ENABLED`, `SOCIAL_GOOGLE_CLIENT_ID`, `SOCIAL_GOOGLE_SECRET` |
  | GitHub | `SOCIAL_GITHUB_ENABLED`, `SOCIAL_GITHUB_CLIENT_ID`, `SOCIAL_GITHUB_SECRET` |
  | Microsoft | `SOCIAL_MICROSOFT_ENABLED`, `SOCIAL_MICROSOFT_CLIENT_ID`, `SOCIAL_MICROSOFT_SECRET`, `SOCIAL_MICROSOFT_TENANT` (default `common`) |

- A provider is on only when it is enabled and both its client ID and secret are set. An off provider has no button, and its routes return 404. Enabled with something missing also logs a warning naming the variable.
- The framework looks for differently named variables by default, so the app passes these credentials to it explicitly.
- The framework's feature flag package is not used, because it stores the first answer in the database.
- The callback address for each provider is `/auth/{provider}/callback`.
- A returning Player is matched by provider and provider ID first. Email matching uses only an address the provider confirmed.
- For a first-time Player, the confirmed profile is held in the server-side session while they choose a Nickname. The Account is created only on submit. The Nickname step is unreachable without a pending profile.
- Linking to an Account whose email was never confirmed removes its password and any previous provider link, ends its sessions, marks the email confirmed, and shows a message. See the ADR on social sign-in.
- Linking to an Account whose email is already confirmed removes nothing.
- Changing an Account's email marks it unconfirmed again. Without this, the rule above could be bypassed.
- Social sign-in keeps the Player logged in, as "remember me" does.

### Hub, layout and settings

- The Hub at the root replaces the welcome page and is empty apart from the layout. It is the same page for Guests and logged-in Players. The welcome page's assets and test go with it.
- There is no permanent app sidebar. A top bar shows the app name, and either a log in link, or a settings button and an avatar menu with Settings and Log out.
- Settings is the `sidebar-13` dialog, not a set of pages. Its breadcrumb follows the selected section.
- Sections follow the Laravel React starter kit:
  - **Profile:** Nickname, email, delete account.
  - **Security:** change password, or set one when there is none.
  - **Appearance:** light, dark, system.
- Deleting an Account is confirmed with the password. An Account without one is confirmed by typing its Nickname. Afterwards the Player is logged out and returned to the Hub.
- Appearance is stored in the browser. The default is system.

### Frontend

- shadcn is set up in the existing Inertia, React, TypeScript and Tailwind app, with its default neutral theme. Builders follow the project's shadcn skill and use Bun for every command.
- The blocks are adapted to Inertia forms and links. Their demo content, placeholder links and Next.js conventions are removed.
- The signup block gains a Nickname field, and the login block gains a "remember me" checkbox.
- The Terms of Service and Privacy Policy line is removed from both blocks, since those pages don't exist.
- App name, taglines and auth page image come from one configuration module. The UI is in English, left to right. The Hebrew tagline is an ordinary string.
- Only safe Account fields reach the browser. Password, tokens and provider ID never do.

## Testing Decisions

- There is one seam: HTTP feature tests that drive the whole app through the framework's test client, against a real refreshed database. This is the seam the project's conventions already require and the existing tests use.
- A good test sends a request and checks what a Player would notice: the redirect, the rendered page and its props, validation errors, whether they are logged in, the database rows that matter, and mail sent. It doesn't check how a handler does its work, and doesn't retest framework behaviour.
- Social sign-in is tested with the framework's fake social provider, and provider switching by setting environment variables for the test client. Mail uses the framework's mail fake.
- Coverage:
  - Signup, including case-insensitive Nickname clashes and a taken email.
  - Login, remember me, wrong details, throttling and logout.
  - Reset request for known and unknown emails, a successful reset, and a bad token.
  - Each provider state: off, enabled without credentials, and on.
  - First-time social sign-in through the Nickname step, returning sign-in, cancel, and unconfirmed provider email.
  - Both linking cases, including that the old password and other sign-in methods stop working.
  - Each settings action, including Guests being refused, and email change marking the address unconfirmed.
- Prior art is the existing feature tests for the welcome page and the version endpoint, the shared test helper, and the user factory.
- The repo has no browser or component tests, and none are added. The dialog, keyboard shortcut and theme switching are checked with the frontend type check, lint and build, and by running the app.

## Out of Scope

- Email verification, two-factor authentication, passkeys and password confirmation pages.
- A real mail provider.
- Avatar upload or provider pictures.
- Apple, Meta and other providers.
- Connecting or disconnecting a provider from settings.
- Games, rooms, stats, streaks and leaderboards.
- Rules for Guest Nicknames, including whether a Guest may use an Account's Nickname. This is decided with rooms.
- A command palette and a permanent app sidebar.
- Hebrew UI and right-to-left layout.
- Roles, permissions and admin screens.
- The final visual style.

## Further Notes

- Choices filled in while writing this spec, open to change:
  - A Nickname is 2 to 24 characters, in any script.
  - An Account without a password confirms deletion by typing its Nickname.
- No social provider is configured in the project yet, so a real sign-in can't be tried until credentials are added. Tests use the fake provider.
- Microsoft work and school addresses count as confirmed only if the app registration adds the `xms_edov` optional claim. Without it, those sign-ins are refused. Note this in the environment example file.
- Tests and local runs need the Postgres service from the project's compose file.
