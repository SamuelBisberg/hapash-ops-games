// Package avatars is the Avatar a Player is shown with.
package avatars

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type ChosenAvatar struct {
	Avatar string `json:"avatar"`
}

func (f *ChosenAvatar) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar, rule.Required))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ChosenAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ChooseAvatar(r, form.Avatar)
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.Invalid("avatar", refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
