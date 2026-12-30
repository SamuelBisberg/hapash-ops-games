package rules

import (
	"context"
	"errors"
	"math"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func NewPassword(password *string) rule.FieldRules {
	return rule.Field(password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed)
}

// CurrentPassword is [auth.CurrentPassword] with the limit failed logins have. Every
// form that asks for the password again shares the count, and the right one clears it.
func CurrentPassword(r *web.Request) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		key := "current-password:" + models.CurrentUser(r).AuthIdentifier() + "|" + r.IPNetwork()

		_, err := rate.Attempt(ctx, key, rate.PerMinute(5))
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			seconds := max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)

			return &validation.Failure{
				Message: "Too many password attempts. Please try again in :seconds seconds.",
				Replace: map[string]string{"seconds": strconv.Itoa(seconds)},
			}
		}
		if err != nil {
			return err
		}

		if err := auth.CurrentPassword.Validate(ctx, field); err != nil {
			return err
		}

		return rate.Clear(ctx, key)
	})
}
