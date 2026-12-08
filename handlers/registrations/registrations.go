package registrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Registration struct {
	Name       string `json:"name"`
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *Registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: &hashed}
	var token string
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		token, err = actions.IssueToken(ctx, &user, form.DeviceName)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	// The user can ask for another link, so a failed send shouldn't fail the sign-up...
	if err := actions.SendVerificationLink(r, &user); err != nil {
		r.Report(err)
	}

	return web.Created(map[string]any{"token": token, "user": user})
}
