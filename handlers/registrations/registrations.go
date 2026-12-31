package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
	"app/support/guest"
	"app/support/signin"
)

type NewAccount struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewAccount) Rules() validation.Rules {
	return validation.For(f,
		rules.Nickname(&f.Name, nil),
		rules.Email(&f.Email, nil),
		rules.NewPassword(&f.Password),
	)
}

func Create(r *web.Request) *web.Response {
	signin.ForgetPending(r)

	return inertia.Render("auth/Signup", inertia.Props{"providers": signin.Providers(r)})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewAccount]()
	if err != nil {
		return web.Fail(err)
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: &password, Avatar: guest.Avatar(r)}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(rules.UserWriteError(err, nil))
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "choose_avatar", true)

	return web.RedirectRoute("home")
}
