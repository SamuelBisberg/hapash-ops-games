package profiles

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
	"app/support/signin"
)

type Profile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *Profile) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)

	return validation.For(f,
		rules.Nickname(&f.Name, user),
		rules.Email(&f.Email, user),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Profile]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	changes := db.Values{"name": form.Name, "email": form.Email}
	if form.Email != user.Email {
		changes["email_verified_at"] = nil
	}

	updated, err := signin.AsLoaded(user).Update(r, changes)
	if err != nil {
		return rules.FailedUserWrite(err, user)
	}
	if updated == 0 {
		return web.Back()
	}

	inertia.Flash(r, "status", "Profile saved.")

	return web.Back()
}
