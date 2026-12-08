package otherdevices

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Confirmation struct {
	Password string `json:"password"`
}

func (f *Confirmation) Rules(r *web.Request) (validation.Rules, error) {
	if models.CurrentUser(r).Password == nil {
		return validation.For(f), nil
	}

	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword)), nil
}

// Destroy logs the user out on every device except the one making the request.
func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[Confirmation](); err != nil {
		return web.Fail(err)
	}

	if err := actions.RevokeOtherTokens(r, models.CurrentUser(r), r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
