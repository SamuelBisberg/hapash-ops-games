// Package passwordresetlinks emails the link a Player resets their password from.
package passwordresetlinks

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ResetLinkRequest struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ResetLinkRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func Create(*web.Request) *web.Response {
	return inertia.Render("auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ResetLinkRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// SendResetLink limits one inbox; this limits one client asking for many.
	_, err = rate.Attempt(r, "reset-link:"+r.IPNetwork(), rate.PerMinute(5))
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return web.Fail(tooMany.On("email", "Too many requests. Please try again in :seconds seconds."))
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "If that email has an account, we've sent it a reset link.")

	return web.RedirectRoute("password.request")
}
