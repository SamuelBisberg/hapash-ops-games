# Social sign-in removes the old sign-in methods of an unconfirmed Account

We don't verify email addresses, so anyone can sign up with someone else's address. When a social provider confirms that a Player owns the email of an Account whose address was never confirmed, we link the two, remove the password and any other sign-in method already on the Account, end its sessions, and tell the Player. Keeping the password would let whoever created the Account into the real owner's Account.

The cost is that an honest Player who signed up with a password loses it the first time they use a social button, and has to set a new one. Email verification would avoid that, but it needs a mail provider, which the app doesn't have yet.
