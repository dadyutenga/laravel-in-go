package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanResetAForgottenPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	oldDevice := issueToken(t, client, &user)

	client.PostJSON("/api/forgot-password", map[string]any{"email": user.Email}).AssertOK()

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	if link.Host != "frontend.test" {
		t.Fatalf("reset link %q should open the client app", link)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.GetJSON("/api/reset-password/"+token+"?"+link.RawQuery).AssertOK().AssertJSONPath("email", user.Email)

	client.PostJSON("/api/reset-password", map[string]any{
		"token":                 token,
		"email":                 user.Email,
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertOK()

	client.WithToken(oldDevice).GetJSON("/api/user").AssertUnauthorized()
	client.PostJSON("/api/login", map[string]any{
		"email":       user.Email,
		"password":    "new-password",
		"device_name": "iPhone",
	}).AssertCreated()
}

func TestForgotPasswordDoesNotRevealWhetherAnAccountExists(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	known := client.PostJSON("/api/forgot-password", map[string]any{"email": user.Email}).AssertOK()
	client.PostJSON("/api/forgot-password", map[string]any{"email": "nobody@example.com"}).
		AssertOK().
		AssertExactJSON(known.JSON[map[string]any]())

	emails.AssertQueuedTimes[auth.ResetPasswordEmail](1)
}

func TestInvalidResetTokensAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.GetJSON("/api/reset-password/not-a-token?email=" + url.QueryEscape(user.Email)).AssertNotFound()

	client.PostJSON("/api/reset-password", map[string]any{
		"token":                 "not-a-token",
		"email":                 user.Email,
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertInvalid("email")
}
