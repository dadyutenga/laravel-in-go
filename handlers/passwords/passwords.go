package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type PasswordUpdate struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *PasswordUpdate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordUpdate]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ChangePassword(r, models.CurrentUser(r), form.Password, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Password updated."})
}
