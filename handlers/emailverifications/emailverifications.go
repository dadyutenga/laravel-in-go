package emailverifications

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := auth.VerifyEmail[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
