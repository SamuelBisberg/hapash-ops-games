// Package rules holds the validation rules that more than one form follows.
package rules

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const (
	nicknameTaken = "This Nickname is taken."
	emailTaken    = "This email is already in use."
)

// Case is ignored, as it is everywhere a Nickname is compared.
var notDeletedPlayer = rule.Func(func(_ context.Context, field validation.Field) error {
	if !strings.EqualFold(field.String(), models.DeletedPlayer) {
		return nil
	}

	return &validation.Failure{Message: nicknameTaken}
})

// Nickname lets owner keep their own Nickname; pass nil when there is no Account yet.
func Nickname(name *string, owner *models.User) rule.FieldRules {
	unique := model.Unique[models.User]("name").IgnoreCase().Ignore(owner).Message(nicknameTaken)

	return rule.Field(name, rule.Required, rule.Min(2), rule.Max(24), notDeletedPlayer, unique).Label("Nickname")
}

// GuestNickname is a [Nickname] that only a Guest is asked for. An Account uses its own.
func GuestNickname(r *web.Request, name *string) rule.FieldRules {
	if models.CurrentUser(r) != nil {
		return rule.Field(name)
	}

	return Nickname(name, nil)
}

// Email lets owner keep their own email; pass nil when there is no Account yet.
// The input field needs the `transform:"lowercase"` tag, as emails are stored lowercase.
func Email(email *string, owner *models.User) rule.FieldRules {
	unique := model.Unique[models.User]("email").Ignore(owner).Message(emailTakenBy(owner))

	return rule.Field(email, rule.Required, rule.Email, rule.Max(255), unique)
}

// A Guest who finds their email in use most likely has an Account already.
func emailTakenBy(owner *models.User) string {
	if owner == nil {
		return emailTaken + " Log in instead."
	}

	return emailTaken
}

// UserWriteError explains an error from writing a user. Two requests can both pass
// validation for one Nickname or email, so the loser gets the error validation would have given.
// Pass the same owner as to Nickname and Email.
func UserWriteError(err error, owner *models.User) error {
	if db.IsUniqueViolation(err) {
		switch {
		case strings.Contains(err.Error(), "users_name_lower_unique"):
			return invalid("name", nicknameTaken)
		case strings.Contains(err.Error(), "users_email_unique"):
			return invalid("email", emailTakenBy(owner))
		}
	}

	return fmt.Errorf("writing a user: %w", err)
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
