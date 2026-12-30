package signin

import (
	"cmp"
	"errors"
	"strings"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/web"
)

// ErrUnconfirmedEmail refuses a profile whose email could be anyone's.
var ErrUnconfirmedEmail = errors.New("signin: the provider hasn't confirmed the email address")

// Profile is who a provider says the Player is.
type Profile struct {
	Provider social.Provider `json:"provider"`
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	// Email is lowercase, and empty unless the provider confirmed it.
	Email string `json:"email"`
}

func ProfileOf(profile *social.Profile) Profile {
	return Profile{
		Provider: profile.Provider,
		ID:       profile.ID,
		Name:     cmp.Or(profile.Name, profile.Nickname),
		Email:    strings.ToLower(profile.VerifiedEmail()),
	}
}

// pendingKey holds, in the session, the profile of a Player who has yet to choose a
// Nickname. Nothing is stored anywhere else until they do.
const pendingKey = "signin.pending"

// pendingFor is short, as whoever uses the browser meanwhile can finish the Account.
const pendingFor = 10 * time.Minute

type pending struct {
	Profile Profile   `json:"profile"`
	Until   time.Time `json:"until"`
}

func HoldPending(r *web.Request, profile Profile) {
	r.Session().Put(pendingKey, pending{Profile: profile, Until: date.Now(r).Add(pendingFor)})
}

func Pending(r *web.Request) (Profile, bool) {
	held, ok := r.Session().Value[pending](pendingKey)
	if !ok || !date.Now(r).Before(held.Until) {
		ForgetPending(r)

		return Profile{}, false
	}

	return held.Profile, true
}

func ForgetPending(r *web.Request) {
	r.Session().Forget(pendingKey)
}
