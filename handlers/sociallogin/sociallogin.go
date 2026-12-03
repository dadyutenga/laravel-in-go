package sociallogin

import (
	"errors"
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

// Callback sends the browser back to the client with a one-time code, which
// the client exchanges for an access token, or with an error it can show.
func Callback(r *web.Request) *web.Response {
	client := services.From(r).Frontend

	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		return web.Redirect(client.Link("/login", url.Values{"error": {"social_login_denied"}}))
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.FindOrCreateSocialUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Redirect(client.Link("/login", url.Values{"error": {"unverified_email"}}))
	}

	code, err := actions.IssueLoginCode(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(client.Link("/auth/callback", url.Values{"code": {code}}))
}
