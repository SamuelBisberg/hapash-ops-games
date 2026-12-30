package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/rules"
)

type Password struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *Password) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rules.NewPassword(&f.Password),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Password]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Password changed.")

	return web.Back()
}
