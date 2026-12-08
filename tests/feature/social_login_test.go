package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPeopleCanSignUpWithGoogle(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-123",
		Name:          "Taylor Otwell",
		Email:         "taylor@example.com",
		EmailVerified: true,
	})

	code := socialLoginCode(t, google.Get("/auth/google/callback"))

	res := client.PostJSON("/api/login/social", map[string]any{"code": code, "device_name": "iPhone"}).
		AssertCreated().
		AssertJSONPath("user.email", "taylor@example.com").
		AssertJSONPath("user.provider", "google")

	client.WithToken(res.JSON[issuedToken]().Token).GetJSON("/api/user").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com", "provider_id": "google-123", "password": nil})
	client.AssertDatabaseMissing("users", db.Values{"email": "taylor@example.com", "email_verified_at": nil})
}

func TestLoginCodesWorkOnceAndExpire(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: "taylor@example.com", EmailVerified: true})
	exchange := func(code string) map[string]any { return map[string]any{"code": code, "device_name": "iPhone"} }

	used := socialLoginCode(t, google.Get("/auth/google/callback"))
	client.PostJSON("/api/login/social", exchange(used)).AssertCreated()
	client.PostJSON("/api/login/social", exchange(used)).AssertInvalid("code")

	expired := socialLoginCode(t, google.Get("/auth/google/callback"))
	client.Travel(2 * time.Minute)
	client.PostJSON("/api/login/social", exchange(expired)).AssertInvalid("code")
}

func TestSocialLoginLinksAnAccountWithTheSameVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	google := client.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: user.Email, EmailVerified: true})

	code := socialLoginCode(t, google.Get("/auth/google/callback"))

	client.PostJSON("/api/login/social", map[string]any{"code": code, "device_name": "iPhone"}).
		AssertCreated().
		AssertJSONPath("user.id", user.ID)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider_id": "google-123"})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "password": nil})
}

func TestSocialLoginTakesOverAnUnverifiedAccount(t *testing.T) {
	client := tests.New(t)
	squatter := client.Create(factories.User.State(factories.Unverified))
	squatterDevice := client.WithToken(issueToken(t, client, &squatter))
	google := client.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: squatter.Email, EmailVerified: true})

	socialLoginCode(t, google.Get("/auth/google/callback"))

	client.AssertDatabaseHas("users", db.Values{"id": squatter.ID, "provider_id": "google-123", "password": nil})
	squatterDevice.GetJSON("/api/user").AssertUnauthorized()
}

func TestSocialLoginRefusesUnverifiedProviderEmails(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: "taylor@example.com"})

	google.Get("/auth/google/callback").AssertRedirect("http://frontend.test/login?error=unverified_email")

	client.AssertDatabaseCount("users", 0)
}

func TestCancelledSocialLoginsReturnToTheClient(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.GitHub).Get("/auth/github/callback").
		AssertRedirect("http://frontend.test/login?error=social_login_denied")
}

func TestSocialLoginMatchesExistingAccountsCaseInsensitively(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "taylor@example.com"
	})
	google := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-123",
		Email:         "Taylor@Example.com",
		EmailVerified: true,
	})

	code := socialLoginCode(t, google.Get("/auth/google/callback"))

	client.PostJSON("/api/login/social", map[string]any{"code": code, "device_name": "iPhone"}).
		AssertCreated().
		AssertJSONPath("user.id", user.ID)
	client.AssertDatabaseCount("users", 1)
}

func socialLoginCode(t *testing.T, res *webtest.Response) string {
	t.Helper()

	res.AssertRedirectContains("http://frontend.test/auth/callback?code=")
	link, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}

	return link.Query().Get("code")
}
