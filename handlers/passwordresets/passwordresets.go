// Package passwordresets sets a new password from an emailed reset link.
package passwordresets

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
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

	unlinked, err := actions.ResetPassword(r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	status := "Your password has been reset. Log in with your new one."
	if unlinked {
		status += " Your email address had never been confirmed on this Account, so we also removed " +
			"the social sign-in that was linked to it."
	}
	inertia.Flash(r, "status", status)

	return web.RedirectRoute("login")
}
