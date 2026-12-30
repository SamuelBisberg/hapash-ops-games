package accounts

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

// Deletion is confirmed with the password, or with the Nickname when the Account has none.
type Deletion struct {
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

func (f *Deletion) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)

	return validation.For(f,
		rule.Field(&f.Password, rule.When(user.HasPassword(), rule.Required, rules.CurrentPassword(r))),
		rule.Field(&f.Nickname, rule.When(!user.HasPassword(), rule.Required, ownNickname(user))).Label("Nickname"),
	), nil
}

// Case is ignored, as it is everywhere a Nickname is compared.
func ownNickname(user *models.User) validation.Rule {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		if strings.EqualFold(field.String(), user.Name) {
			return nil
		}

		return &validation.Failure{Message: "That isn't your Nickname."}
	})
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[Deletion](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteAccount(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("home")
}
