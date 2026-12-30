// Package passwordresets sets a new password from an emailed reset link.
package passwordresets

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type PasswordReset struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *PasswordReset) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rules.NewPassword(&f.Password),
	)
}

func Create(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")

	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return inertia.Render("auth/ResetLinkInvalid")
	}

	return inertia.Render("auth/ResetPassword", inertia.Props{"token": token, "email": email})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordReset]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your password has been reset. Log in with your new one.")

	return web.RedirectRoute("login")
}
