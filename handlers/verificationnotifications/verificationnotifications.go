package verificationnotifications

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return web.JSON(map[string]string{"message": "Your email is already verified."})
	}

	if err := actions.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "We've sent you a new verification link."})
}
