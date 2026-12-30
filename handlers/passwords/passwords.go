package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type Password struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

// An Account without a password has no current one to give.
func (f *Password) Rules(r *web.Request) (validation.Rules, error) {
	hasPassword := models.CurrentUser(r).HasPassword()

	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.When(hasPassword, rule.Required, rules.CurrentPassword(r))),
		rules.NewPassword(&f.Password),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Password]()
	if err != nil {
		return web.Fail(err)
	}

	status := "Password changed."
	if !models.CurrentUser(r).HasPassword() {
		status = "Password set."
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", status)

	return web.Back()
}
