package tokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + form.Email + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("email", "These credentials do not match our records.")
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	token, err := actions.IssueToken(r, user, form.DeviceName)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"token": token, "user": user})
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.RevokeToken(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
