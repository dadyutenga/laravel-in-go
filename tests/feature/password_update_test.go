package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	current := client.WithToken(issueToken(t, client, &user))
	other := client.WithToken(issueToken(t, client, &user))

	current.PutJSON("/api/user/password", map[string]any{
		"current_password":      "password",
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertOK()

	current.GetJSON("/api/user").AssertOK()
	other.GetJSON("/api/user").AssertUnauthorized()
	client.PostJSON("/api/login", map[string]any{
		"email":       user.Email,
		"password":    "new-password",
		"device_name": "iPhone",
	}).AssertCreated()
}

func TestChangingThePasswordRequiresTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithToken(issueToken(t, client, &user)).PutJSON("/api/user/password", map[string]any{
		"current_password":      "wrong-password",
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertInvalid("current_password")
}

func TestSocialUsersCanSetAnInitialPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Social(social.Google, "google-123")))
	current := client.WithToken(issueToken(t, client, &user))
	other := client.WithToken(issueToken(t, client, &user))

	current.PutJSON("/api/user/password", map[string]any{
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertOK()

	current.GetJSON("/api/user").AssertOK()
	other.GetJSON("/api/user").AssertUnauthorized()
	client.PostJSON("/api/login", map[string]any{
		"email":       user.Email,
		"password":    "new-password",
		"device_name": "iPhone",
	}).AssertCreated()
}
