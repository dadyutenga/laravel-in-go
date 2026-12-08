package passwordresets

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ResetLink struct {
	Email string `json:"email"`
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// Show lets the client check a reset link before it asks for a new password.
func Show(r *web.Request) *web.Response {
	link, err := r.Query[ResetLink]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ValidateResetToken[models.User](r, strings.ToLower(link.Email), r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Abortf(http.StatusNotFound, "This password reset token is invalid.")
	}

	return web.JSON(map[string]string{"email": user.Email})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RevokeAllTokens(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Your password has been reset."})
}
