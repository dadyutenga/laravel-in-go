package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/devices"
	"app/handlers/emailverifications"
	"app/handlers/otherdevices"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/registrations"
	"app/handlers/socialtokens"
	"app/handlers/tokens"
	"app/handlers/verificationnotifications"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(middleware.ThrottlePerMinute(10).WithBucket("guest-auth")).Group(func(route *routing.Router) {
		route.Post("/register", registrations.Store)
		route.Post("/login", tokens.Store)
		route.Post("/login/social", socialtokens.Store)
		route.Post("/forgot-password", passwordresetlinks.Store)
		route.Get("/reset-password/{token}", passwordresets.Show).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store)
	})

	route.Middleware(auth.Via(tokenOwner), middleware.ThrottlePerMinute(60)).Group(func(route *routing.Router) {
		route.Post("/logout", tokens.Destroy)

		route.Get("/user", profile.Show)
		route.Put("/user", profile.Update)
		route.Delete("/user", profile.Destroy)
		route.Put("/user/password", passwords.Update)
		route.Get("/user/devices", devices.Index)
		route.Delete("/user/devices/{token}", devices.Destroy)
		route.Delete("/user/other-devices", otherdevices.Destroy)

		route.Post("/email/verification-notification", verificationnotifications.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Post("/email/verify/{id}/{hash}", emailverifications.Store).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

func tokenOwner(r *web.Request) (*models.User, error) {
	return actions.TokenOwner(r, r.BearerToken())
}
