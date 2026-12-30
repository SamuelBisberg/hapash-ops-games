// Package rules holds the validation rules that more than one form follows.
package rules

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const (
	nicknameTaken = "This Nickname is taken."
	emailTaken    = "This email is already in use."
)

// Nickname lets owner keep their own Nickname; pass nil when there is no Account yet.
func Nickname(name *string, owner *models.User) rule.FieldRules {
	unique := model.Unique[models.User]("name").IgnoreCase().Ignore(owner).Message(nicknameTaken)

	return rule.Field(name, rule.Required, rule.Min(2), rule.Max(24), unique).Label("Nickname")
}

// Email lets owner keep their own email; pass nil when there is no Account yet.
// The input field needs the `transform:"lowercase"` tag, as emails are stored lowercase.
func Email(email *string, owner *models.User) rule.FieldRules {
	unique := model.Unique[models.User]("email").Ignore(owner).Message(emailTakenBy(owner))

	return rule.Field(email, rule.Required, rule.Email, rule.Max(255), unique)
}

func NewPassword(password *string) rule.FieldRules {
	return rule.Field(password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed)
}

// A Guest who finds their email in use most likely has an Account already.
func emailTakenBy(owner *models.User) string {
	if owner == nil {
		return emailTaken + " Log in instead."
	}

	return emailTaken
}

// FailedUserWrite responds to an error from writing a user. Two requests can both pass
// validation for one Nickname or email, so the loser gets the error validation would have given.
// Pass the same owner as to Nickname and Email.
func FailedUserWrite(err error, owner *models.User) *web.Response {
	if db.IsUniqueViolation(err) {
		switch {
		case strings.Contains(err.Error(), "users_name_lower_unique"):
			return web.Invalid("name", nicknameTaken)
		case strings.Contains(err.Error(), "users_email_unique"):
			return web.Invalid("email", emailTakenBy(owner))
		}
	}

	return web.Fail(err)
}
