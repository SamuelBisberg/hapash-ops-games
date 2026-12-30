# Social sign-in removes the old sign-in methods of an unconfirmed Account

We don't verify email addresses, so anyone can sign up with someone else's address. When a social provider confirms that a Player owns the email of an Account whose address was never confirmed, we link the two, remove the password and any other sign-in method already on the Account, end its sessions, and tell the Player. Keeping the password would let whoever created the Account into the real owner's Account.

The cost is that an honest Player who signed up with a password loses it the first time they use a social button, and has to set a new one. Email verification would avoid that, but it needs a mail provider, which the app doesn't have yet.

## A password reset proves the same thing

Following a reset link also proves that a Player owns the email. Without this rule, someone could sign up through a provider with their own address, change the Account's email to the victim's and keep their provider button, which still opens the Account after the victim resets the password. So a reset of an Account whose address was never confirmed removes the provider link, ends its sessions and remember cookies, marks the email confirmed, and tells the Player if a link was removed. A confirmed Account keeps its link.

The cost is that an honest social-only Player who changed their email and then resets their password loses the link. They have a password from then on, but the provider button reaches the Account again only if the provider confirms the Account's current email.
