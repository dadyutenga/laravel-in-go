package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ProfileUpdate struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *ProfileUpdate) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(models.CurrentUser(r)),
		),
	), nil
}

type AccountDeletion struct {
	Password string `json:"password"`
}

func (f *AccountDeletion) Rules(r *web.Request) (validation.Rules, error) {
	if models.CurrentUser(r).Password == nil {
		return validation.For(f), nil
	}

	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword)), nil
}

func Show(r *web.Request) *web.Response {
	return web.JSON(models.CurrentUser(r))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileUpdate]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	emailChanged := form.Email != user.Email

	values := db.Values{"name": form.Name}
	if emailChanged {
		values["email"] = form.Email
		values["email_verified_at"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	if emailChanged {
		if err := actions.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(user)
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[AccountDeletion](); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
