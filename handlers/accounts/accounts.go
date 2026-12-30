package accounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/signin"
)

type Deletion struct {
	Password string `json:"password"`
}

func (f *Deletion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[Deletion](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if _, err := signin.AsLoaded(user).Delete(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("home")
}
